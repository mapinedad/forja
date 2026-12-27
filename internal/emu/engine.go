// Package emu une los emuladores (shell, Docker, Kubernetes) en una sesión de juego.
// Este paquete se compila a WebAssembly: no debe importar os/exec ni net (verificado en CI).
package emu

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/docker"
	"github.com/mapinedad/forja/internal/emu/git"
	"github.com/mapinedad/forja/internal/emu/jq"
	"github.com/mapinedad/forja/internal/emu/kube"
	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/sim"
	"github.com/mapinedad/forja/internal/emu/vfs"
	"github.com/mapinedad/forja/internal/game"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
	"github.com/mapinedad/forja/internal/progress"
	"github.com/mapinedad/forja/internal/taller"
)

// imagenesConocidas describe las imágenes del registro emulado. Los campos que se comparan con
// la herramienta real (golden) están en internal/golden.
var imagenesConocidas = map[string]docker.Imagen{
	"nginx:1.30-alpine": {
		Repo: "nginx", Tag: "1.30-alpine",
		Entrypoint:   []string{"/docker-entrypoint.sh"},
		Cmd:          []string{"nginx", "-g", "daemon off;"},
		ExposedPorts: []string{"80/tcp"},
		StopSignal:   "SIGQUIT",
		Env:          []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "NGINX_VERSION=1.30.9"},
		Logs: []string{
			"/docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration",
			"/docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/",
			"/docker-entrypoint.sh: Configuration complete; ready for start up",
			"[emulador] nginx/1.30.9 arrancado y escuchando en el puerto 80",
		},
		Servidores: []string{"nginx", "nginx-debug"},
		ErrorExec:  "/docker-entrypoint.sh: exec: line 47: ",
	},
}

// Salida de un comando de terminal.
type Salida struct {
	Out     string        `json:"out"`
	Code    int           `json:"code"`
	Limpiar bool          `json:"limpiar,omitempty"`
	Editar  string        `json:"editar,omitempty"`
	Informe *game.Informe `json:"informe,omitempty"`
	Cwd     string        `json:"cwd,omitempty"`
	Usuario string        `json:"usuario,omitempty"`
	// Continuar pide otra línea (prompt secundario «> »): la orden está a medio escribir.
	Continuar bool `json:"continuar,omitempty"`
}

// Sesion es el estado completo de una partida emulada.
type Sesion struct {
	Cat       *mission.Catalogo
	Prog      *progress.Progreso
	clock     *sim.Clock
	rng       *sim.RNG
	Docker    *docker.Docker
	Kube      *kube.Cluster
	FS        *vfs.FS
	Sis       *shell.Sistema
	Sh        *shell.Shell
	Activa    string
	informe   *game.Informe
	pendiente string
}

// NuevaSesion crea una partida. seed hace determinista la generación de IDs (pruebas).
func NuevaSesion(cat *mission.Catalogo, seed uint64, t0 time.Time) *Sesion {
	c := sim.NewClock(t0)
	r := sim.NewRNG(seed)
	d := docker.New(c, r)
	registradas := map[string]bool{}
	for _, m := range cat.Todas() {
		for _, im := range m.Imagenes {
			if registradas[im.Ref] {
				continue
			}
			meta, ok := imagenesConocidas[im.Ref]
			if !ok {
				repo, tag, _ := strings.Cut(im.Ref, ":")
				meta = docker.Imagen{Repo: repo, Tag: tag}
			}
			meta.Digest = im.Digest
			img := meta
			d.Registrar(&img)
			registradas[im.Ref] = true
		}
	}
	existe := func(ref string) bool {
		r := strings.TrimPrefix(strings.TrimPrefix(ref, "docker.io/"), "library/")
		base := strings.Split(r, "@")[0]
		for _, m := range cat.Todas() {
			for _, im := range m.Imagenes {
				if base == im.Ref || strings.HasSuffix(r, "@"+im.Digest) {
					return true
				}
			}
		}
		return false
	}
	s := &Sesion{Cat: cat, Prog: progress.Nuevo(), clock: c, rng: r, Docker: d, Kube: kube.New(c, r, existe)}
	s.nuevoTaller()
	return s
}

// nuevoTaller crea la máquina emulada desde cero (como recrear el contenedor del taller real).
func (s *Sesion) nuevoTaller() {
	s.FS = vfs.New()
	s.Sis = shell.NuevoSistema(s.FS, s.clock.Now, s.Kube.Tick)
	shell.Archivos(s.Sis.Comandos)
	shell.Texto(s.Sis.Comandos)
	shell.SistemaCmds(s.Sis.Comandos)
	shell.Paquetes(s.Sis.Comandos)
	shell.Red(s.Sis.Comandos)
	git.Registrar(s.Sis.Comandos)
	jq.Registrar(s.Sis.Comandos)
	s.Sis.Comandos["docker"] = func(c *shell.Ctx) int {
		r := s.Docker.Exec(c.Args[1:])
		io.WriteString(c.Out, r.Out)
		return r.Code
	}
	kubectl := func(c *shell.Ctx) int {
		r := s.Kube.Exec(c.Args[1:], func(p string) ([]byte, error) {
			b, err := s.FS.Leer(c.Sh.Cred, c.Abs(p))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			return b, nil
		})
		io.WriteString(c.Out, r.Out)
		return r.Code
	}
	s.Sis.Comandos["kubectl"] = kubectl
	s.Sis.Comandos["k"] = kubectl
	s.Sis.Comandos["forja"] = func(c *shell.Ctx) int {
		sal := s.forja(c.Args[1:])
		io.WriteString(c.Out, sal.Out)
		if sal.Informe != nil {
			s.informe = sal.Informe
		}
		return sal.Code
	}
	s.Sh = shell.Nuevo(s.Sis, "forja")
}

// Probe implementa probe.Prober sobre el estado emulado.
func (s *Sesion) Probe(ctx context.Context, sp probe.Spec) (any, error) {
	switch sp.Sonda {
	case mission.SondaDockerContenedor:
		return s.Docker.InspectNombre(sp.Nombre), nil
	case mission.SondaKubeObjeto:
		return s.Kube.ObjetoJSON(sp.Tipo, sp.Namespace, sp.Nombre), nil
	}
	if mission.SondaTaller(sp.Sonda) {
		return taller.Sondear(ctx, ejecutorEmulado{s}, taller.Spec{Sonda: sp.Sonda, Ruta: sp.Ruta, Formato: sp.Formato, Nombre: sp.Nombre})
	}
	return nil, fmt.Errorf("sonda desconocida %q", sp.Sonda)
}

// ejecutorEmulado corre las órdenes fijas de las sondas en un shell aparte del taller emulado,
// como hace docker exec en el real (no altera el historial ni el directorio del jugador).
type ejecutorEmulado struct{ s *Sesion }

func (e ejecutorEmulado) Run(ctx context.Context, usuario string, argv ...string) ([]byte, int, error) {
	return e.RunEnv(ctx, usuario, nil, argv...)
}

// RunEnv es Run con variables de entorno añadidas (como docker exec -e).
func (e ejecutorEmulado) RunEnv(_ context.Context, usuario string, env []string, argv ...string) ([]byte, int, error) {
	sh := shell.Nuevo(e.s.Sis, usuario)
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			sh.Exportar(k, v)
		}
	}
	var out bytes.Buffer
	code := sh.EjecutarArgv(argv, &out, io.Discard)
	return out.Bytes(), code, nil
}

// Iniciar prepara el escenario de una misión (idempotente).
func (s *Sesion) Iniciar(id string) (*mission.Mision, error) {
	m, ok := s.Cat.Get(id)
	if !ok {
		return nil, fmt.Errorf("misión desconocida %q", id)
	}
	if !m.TieneModo(mission.ModoEmulado) {
		return nil, fmt.Errorf("la misión %s no está disponible en modo emulado", id)
	}
	if ns := m.Escenario.Namespace; ns != "" {
		s.Kube.AsegurarNamespace(ns, map[string]string{
			"pod-security.kubernetes.io/enforce": m.Escenario.PSA,
			kube.LabelMision:                     m.ID,
		})
	}
	if m.Requisitos.Taller && s.Activa != id {
		s.prepararTaller(m)
	}
	s.Activa = id
	return m, nil
}

// prepararTaller recrea el taller, construye los repositorios y siembra los archivos del escenario.
func (s *Sesion) prepararTaller(m *mission.Mision) {
	s.nuevoTaller()
	s.Sis.ActivarServicios(m.Escenario.Servicios)
	ej := ejecutorEmulado{s}
	for _, rs := range m.Escenario.Repositorios {
		for _, p := range taller.Pasos(rs) {
			for ruta, contenido := range p.Archivos {
				s.sembrarDirs(ruta)
				_ = s.FS.Sembrar(ruta, false, 0o644, vfs.UIDJugador, vfs.GIDJugador, []byte(contenido))
			}
			if len(p.Argv) > 0 {
				_, _, _ = ej.RunEnv(context.Background(), "forja", p.Env, p.Argv...)
			}
		}
	}
	for _, a := range m.Escenario.Archivos {
		modo, uid := uint32(0o644), vfs.UIDJugador
		if a.Dir {
			modo = 0o755
		}
		if a.Modo != "" {
			if n, err := strconv.ParseUint(a.Modo, 8, 32); err == nil {
				modo = uint32(n)
			}
		}
		if a.Propietario == "root" {
			uid = 0
		}
		s.sembrarDirs(a.Ruta)
		_ = s.FS.Sembrar(a.Ruta, a.Dir, modo, uid, uid, []byte(a.Contenido))
	}
	s.Sh = shell.Nuevo(s.Sis, "forja")
}

// sembrarDirs crea los padres que falten: del jugador bajo su home y de root fuera (igual que el
// tar del modo real).
func (s *Sesion) sembrarDirs(ruta string) {
	acc := ""
	for _, parte := range strings.Split(strings.TrimPrefix(path.Dir(ruta), "/"), "/") {
		if parte == "" {
			continue
		}
		acc += "/" + parte
		if _, err := s.FS.Stat(vfs.Root, acc); err == nil {
			continue
		}
		duid := 0
		if strings.HasPrefix(acc, vfs.Home+"/") {
			duid = vfs.UIDJugador
		}
		_ = s.FS.Sembrar(acc, true, 0o755, duid, duid, nil)
	}
}

// Reiniciar devuelve el escenario al estado inicial.
func (s *Sesion) Reiniciar(id string) (*mission.Mision, error) {
	m, ok := s.Cat.Get(id)
	if !ok {
		return nil, fmt.Errorf("misión desconocida %q", id)
	}
	for _, c := range m.Escenario.Limpiar.Contenedores {
		s.Docker.Eliminar(c)
	}
	if ns := m.Escenario.Namespace; ns != "" {
		s.Kube.BorrarNamespace(ns)
	}
	s.Activa = ""
	return s.Iniciar(id)
}

// Validar comprueba el estado y registra el intento en el progreso.
func (s *Sesion) Validar(id string) (game.Informe, int, error) {
	m, ok := s.Cat.Get(id)
	if !ok {
		return game.Informe{}, 0, fmt.Errorf("misión desconocida %q", id)
	}
	inf := game.Validar(context.Background(), m, s)
	xp := s.Prog.Intento(m, inf.OK, s.clock.Now())
	return inf, xp, nil
}

// Pista devuelve la siguiente pista graduada.
func (s *Sesion) Pista(id string) (int, string, error) {
	m, ok := s.Cat.Get(id)
	if !ok {
		return 0, "", fmt.Errorf("misión desconocida %q", id)
	}
	i := s.Prog.PistaUsada(m)
	return i + 1, m.Pistas[i], nil
}

// Cancelar descarta una orden a medio escribir (Ctrl+C en el prompt secundario).
func (s *Sesion) Cancelar() { s.pendiente = "" }

// Exec ejecuta una línea (o un bloque) de la terminal emulada.
func (s *Sesion) Exec(line string) Salida {
	s.informe = nil
	if s.pendiente != "" {
		line = s.pendiente + "\n" + line
		s.pendiente = ""
	}
	if len(line) <= limits.MaxArchivoVirtual && shell.Incompleta(line) {
		s.pendiente = line
		return Salida{Continuar: true, Cwd: s.Sh.Cwd, Usuario: s.Sh.Usuario}
	}
	r := s.Sh.Exec(line)
	if strings.TrimSpace(line) != "" {
		s.Kube.Tick(time.Second)
	}
	return Salida{Out: r.Out, Code: r.Code, Limpiar: s.Sh.Limpiar, Editar: s.Sh.Editar, Informe: s.informe, Cwd: s.Sh.Cwd, Usuario: s.Sh.Usuario}
}

func (s *Sesion) forja(args []string) Salida {
	sub := "help"
	if len(args) > 0 {
		sub = args[0]
	}
	id := s.Activa
	if len(args) > 1 {
		id = args[1]
	}
	needID := func() Salida {
		return Salida{Out: "forja: no hay misión activa; usa `forja start ID` (lista con `forja list`)\n", Code: 1}
	}
	switch sub {
	case "list":
		var b strings.Builder
		for _, m := range s.Cat.Todas() {
			mark := " "
			if s.Prog.Misiones[m.ID].Completada {
				mark = "✓"
			}
			fmt.Fprintf(&b, "%s N%d  %-32s %s\n", mark, m.Nivel, m.ID, m.Titulo)
		}
		return Salida{Out: b.String()}
	case "show":
		if id == "" {
			return needID()
		}
		m, ok := s.Cat.Get(id)
		if !ok {
			return Salida{Out: "forja: misión desconocida\n", Code: 1}
		}
		return Salida{Out: fmt.Sprintf("%s — %s\n\n%s\n", m.ID, m.Titulo, m.Secciones["Reto"])}
	case "start":
		m, err := s.Iniciar(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}
		}
		extra := ""
		if m.Requisitos.Taller {
			extra = " El taller se ha preparado desde cero."
		}
		return Salida{Out: fmt.Sprintf("Misión %s lista.%s Escribe `forja show` para ver el reto.\n", m.ID, extra)}
	case "reset":
		if id == "" {
			return needID()
		}
		if _, err := s.Reiniciar(id); err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}
		}
		return Salida{Out: "Escenario reiniciado.\n"}
	case "check":
		if id == "" {
			return needID()
		}
		inf, xp, err := s.Validar(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}
		}
		out := inf.Texto()
		if xp > 0 {
			out += fmt.Sprintf("+%d XP\n", xp)
		}
		code := 0
		if !inf.OK {
			code = 1
		}
		return Salida{Out: out, Code: code, Informe: &inf}
	case "hint":
		if id == "" {
			return needID()
		}
		n, p, err := s.Pista(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}
		}
		return Salida{Out: fmt.Sprintf("Pista %d/3: %s\n", n, p)}
	case "progreso":
		return Salida{Out: fmt.Sprintf("XP total: %d\n", s.Prog.XP)}
	}
	return Salida{Out: "uso: forja list | show [ID] | start ID | check [ID] | hint [ID] | reset [ID] | progreso\n"}
}
