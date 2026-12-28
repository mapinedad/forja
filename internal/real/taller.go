package real

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/images"
	"github.com/mapinedad/forja/internal/emu/docker"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/taller"
)

// Taller real: un contenedor propio de Forja (modelo de amenazas T6, T9). Se recrea en cada
// `forja start` de una misión del taller; nunca se tocan contenedores sin la etiqueta de Forja.
const (
	TallerRed        = "forja-red"
	tallerHostname   = "taller"
	tallerMemoria    = "512m"
	tallerPids       = "256"
	tallerCPUs       = "1"
	valorLabelImagen = "imagen-taller"
)

// ImagenTaller es la etiqueta local de la imagen del taller (derivada del Dockerfile embebido).
func ImagenTaller() string { return "forja-taller:" + images.EtiquetaTaller() }

// RunnerIn ejecuta con entrada estándar y devuelve la salida sin recortar (contenido de archivos).
type RunnerIn interface {
	RunIn(ctx context.Context, stdin []byte, name string, args ...string) (stdout []byte, stderr string, code int, err error)
}

// RunIn es como Run, con stdin y sin recortar espacios de la salida.
func (r ExecRunner) RunIn(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, string, int, error) {
	t := r.Timeout
	if t == 0 {
		t = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, t)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout = &limitado{w: &out, n: int64(taller.MaxContenido) * 2}
	cmd.Stderr = &limitado{w: &errb, n: 64 << 10}
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return out.Bytes(), errb.String(), -1, fmt.Errorf("%s: tiempo agotado tras %s", name, t)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.Bytes(), errb.String(), ee.ExitCode(), nil
	}
	if err != nil {
		return nil, errb.String(), -1, fmt.Errorf("%s: %w", name, err)
	}
	return out.Bytes(), errb.String(), 0, nil
}

type limitado struct {
	w io.Writer
	n int64
}

func (l *limitado) Write(p []byte) (int, error) {
	if l.n <= 0 {
		return len(p), nil
	}
	q := p
	if int64(len(q)) > l.n {
		q = q[:l.n]
	}
	l.n -= int64(len(q))
	_, err := l.w.Write(q)
	return len(p), err
}

func (e *Entorno) runIn(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, string, int, error) {
	if ri, ok := e.R.(RunnerIn); ok {
		return ri.RunIn(ctx, stdin, name, args...)
	}
	return nil, "", -1, errors.New("el ejecutor no admite entrada estándar")
}

// EjecutorTaller ejecuta las órdenes fijas de las sondas dentro del taller real.
type EjecutorTaller struct{ E *Entorno }

func (t EjecutorTaller) Run(ctx context.Context, usuario string, argv ...string) ([]byte, int, error) {
	if usuario != "root" && usuario != "forja" {
		return nil, -1, errors.New("sonda: usuario no permitido")
	}
	if err := t.E.verificarTaller(ctx); err != nil {
		return nil, -1, err
	}
	args := append([]string{"exec", "-u", usuario, "-w", "/", taller.Contenedor}, argv...)
	out, _, code, err := t.E.runIn(ctx, nil, "docker", args...)
	return out, code, err
}

// verificarTaller comprueba que el contenedor forja-taller es de Forja y está en marcha.
func (e *Entorno) verificarTaller(ctx context.Context) error {
	out, _, code, err := e.R.Run(ctx, "docker", "container", "inspect", "--format", "{{.State.Running}} {{index .Config.Labels \""+docker.LabelMision+"\"}}", taller.Contenedor)
	if err != nil {
		return err
	}
	if code != 0 {
		return errors.New("no existe el taller (forja-taller): ejecuta `forja start ID` de la misión")
	}
	estado, etiqueta, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	if etiqueta == "" {
		return errors.New("el contenedor forja-taller no tiene la etiqueta de Forja; por seguridad no se usa")
	}
	if estado != "true" {
		return errors.New("el taller está detenido: ejecuta `forja reset` para recrearlo")
	}
	return nil
}

// asegurarImagenTaller construye la imagen del taller si no existe (Dockerfile embebido).
func (e *Entorno) asegurarImagenTaller(ctx context.Context, log func(string)) error {
	img := ImagenTaller()
	if _, _, code, err := e.R.Run(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", img); err == nil && code == 0 {
		return nil
	}
	log("Construyendo la imagen del taller (" + img + ") a partir de Debian 13. La primera vez tarda uno o dos minutos...")
	long := ExecRunner{Timeout: 15 * time.Minute}
	_, se, code, err := long.RunIn(ctx, images.TallerDockerfile, "docker", "build", "--tag", img, "--label", docker.LabelMision+"="+valorLabelImagen, "-")
	if err != nil || code != 0 {
		return fmt.Errorf("no se pudo construir la imagen del taller: %s %v", ultimas(se, 15), err)
	}
	return nil
}

func ultimas(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// tallerNuestro indica si existe un forja-taller y si lleva la etiqueta de Forja.
func (e *Entorno) tallerNuestro(ctx context.Context) (existe, nuestro bool, err error) {
	ic, err := e.infoContenedor(ctx, taller.Contenedor)
	if err != nil || ic == nil {
		return false, false, err
	}
	return true, ic.Labels[docker.LabelMision] != "", nil
}

// prepararTaller recrea el contenedor del taller y siembra los archivos del escenario.
func (e *Entorno) prepararTaller(ctx context.Context, m *mission.Mision, log func(string)) error {
	existe, nuestro, err := e.tallerNuestro(ctx)
	if err != nil {
		return err
	}
	if existe && !nuestro {
		return fmt.Errorf("ya existe un contenedor %q que Forja no creó. Por seguridad no se toca: si es tuyo, elimínalo tú con `docker rm -f %s`", taller.Contenedor, taller.Contenedor)
	}
	if err := e.asegurarImagenTaller(ctx, log); err != nil {
		return err
	}
	if existe {
		if _, se, code, err := e.R.Run(ctx, "docker", "rm", "-f", taller.Contenedor); err != nil || code != 0 {
			return fmt.Errorf("docker rm %s: %s %v", taller.Contenedor, se, err)
		}
	}
	if err := e.asegurarRed(ctx); err != nil {
		return err
	}
	args := []string{"run", "--detach", "--name", taller.Contenedor, "--hostname", tallerHostname,
		"--label", docker.LabelMision + "=" + m.ID, "--network", TallerRed, "--init",
		"--memory", tallerMemoria, "--pids-limit", tallerPids, "--cpus", tallerCPUs}
	for _, cap := range m.Requisitos.Capacidades {
		args = append(args, "--cap-add", cap) // lista cerrada validada al cargar la misión
	}
	_, se, code, err := e.R.Run(ctx, "docker", append(args, ImagenTaller())...)
	if err != nil || code != 0 {
		return fmt.Errorf("no se pudo crear el taller: %s %v", strings.TrimSpace(se), err)
	}
	if err := e.prepararServicios(ctx, m); err != nil {
		return err
	}
	for _, rs := range m.Escenario.Repositorios {
		for _, paso := range taller.Pasos(rs) {
			if len(paso.Archivos) > 0 {
				var as []mission.ArchivoSemilla
				for ruta, contenido := range paso.Archivos {
					as = append(as, mission.ArchivoSemilla{Ruta: ruta, Contenido: contenido, Propietario: "forja", Modo: "0644"})
				}
				sort.Slice(as, func(i, j int) bool { return as[i].Ruta < as[j].Ruta })
				arch, err := tarSemillas(as, e.Ahora())
				if err != nil {
					return err
				}
				if _, se, code, err := e.runIn(ctx, arch, "docker", "cp", "--archive", "-", taller.Contenedor+":/"); err != nil || code != 0 {
					return fmt.Errorf("no se pudieron copiar los archivos del repositorio %s: %s %v", rs.Ruta, strings.TrimSpace(se), err)
				}
			}
			if len(paso.Argv) > 0 {
				args := []string{"exec", "-u", "forja", "-w", "/home/forja"}
				for _, kv := range paso.Env {
					args = append(args, "-e", kv)
				}
				args = append(append(args, taller.Contenedor), paso.Argv...)
				if _, se, code, err := e.runIn(ctx, nil, "docker", args...); err != nil || code != 0 {
					return fmt.Errorf("no se pudo preparar el repositorio %s (%s): %s %v", rs.Ruta, strings.Join(paso.Argv, " "), strings.TrimSpace(se), err)
				}
			}
		}
	}
	if len(m.Escenario.Archivos) > 0 {
		arch, err := tarSemillas(m.Escenario.Archivos, e.Ahora())
		if err != nil {
			return err
		}
		if _, se, code, err := e.runIn(ctx, arch, "docker", "cp", "--archive", "-", taller.Contenedor+":/"); err != nil || code != 0 {
			return fmt.Errorf("no se pudieron copiar los archivos del escenario: %s %v", strings.TrimSpace(se), err)
		}
	}
	log("Taller listo. Entra con `forja shell` (usuario forja, sudo sin contraseña).")
	return nil
}

func (e *Entorno) asegurarRed(ctx context.Context) error {
	out, _, code, err := e.R.Run(ctx, "docker", "network", "inspect", "--format", "{{index .Labels \""+docker.LabelMision+"\"}}", TallerRed)
	if err != nil {
		return err
	}
	if code == 0 {
		if strings.TrimSpace(string(out)) == "" {
			return fmt.Errorf("ya existe una red Docker %q que Forja no creó; por seguridad no se usa", TallerRed)
		}
		return nil
	}
	if _, se, code, err := e.R.Run(ctx, "docker", "network", "create", "--label", docker.LabelMision+"=red", TallerRed); err != nil || code != 0 {
		return fmt.Errorf("docker network create %s: %s %v", TallerRed, se, err)
	}
	return nil
}

// tarSemillas empaqueta los archivos del escenario con su modo y propietario (forja = 1000).
func tarSemillas(as []mission.ArchivoSemilla, t time.Time) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	dirs := map[string]bool{}
	for _, a := range as {
		uid := 1000
		if a.Propietario == "root" {
			uid = 0
		}
		// Directorios padre que falten: se crean como en el emulador (root, 0755) salvo bajo /home/forja.
		partes := strings.Split(strings.TrimPrefix(path.Dir(a.Ruta), "/"), "/")
		acc := ""
		for _, p := range partes {
			if p == "" {
				continue
			}
			acc += "/" + p
			if dirs[acc] || acc == "/home" || acc == "/home/forja" || acc == "/etc" || acc == "/tmp" || acc == "/srv" || acc == "/opt" {
				continue
			}
			dirs[acc] = true
			duid := 0
			if strings.HasPrefix(acc, "/home/forja/") {
				duid = 1000
			}
			if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: strings.TrimPrefix(acc, "/") + "/", Mode: 0o755, Uid: duid, Gid: duid, ModTime: t}); err != nil {
				return nil, err
			}
		}
		modo := int64(0o644)
		if a.Dir {
			modo = 0o755
		}
		if a.Modo != "" {
			n, err := strconv.ParseInt(a.Modo, 8, 32)
			if err != nil {
				return nil, err
			}
			modo = n
		}
		h := &tar.Header{Name: strings.TrimPrefix(a.Ruta, "/"), Mode: modo, Uid: uid, Gid: uid, ModTime: t}
		if a.Dir {
			h.Typeflag, h.Name = tar.TypeDir, h.Name+"/"
			dirs[a.Ruta] = true
		} else {
			h.Typeflag, h.Size = tar.TypeReg, int64(len(a.Contenido))
		}
		if err := tw.WriteHeader(h); err != nil {
			return nil, err
		}
		if !a.Dir {
			if _, err := tw.Write([]byte(a.Contenido)); err != nil {
				return nil, err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Shell abre una terminal en el taller como el jugador. Con una terminal interactiva usa -it;
// si la entrada es un archivo o una tubería (la CI), ejecuta el script recibido por stdin.
func (e *Entorno) Shell(ctx context.Context, interactivo bool) (int, error) {
	if err := e.verificarTaller(ctx); err != nil {
		return 1, err
	}
	args := []string{"exec", "-i", "-u", "forja", "-w", "/home/forja"}
	if interactivo {
		args = append(args, "-t", taller.Contenedor, "bash", "-l")
	} else {
		args = append(args, taller.Contenedor, "bash", "-l", "-s")
	}
	cmd := exec.CommandContext(ctx, "docker", args...) // argv fijo, sin shell del anfitrión
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

// prepararServicios recrea los contenedores auxiliares de la misión en la red de Forja.
func (e *Entorno) prepararServicios(ctx context.Context, m *mission.Mision) error {
	if err := e.borrarServicios(ctx); err != nil {
		return err
	}
	for _, nombre := range m.Escenario.Servicios {
		sv := taller.Servicios[nombre]
		_, se, code, err := e.R.Run(ctx, "docker", "run", "--detach", "--name", sv.Contenedor, "--label", docker.LabelMision+"="+m.ID,
			"--network", TallerRed, "--network-alias", sv.Alias, "--memory", "64m", "--pids-limit", "64", sv.Imagen)
		if err != nil || code != 0 {
			return fmt.Errorf("no se pudo arrancar el servicio %s: %s %v", nombre, strings.TrimSpace(se), err)
		}
		var as []mission.ArchivoSemilla
		for rel, contenido := range sv.Archivos {
			as = append(as, mission.ArchivoSemilla{Ruta: sv.Raiz + "/" + rel, Contenido: contenido, Propietario: "root", Modo: "0644"})
		}
		sort.Slice(as, func(i, j int) bool { return as[i].Ruta < as[j].Ruta })
		arch, err := tarSemillas(as, e.Ahora())
		if err != nil {
			return err
		}
		if _, se, code, err := e.runIn(ctx, arch, "docker", "cp", "--archive", "-", sv.Contenedor+":/"); err != nil || code != 0 {
			return fmt.Errorf("no se pudo copiar el contenido del servicio %s: %s %v", nombre, strings.TrimSpace(se), err)
		}
	}
	return nil
}

// borrarServicios elimina los contenedores auxiliares que lleven la etiqueta de Forja.
func (e *Entorno) borrarServicios(ctx context.Context) error {
	for _, sv := range taller.Servicios {
		ic, err := e.infoContenedor(ctx, sv.Contenedor)
		if err != nil {
			return err
		}
		if ic == nil {
			continue
		}
		if ic.Labels[docker.LabelMision] == "" {
			return fmt.Errorf("ya existe un contenedor %q que Forja no creó; por seguridad no se toca", sv.Contenedor)
		}
		if _, se, code, err := e.R.Run(ctx, "docker", "rm", "-f", sv.Contenedor); err != nil || code != 0 {
			return fmt.Errorf("docker rm %s: %s %v", sv.Contenedor, se, err)
		}
	}
	return nil
}
