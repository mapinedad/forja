// Package emu une los emuladores (shell, Docker, Kubernetes) en una sesión de juego.
// Este paquete se compila a WebAssembly: no debe importar os/exec ni net (verificado en CI).
package emu

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/docker"
	"github.com/mapinedad/forja/internal/emu/kube"
	"github.com/mapinedad/forja/internal/emu/shellparse"
	"github.com/mapinedad/forja/internal/emu/sim"
	"github.com/mapinedad/forja/internal/emu/vfs"
	"github.com/mapinedad/forja/internal/game"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
	"github.com/mapinedad/forja/internal/progress"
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
	},
}

// Salida de un comando de terminal.
type Salida struct {
	Out     string        `json:"out"`
	Code    int           `json:"code"`
	Limpiar bool          `json:"limpiar,omitempty"`
	Editar  string        `json:"editar,omitempty"`
	Informe *game.Informe `json:"informe,omitempty"`
}

// Sesion es el estado completo de una partida emulada.
type Sesion struct {
	Cat    *mission.Catalogo
	Prog   *progress.Progreso
	clock  *sim.Clock
	Docker *docker.Docker
	Kube   *kube.Cluster
	FS     *vfs.FS
	Activa string
	hist   []string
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
	return &Sesion{Cat: cat, Prog: progress.Nuevo(), clock: c, Docker: d, Kube: kube.New(c, r, existe), FS: vfs.New()}
}

// Probe implementa probe.Prober sobre el estado emulado.
func (s *Sesion) Probe(_ context.Context, sp probe.Spec) (any, error) {
	switch sp.Sonda {
	case mission.SondaDockerContenedor:
		return s.Docker.InspectNombre(sp.Nombre), nil
	case mission.SondaKubeObjeto:
		return s.Kube.ObjetoJSON(sp.Tipo, sp.Namespace, sp.Nombre), nil
	}
	return nil, fmt.Errorf("sonda desconocida %q", sp.Sonda)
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
	s.Activa = id
	return m, nil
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

const ayuda = `Terminal emulada de Forja. Nada de lo que escribas se ejecuta de verdad.

  docker ...    emulador de Docker   (docker help)
  kubectl ...   emulador de kubectl  (kubectl help)
  forja ...     list | show | start ID | check | hint | reset | progreso
  ls, cat, rm, pwd, echo, nano ARCHIVO (abre el editor), history, clear, help

No se emulan tuberías (|), redirecciones (>), variables ($X) ni encadenamiento (; &&).
Detalle de lo que se emula y lo que no: docs/EMULADOR.md
`

// Exec ejecuta una línea de la terminal emulada.
func (s *Sesion) Exec(line string) Salida {
	out := limits.NewRingBuffer(limits.MaxSalidaComando)
	sal := s.exec(line)
	out.Write([]byte(sal.Out))
	if out.Truncated() {
		sal.Out = "[emulador] salida truncada al último MiB\n" + out.String()
	}
	return sal
}

func (s *Sesion) exec(line string) Salida {
	toks, err := shellparse.Split(line)
	if err != nil {
		return Salida{Out: "forja-sh: " + err.Error() + "\n", Code: 2}
	}
	if len(toks) == 0 {
		return Salida{}
	}
	if len(s.hist) >= 1000 {
		s.hist = s.hist[1:]
	}
	s.hist = append(s.hist, strings.TrimSpace(line))
	cmd, args := toks[0], toks[1:]
	avanza := true
	var sal Salida
	switch cmd {
	case "help", "ayuda":
		sal, avanza = Salida{Out: ayuda}, false
	case "clear":
		sal, avanza = Salida{Limpiar: true}, false
	case "history":
		var b strings.Builder
		for i, h := range s.hist {
			fmt.Fprintf(&b, "%5d  %s\n", i+1, h)
		}
		sal, avanza = Salida{Out: b.String()}, false
	case "echo":
		sal = Salida{Out: strings.Join(args, " ") + "\n"}
	case "pwd":
		sal = Salida{Out: vfs.Home + "\n"}
	case "ls":
		dir := vfs.Home
		if len(args) > 0 {
			dir = args[len(args)-1]
		}
		names, err := s.FS.List(dir)
		if err != nil {
			sal = Salida{Out: "ls: " + err.Error() + "\n", Code: 2}
		} else if len(names) > 0 {
			sal = Salida{Out: strings.Join(names, "  ") + "\n"}
		}
	case "cat":
		var b strings.Builder
		code := 0
		for _, a := range args {
			data, err := s.FS.Read(a)
			if err != nil {
				b.WriteString("cat: " + err.Error() + "\n")
				code = 1
				continue
			}
			b.Write(data)
		}
		sal = Salida{Out: b.String(), Code: code}
	case "rm":
		code := 0
		var b strings.Builder
		for _, a := range args {
			if strings.HasPrefix(a, "-") {
				continue
			}
			if err := s.FS.Remove(a); err != nil {
				b.WriteString("rm: " + err.Error() + "\n")
				code = 1
			}
		}
		sal = Salida{Out: b.String(), Code: code}
	case "nano", "vim", "vi", "editar":
		if len(args) != 1 {
			sal = Salida{Out: "uso: nano ARCHIVO\n", Code: 2}
		} else if p, err := vfs.Resolver(args[0]); err != nil {
			sal = Salida{Out: cmd + ": " + err.Error() + "\n", Code: 1}
		} else {
			sal = Salida{Editar: p, Out: "[emulador] abriendo el editor para " + p + "\n"}
		}
		avanza = false
	case "docker":
		r := s.Docker.Exec(args)
		sal = Salida{Out: r.Out, Code: r.Code}
	case "kubectl", "k":
		r := s.Kube.Exec(args, s.FS.Read)
		sal = Salida{Out: r.Out, Code: r.Code}
	case "forja":
		sal, avanza = s.forja(args)
	case "sudo":
		sal = Salida{Out: "forja-sh: [emulador] no necesitas sudo aquí\n", Code: 1}
	default:
		sal = Salida{Out: fmt.Sprintf("forja-sh: %s: orden no encontrada (escribe `help`)\n", cmd), Code: 127}
	}
	if avanza {
		s.Kube.Tick(time.Second)
	}
	return sal
}

func (s *Sesion) forja(args []string) (Salida, bool) {
	sub := "help"
	if len(args) > 0 {
		sub = args[0]
	}
	id := s.Activa
	if len(args) > 1 {
		id = args[1]
	}
	needID := func() (Salida, bool) {
		return Salida{Out: "forja: no hay misión activa; usa `forja start ID` (lista con `forja list`)\n", Code: 1}, false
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
		return Salida{Out: b.String()}, false
	case "show":
		if id == "" {
			return needID()
		}
		m, ok := s.Cat.Get(id)
		if !ok {
			return Salida{Out: "forja: misión desconocida\n", Code: 1}, false
		}
		return Salida{Out: fmt.Sprintf("%s — %s\n\n%s\n", m.ID, m.Titulo, m.Secciones["Reto"])}, false
	case "start":
		m, err := s.Iniciar(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}, false
		}
		return Salida{Out: fmt.Sprintf("Misión %s lista. Escribe `forja show` para ver el reto.\n", m.ID)}, false
	case "reset":
		if id == "" {
			return needID()
		}
		if _, err := s.Reiniciar(id); err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}, false
		}
		return Salida{Out: "Escenario reiniciado.\n"}, false
	case "check":
		if id == "" {
			return needID()
		}
		inf, xp, err := s.Validar(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}, false
		}
		out := inf.Texto()
		if xp > 0 {
			out += fmt.Sprintf("+%d XP\n", xp)
		}
		code := 0
		if !inf.OK {
			code = 1
		}
		return Salida{Out: out, Code: code, Informe: &inf}, false
	case "hint":
		if id == "" {
			return needID()
		}
		n, p, err := s.Pista(id)
		if err != nil {
			return Salida{Out: "forja: " + err.Error() + "\n", Code: 1}, false
		}
		return Salida{Out: fmt.Sprintf("Pista %d/3: %s\n", n, p)}, false
	case "progreso":
		return Salida{Out: fmt.Sprintf("XP total: %d\n", s.Prog.XP)}, false
	}
	return Salida{Out: "uso: forja list | show [ID] | start ID | check [ID] | hint [ID] | reset [ID] | progreso\n"}, false
}
