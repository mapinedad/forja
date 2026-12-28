// Comando forja: modo real (local y Codespaces) del juego.
package main

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mapinedad/forja/internal/api"
	"github.com/mapinedad/forja/internal/game"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
	"github.com/mapinedad/forja/internal/progress"
	"github.com/mapinedad/forja/internal/real"
	"github.com/mapinedad/forja/internal/server"
	"github.com/mapinedad/forja/missions"
)

//go:embed all:webdist
var webdist embed.FS

const uso = `forja — aprende contenedores, orquestación e IaC jugando (modo real).

Uso:
  forja doctor                 revisa requisitos (no modifica nada)
  forja list                   lista las misiones
  forja show ID                muestra el reto
  forja start ID               prepara el escenario (crea el clúster kind "forja" si hace falta)
  forja shell                  abre una terminal en el taller (misiones de prerrequisitos)
  forja env                    imprime export KUBECONFIG=...; úsalo así: eval "$(forja env)"
  forja check [ID]             valida el ESTADO de la misión activa
  forja hint [ID]              siguiente pista graduada
  forja reset [ID] [--si]      vuelve al estado inicial de la misión
  forja clean [--all] [--si]   borra SOLO lo creado por Forja (lista y pide confirmación)
  forja ui [--puerto N]        interfaz web local en 127.0.0.1 con token
  forja codespace              consumo de Codespaces y cómo detenerlo o borrarlo
  forja export [ARCHIVO]       exporta tu progreso (JSON)
  forja import ARCHIVO         importa progreso
  forja version

Forja nunca modifica ~/.kube/config ni recursos que no haya creado.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Stdin))
}

type app struct {
	cat  *mission.Catalogo
	env  *real.Entorno
	out  io.Writer
	err  io.Writer
	in   *bufio.Reader
	prog string
}

func run(ctx context.Context, args []string, out, errw io.Writer, in io.Reader) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, uso)
		return 0
	}
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		fmt.Fprintln(errw, "error cargando misiones:", err)
		return 2
	}
	env, err := real.NuevoEntorno()
	if err != nil {
		fmt.Fprintln(errw, "error:", err)
		return 2
	}
	a := &app{cat: cat, env: env, out: out, err: errw, in: bufio.NewReader(in), prog: progresoPath()}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Fprintf(out, "forja %s (kind %s, %s)\n", api.Version, "v0.33.0", real.NodoImagen)
		return 0
	case "doctor":
		return a.doctor(ctx)
	case "list":
		return a.list()
	case "show":
		return a.show(rest)
	case "start":
		return a.start(ctx, rest)
	case "env":
		fmt.Fprintf(out, "export KUBECONFIG=%s\n", shellQuote(env.Kubeconfig()))
		return 0
	case "check":
		return a.check(ctx, rest)
	case "hint":
		return a.hint(rest)
	case "reset":
		return a.reset(ctx, rest)
	case "clean":
		return a.clean(ctx, rest)
	case "ui":
		return a.ui(ctx, rest)
	case "codespace":
		return a.codespace()
	case "export":
		return a.exportar(rest)
	case "import":
		return a.importar(rest)
	case "shell":
		return a.shell(ctx)
	case "captura":
		return a.captura(ctx, rest) // solo CI/desarrollo: guarda lo que observan las sondas (golden)
	}
	fmt.Fprintf(errw, "comando desconocido %q\n\n%s", cmd, uso)
	return 2
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func progresoPath() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "forja", "progreso.json")
}

func (a *app) leerProgreso() *progress.Progreso {
	b, err := os.ReadFile(a.prog)
	if err != nil {
		return progress.Nuevo()
	}
	p, err := progress.Importar(b, a.cat)
	if err != nil {
		fmt.Fprintln(a.err, "aviso: progreso local ilegible, se empieza de cero:", err)
		return progress.Nuevo()
	}
	return p
}

func (a *app) guardarProgreso(p *progress.Progreso) error {
	b, err := p.Exportar()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.prog), 0o700); err != nil {
		return err
	}
	tmp := a.prog + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.prog)
}

func (a *app) mision(rest []string) (*mission.Mision, error) {
	id := ""
	for _, r := range rest {
		if !strings.HasPrefix(r, "-") {
			id = r
			break
		}
	}
	if id == "" {
		id = a.env.LeerSesion().Activa
	}
	if id == "" {
		return nil, errors.New("no hay misión activa: usa `forja start ID` (lista con `forja list`)")
	}
	m, ok := a.cat.Get(id)
	if !ok {
		return nil, fmt.Errorf("misión desconocida %q", id)
	}
	return m, nil
}

func (a *app) doctor(ctx context.Context) int {
	malos := 0
	for _, c := range a.env.Doctor(ctx) {
		mark := "✓"
		switch {
		case c.Aviso:
			mark = "!"
		case !c.OK:
			mark = "✗"
			malos++
		}
		fmt.Fprintf(a.out, "%s %-11s %s\n", mark, c.Nombre, c.Detalle)
	}
	if malos > 0 {
		fmt.Fprintf(a.out, "\n%d requisito(s) sin cumplir. Las misiones de Docker solo necesitan docker; las de Kubernetes, también kind y kubectl.\n", malos)
		return 1
	}
	return 0
}

func (a *app) list() int {
	p := a.leerProgreso()
	for _, m := range a.cat.Todas() {
		mark := " "
		if p.Misiones[m.ID].Completada {
			mark = "✓"
		}
		fmt.Fprintf(a.out, "%s N%d  %-32s %s  [%s]\n", mark, m.Nivel, m.ID, m.Titulo, strings.Join(m.Modos, ", "))
	}
	fmt.Fprintf(a.out, "\nXP total: %d\n", p.XP)
	return 0
}

func (a *app) show(rest []string) int {
	m, err := a.mision(rest)
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	fmt.Fprintf(a.out, "%s — %s (nivel %d, %d XP, ~%d min)\n", m.ID, m.Titulo, m.Nivel, m.XP, m.DuracionMin)
	fmt.Fprintf(a.out, "Requisitos: %d CPU, %d MB RAM, %d MB disco; herramientas: %s\n", m.Requisitos.CPU, m.Requisitos.RAMMB, m.Requisitos.DiscoMB, strings.Join(m.Requisitos.Herramientas, ", "))
	for _, s := range []string{"Caso real", "Concepto", "Reto"} {
		fmt.Fprintf(a.out, "\n## %s\n\n%s\n", s, m.Secciones[s])
	}
	return 0
}

func (a *app) start(ctx context.Context, rest []string) int {
	if len(rest) == 0 {
		fmt.Fprintln(a.err, "uso: forja start ID")
		return 2
	}
	m, err := a.mision(rest)
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	if err := a.env.Iniciar(ctx, m, func(s string) { fmt.Fprintln(a.out, s) }); err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	fmt.Fprintf(a.out, "Misión %s lista. Lee el reto con `forja show` y valida con `forja check`.\n", m.ID)
	if m.Requisitos.Cluster {
		fmt.Fprintln(a.out, "En tu terminal ejecuta antes:  eval \"$(forja env)\"   (kubectl apuntará al clúster del juego)")
	}
	return 0
}

func (a *app) check(ctx context.Context, rest []string) int {
	m, err := a.mision(rest)
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	inf := game.Validar(ctx, m, real.Prober{E: a.env})
	fmt.Fprint(a.out, inf.Texto())
	p := a.leerProgreso()
	if xp := p.Intento(m, inf.OK, time.Now()); xp > 0 {
		fmt.Fprintf(a.out, "+%d XP (total %d)\n", xp, p.XP)
	}
	if err := a.guardarProgreso(p); err != nil {
		fmt.Fprintln(a.err, "aviso: no se pudo guardar el progreso:", err)
	}
	if !inf.OK {
		return 1
	}
	return 0
}

func (a *app) hint(rest []string) int {
	m, err := a.mision(rest)
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	p := a.leerProgreso()
	i := p.PistaUsada(m)
	_ = a.guardarProgreso(p)
	fmt.Fprintf(a.out, "Pista %d/%d: %s\n", i+1, len(m.Pistas), m.Pistas[i])
	return 0
}

func tieneFlag(rest []string, f string) bool {
	for _, r := range rest {
		if r == f {
			return true
		}
	}
	return false
}

func (a *app) confirmar(plan []real.Objeto, si bool) bool {
	if len(plan) == 0 {
		fmt.Fprintln(a.out, "Nada que borrar.")
		return false
	}
	fmt.Fprintln(a.out, "Se borrará:")
	for _, o := range plan {
		fmt.Fprintf(a.out, "  - %s %s (%s)\n", o.Tipo, o.Nombre, o.Motivo)
	}
	if si {
		return true
	}
	fmt.Fprint(a.out, "¿Continuar? [s/N] ")
	l, _ := a.in.ReadString('\n')
	l = strings.ToLower(strings.TrimSpace(l))
	return l == "s" || l == "si" || l == "sí" || l == "y" || l == "yes"
}

func (a *app) reset(ctx context.Context, rest []string) int {
	m, err := a.mision(rest)
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	plan, err := a.env.Plan(ctx, []*mission.Mision{m}, false)
	if err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	if len(plan) > 0 {
		if !a.confirmar(plan, tieneFlag(rest, "--si")) {
			fmt.Fprintln(a.out, "Cancelado.")
			return 1
		}
		if err := a.env.Ejecutar(ctx, plan, []*mission.Mision{m}); err != nil {
			fmt.Fprintln(a.err, "error:", err)
			return 1
		}
	} else if err := a.env.Ejecutar(ctx, nil, []*mission.Mision{m}); err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	return a.start(ctx, []string{m.ID})
}

func (a *app) clean(ctx context.Context, rest []string) int {
	todo := tieneFlag(rest, "--all")
	plan, err := a.env.Plan(ctx, a.cat.Todas(), todo)
	if err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	if !a.confirmar(plan, tieneFlag(rest, "--si")) {
		return 0
	}
	if err := a.env.Ejecutar(ctx, plan, a.cat.Todas()); err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	fmt.Fprintln(a.out, "Limpieza terminada.")
	return 0
}

func (a *app) codespace() int {
	if os.Getenv("CODESPACES") != "true" {
		fmt.Fprintln(a.out, "No estás en un Codespace. Este comando explica el consumo cuando juegas en GitHub Codespaces.")
	} else {
		fmt.Fprintf(a.out, "Codespace: %s\n", os.Getenv("CODESPACE_NAME"))
	}
	fmt.Fprint(a.out, `
Consumo (cuentas personales GitHub Free, verificado el 2026-12-23 en docs.github.com):
  - 120 core-hours y 15 GB-mes de almacenamiento al mes. Una máquina de 2 núcleos gasta 2 core-hours por hora:
    unas 60 horas de juego al mes.
  - El almacenamiento se cobra mientras el Codespace EXISTE, aunque esté detenido.

Al terminar de jugar:
  Detener (deja de consumir horas de cómputo):  gh codespace stop -c "$CODESPACE_NAME"
  Borrar  (deja de consumir almacenamiento):     gh codespace delete -c "$CODESPACE_NAME"
  O desde la web: https://github.com/codespaces  (menú ··· → Stop codespace / Delete)

Tu progreso vive en el Codespace: antes de borrarlo, ejecuta  forja export progreso.json  y descárgalo.
`)
	return 0
}

func (a *app) exportar(rest []string) int {
	b, err := a.leerProgreso().Exportar()
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	if len(rest) == 0 {
		fmt.Fprintln(a.out, string(b))
		return 0
	}
	if err := os.WriteFile(rest[0], b, 0o600); err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	fmt.Fprintln(a.out, "Progreso exportado a", rest[0])
	return 0
}

func (a *app) importar(rest []string) int {
	if len(rest) != 1 {
		fmt.Fprintln(a.err, "uso: forja import ARCHIVO")
		return 2
	}
	b, err := os.ReadFile(rest[0])
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	p, err := progress.Importar(b, a.cat)
	if err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	if err := a.guardarProgreso(p); err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	fmt.Fprintf(a.out, "Progreso importado: %d XP.\n", p.XP)
	return 0
}

func (a *app) ui(ctx context.Context, rest []string) int {
	fsx := flag.NewFlagSet("ui", flag.ContinueOnError)
	fsx.SetOutput(a.err)
	puerto := fsx.Int("puerto", 0, "puerto local (0 = aleatorio)")
	if err := fsx.Parse(rest); err != nil {
		return 2
	}
	l, err := server.Escuchar(*puerto)
	if err != nil {
		fmt.Fprintln(a.err, "error:", err)
		return 1
	}
	p := l.Addr().(interface{ String() string }).String()
	port := 0
	fmt.Sscanf(p[strings.LastIndex(p, ":")+1:], "%d", &port)
	tok, err := server.NuevoToken()
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	sub, _ := fs.Sub(webdist, "webdist")
	cfg := server.Config{Codespace: os.Getenv("CODESPACE_NAME"), DominioFwd: os.Getenv("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN")}
	s := server.Nuevo(&ops{a: a}, tok, port, cfg, sub)
	hs := s.HTTPServer()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = hs.Shutdown(c)
	}()
	url := fmt.Sprintf("http://127.0.0.1:%d/#modo=real&t=%s", port, tok)
	fmt.Fprintf(a.out, "Interfaz local lista. Abre en tu navegador (no compartas este enlace: contiene tu token):\n\n  %s\n\n", url)
	if cfg.Codespace != "" && cfg.DominioFwd != "" {
		fmt.Fprintf(a.out, "En Codespaces, deja el puerto %d como PRIVADO y abre:\n  https://%s-%d.%s/#modo=real&t=%s\n\n", port, cfg.Codespace, port, cfg.DominioFwd, tok)
	}
	fmt.Fprintln(a.out, "Ctrl+C para salir.")
	if err := hs.Serve(l); err != nil && !errors.Is(err, httpErrServerClosed) {
		fmt.Fprintln(a.err, err)
		return 1
	}
	return 0
}

// captura guarda, para cada validación, el documento que observa la sonda real (golden).
func (a *app) captura(ctx context.Context, rest []string) int {
	if len(rest) != 2 {
		fmt.Fprintln(a.err, "uso: forja captura ID DIRECTORIO")
		return 2
	}
	m, err := a.mision(rest[:1])
	if err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	if err := os.MkdirAll(rest[1], 0o755); err != nil {
		fmt.Fprintln(a.err, err)
		return 1
	}
	p := real.Prober{E: a.env}
	for _, v := range m.Validacion {
		doc, err := p.Probe(ctx, probe.FromValidacion(v))
		if err != nil || doc == nil {
			fmt.Fprintf(a.err, "captura %s %s: %v (existe=%v)\n", v.Sonda, v.Clave(), err, doc != nil)
			return 1
		}
		b, _ := json.MarshalIndent(doc, "", "  ")
		f := filepath.Join(rest[1], v.Sonda+"-"+v.Clave()+".json")
		if err := os.WriteFile(f, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(a.err, err)
			return 1
		}
		fmt.Fprintln(a.out, "capturado", f)
	}
	return 0
}

// shell abre una terminal en el taller. Sin terminal interactiva (CI), ejecuta el script de stdin.
func (a *app) shell(ctx context.Context) int {
	fi, err := os.Stdin.Stat()
	interactivo := err == nil && fi.Mode()&os.ModeCharDevice != 0
	code, err := a.env.Shell(ctx, interactivo)
	if err != nil {
		fmt.Fprintln(a.err, "error:", err)
	}
	return code
}
