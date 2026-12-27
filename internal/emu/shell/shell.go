// Package shell es el intérprete de la terminal emulada: analiza bash con mvdan.cc/sh/v3/syntax
// (el analizador real de shfmt) y evalúa un subconjunto acotado sobre el sistema de archivos
// virtual. Nunca ejecuta procesos reales: los "comandos" son funciones Go (se compila a WASM).
package shell

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/pattern"
	"mvdan.cc/sh/v3/syntax"

	"github.com/mapinedad/forja/internal/emu/vfs"
	"github.com/mapinedad/forja/internal/limits"
)

// Límites del intérprete (bucles infinitos, recursión y salida).
const (
	MaxPasos       = 50000 // comandos simples por línea de terminal
	MaxProfundidad = 64    // funciones, scripts y subshells anidados
	MaxPipe        = 1 << 20
)

// Comando es la implementación Go de una orden.
type Comando func(c *Ctx) int

// Ctx es el contexto de ejecución de una orden.
type Ctx struct {
	Sh   *Shell
	Args []string
	In   io.Reader
	Out  io.Writer
	Err  io.Writer
	Bg   bool // lanzada con &
}

// Nombre devuelve el nombre de la orden.
func (c *Ctx) Nombre() string { return c.Args[0] }

// Abs resuelve una ruta contra el directorio actual.
func (c *Ctx) Abs(p string) string { return vfs.Abs(c.Sh.Cwd, p) }

// Errf escribe "orden: mensaje" en la salida de error.
func (c *Ctx) Errf(format string, a ...any) {
	fmt.Fprintf(c.Err, "%s: %s\n", c.Args[0], fmt.Sprintf(format, a...))
}

// Leer lee la entrada completa (acotada).
func (c *Ctx) Leer() []byte {
	if c.In == nil {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(c.In, MaxPipe))
	return b
}

// Shell es el estado de la terminal emulada de un usuario.
type Shell struct {
	FS      *vfs.FS
	Sis     *Sistema
	Cwd     string
	Cred    vfs.Cred
	Usuario string
	vars    map[string]expand.Variable
	funcs   map[string]*syntax.Stmt
	pos     []string // $1...
	nombre  string   // $0
	ultimo  int      // $?
	optE    bool
	optU    bool
	optPipe bool
	optX    bool
	pasos   int
	prof    int
	cond    int // >0 dentro de una condición (if, while, &&, ||, !): set -e no aplica
	term    io.Writer
	// Señales para la interfaz.
	Editar  string
	Limpiar bool
	Hist    []string
}

type exitErr struct{ code int }
type breakErr struct{ n int }
type contErr struct{ n int }
type returnErr struct{ code int }

func (e exitErr) Error() string   { return "exit" }
func (e breakErr) Error() string  { return "break" }
func (e contErr) Error() string   { return "continue" }
func (e returnErr) Error() string { return "return" }

var errPasos = errors.New("demasiados comandos en una sola línea (¿bucle infinito?)")

// Nuevo crea un shell de login para usuario en sis.
func Nuevo(sis *Sistema, usuario string) *Shell {
	s := &Shell{FS: sis.FS, Sis: sis, vars: map[string]expand.Variable{}, funcs: map[string]*syntax.Stmt{}, nombre: "bash"}
	s.Login(usuario)
	return s
}

// Login reinicia el entorno como el de un shell de login de usuario.
func (s *Shell) Login(usuario string) {
	u, ok := s.Sis.Usuario(usuario)
	if !ok {
		u = Usuario{Nombre: usuario, UID: vfs.UIDJugador, GID: vfs.GIDJugador, Home: vfs.Home, Shell: "/bin/bash"}
	}
	s.Usuario = u.Nombre
	s.Cred = s.Sis.Cred(u)
	s.vars = map[string]expand.Variable{}
	for k, v := range map[string]string{
		"HOME": u.Home, "USER": u.Nombre, "LOGNAME": u.Nombre, "SHELL": u.Shell, "LANG": "C.UTF-8",
		"PATH": "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "HOSTNAME": s.Sis.Hostname,
		"TERM": "xterm-256color",
	} {
		s.vars[k] = expand.Variable{Set: true, Exported: true, Kind: expand.String, Str: v}
	}
	s.vars["IFS"] = expand.Variable{Set: true, Kind: expand.String, Str: " \t\n"}
	s.vars["BASH_VERSION"] = expand.Variable{Set: true, Kind: expand.String, Str: "5.2-emulado"}
	s.Cwd = u.Home
	if _, err := s.FS.Stat(s.Cred, u.Home); err != nil {
		s.Cwd = "/"
	}
	s.setVar("PWD", s.Cwd, true)
	// ~/.profile (que a su vez lee ~/.bashrc) añade ~/bin y ~/.local/bin al PATH si existen,
	// como en Debian.
	for _, p := range []string{"/etc/profile", u.Home + "/.profile"} {
		if data, err := s.FS.Leer(s.Cred, p); err == nil {
			_ = s.EjecutarScript(string(data), p, nil, io.Discard, io.Discard, nil)
		}
	}
	s.ultimo = 0
}

// Resultado de una línea de terminal.
type Resultado struct {
	Out  string
	Code int
	// Incompleta indica que falta texto para cerrar la orden (comillas, if, heredoc...): la
	// terminal debe pedir otra línea con el prompt secundario, como bash.
	Incompleta bool
}

// Incompleta indica si src es una orden a medio escribir: comillas o bloques sin cerrar, o un
// heredoc cuyo delimitador aún no ha aparecido (el analizador lo daría por vacío).
func Incompleta(src string) bool {
	f, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(src), "")
	if err != nil {
		return syntax.IsIncomplete(err)
	}
	falta := false
	syntax.Walk(f, func(n syntax.Node) bool {
		r, ok := n.(*syntax.Redirect)
		if !ok || (r.Op != syntax.Hdoc && r.Op != syntax.DashHdoc) || r.Word == nil || falta {
			return !falta
		}
		ini, fin := int(r.Word.Pos().Offset()), int(r.Word.End().Offset())
		if ini < 0 || fin > len(src) || ini >= fin {
			return true
		}
		delim := strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(src[ini:fin])
		resto := src[fin:]
		if i := strings.IndexByte(resto, '\n'); i >= 0 {
			resto = resto[i+1:]
		} else {
			resto = ""
		}
		for _, l := range strings.Split(resto, "\n") {
			if r.Op == syntax.DashHdoc {
				l = strings.TrimLeft(l, "\t")
			}
			if l == delim {
				return true
			}
		}
		falta = true
		return false
	})
	return falta
}

// Exec analiza y ejecuta una línea (o un bloque de varias líneas).
func (s *Shell) Exec(src string) Resultado {
	var out bytes.Buffer
	w := &acotado{w: &out, max: limits.MaxSalidaComando}
	if strings.TrimSpace(src) != "" {
		if len(s.Hist) >= 1000 {
			s.Hist = s.Hist[1:]
		}
		s.Hist = append(s.Hist, strings.TrimSpace(src))
	}
	s.pasos = 0
	s.Editar, s.Limpiar = "", false
	s.term = w
	if Incompleta(src) {
		return Resultado{Incompleta: true}
	}
	code := s.EjecutarScript(src, "", nil, w, w, nil)
	return Resultado{Out: out.String(), Code: code}
}

// EjecutarScript ejecuta código de shell con su propia lista de argumentos posicionales (nil = los
// actuales). Devuelve el código de salida.
func (s *Shell) EjecutarScript(src, nombre string, args []string, out, errw io.Writer, in io.Reader) int {
	if len(src) > limits.MaxArchivoVirtual {
		fmt.Fprintln(errw, "bash: script demasiado grande para el emulador")
		return 2
	}
	f, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(src), nombre)
	if err != nil {
		fmt.Fprintf(errw, "bash: error de sintaxis: %v\n", limpiarErrSintaxis(err))
		s.ultimo = 2
		return 2
	}
	if args != nil {
		viejoPos, viejoNom := s.pos, s.nombre
		s.pos, s.nombre = args, nombre
		defer func() { s.pos, s.nombre = viejoPos, viejoNom }()
	}
	io3 := stdio{in: in, out: out, err: errw}
	err = s.stmts(f.Stmts, io3)
	var ex exitErr
	switch {
	case errors.As(err, &ex):
		s.ultimo = ex.code
	case errors.Is(err, errPasos):
		fmt.Fprintf(errw, "bash: [emulador] %v\n", err)
		s.ultimo = 130
	case err != nil:
		var r returnErr
		if errors.As(err, &r) {
			s.ultimo = r.code
		}
	}
	return s.ultimo
}

func limpiarErrSintaxis(err error) string {
	m := err.Error()
	if i := strings.Index(m, ":"); i >= 0 && strings.Count(m[:i], " ") == 0 {
		return m
	}
	return m
}

type stdio struct {
	in       io.Reader
	out, err io.Writer
}

func (s *Shell) stmts(list []*syntax.Stmt, io3 stdio) error {
	for _, st := range list {
		if err := s.stmt(st, io3); err != nil {
			return err
		}
	}
	return nil
}

func (s *Shell) stmt(st *syntax.Stmt, io3 stdio) error {
	if st.Background {
		return s.fondo(st, io3)
	}
	if st.Negated {
		s.cond++
	}
	io2, fin, err := s.redirigir(st.Redirs, io3)
	if err != nil {
		fmt.Fprintf(io3.err, "bash: %v\n", err)
		s.ultimo = 1
		if st.Negated {
			s.cond--
		}
		return s.errexit()
	}
	err = s.cmd(st.Cmd, io2)
	if ferr := fin(); ferr != nil && err == nil {
		fmt.Fprintf(io3.err, "bash: %v\n", ferr)
		s.ultimo = 1
	}
	if st.Negated {
		s.cond--
		if err == nil {
			if s.ultimo == 0 {
				s.ultimo = 1
			} else {
				s.ultimo = 0
			}
		}
	}
	return err
}

// errexit implementa set -e para fallos fuera de condiciones.
func (s *Shell) errexit() error {
	if s.optE && s.ultimo != 0 && s.cond == 0 {
		return exitErr{s.ultimo}
	}
	return nil
}

func (s *Shell) cmd(c syntax.Command, io3 stdio) error {
	if c == nil {
		return nil
	}
	switch x := c.(type) {
	case *syntax.CallExpr:
		return s.call(x, io3)
	case *syntax.BinaryCmd:
		switch x.Op {
		case syntax.AndStmt, syntax.OrStmt:
			s.cond++
			err := s.stmt(x.X, io3)
			s.cond--
			if err != nil {
				return err
			}
			if (s.ultimo == 0) == (x.Op == syntax.AndStmt) {
				return s.stmt(x.Y, io3)
			}
			return nil
		case syntax.Pipe, syntax.PipeAll:
			return s.tuberia(x, io3)
		}
	case *syntax.Block:
		return s.stmts(x.Stmts, io3)
	case *syntax.Subshell:
		return s.subshell(func() error { return s.stmts(x.Stmts, io3) })
	case *syntax.IfClause:
		for cl := x; cl != nil; cl = cl.Else {
			if len(cl.Cond) == 0 {
				return s.stmts(cl.Then, io3)
			}
			s.cond++
			err := s.stmts(cl.Cond, io3)
			s.cond--
			if err != nil {
				return err
			}
			if s.ultimo == 0 {
				return s.stmts(cl.Then, io3)
			}
		}
		s.ultimo = 0
		return nil
	case *syntax.WhileClause:
		return s.mientras(x, io3)
	case *syntax.ForClause:
		return s.para(x, io3)
	case *syntax.CaseClause:
		return s.caso(x, io3)
	case *syntax.FuncDecl:
		if x.Name == nil || x.Body == nil {
			fmt.Fprintln(io3.err, "bash: error de sintaxis: función sin nombre")
			s.ultimo = 2
			return nil
		}
		s.funcs[x.Name.Value] = x.Body
		s.ultimo = 0
		return nil
	case *syntax.ArithmCmd:
		n, err := expand.Arithm(s.cfg(io3), x.X)
		if err != nil {
			fmt.Fprintf(io3.err, "bash: %v\n", err)
			s.ultimo = 1
			return s.errexit()
		}
		s.ultimo = b2i(n == 0)
		return s.errexit()
	case *syntax.LetClause:
		n := 0
		for _, e := range x.Exprs {
			v, err := expand.Arithm(s.cfg(io3), e)
			if err != nil {
				fmt.Fprintf(io3.err, "bash: let: %v\n", err)
				s.ultimo = 1
				return s.errexit()
			}
			n = v
		}
		s.ultimo = b2i(n == 0)
		return s.errexit()
	case *syntax.TestClause:
		ok, err := s.testExpr(x.X, io3)
		if err != nil {
			fmt.Fprintf(io3.err, "bash: %v\n", err)
			s.ultimo = 2
			return s.errexit()
		}
		s.ultimo = b2i(!ok)
		return s.errexit()
	case *syntax.DeclClause:
		return s.decl(x, io3)
	case *syntax.TimeClause:
		if x.Stmt != nil {
			if err := s.stmt(x.Stmt, io3); err != nil {
				return err
			}
		}
		fmt.Fprintf(io3.err, "\nreal\t0m0.001s\nuser\t0m0.000s\nsys\t0m0.000s\n")
		return nil
	}
	fmt.Fprintf(io3.err, "bash: [emulador] construcción de shell no soportada: %T\n", c)
	s.ultimo = 2
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// subshell aísla variables, directorio y opciones (no las funciones ni los archivos).
func (s *Shell) subshell(fn func() error) error {
	s.prof++
	defer func() { s.prof-- }()
	if s.prof > MaxProfundidad {
		return errPasos
	}
	vars := make(map[string]expand.Variable, len(s.vars))
	for k, v := range s.vars {
		vars[k] = v
	}
	funcs := make(map[string]*syntax.Stmt, len(s.funcs))
	for k, v := range s.funcs {
		funcs[k] = v
	}
	cwd, cred, usr, e, u, p := s.Cwd, s.Cred, s.Usuario, s.optE, s.optU, s.optPipe
	err := fn()
	var ex exitErr
	if errors.As(err, &ex) {
		s.ultimo = ex.code
		err = nil
	}
	s.vars, s.funcs, s.Cwd, s.Cred, s.Usuario, s.optE, s.optU, s.optPipe = vars, funcs, cwd, cred, usr, e, u, p
	if err != nil {
		return err
	}
	return s.errexit()
}

func (s *Shell) tuberia(x *syntax.BinaryCmd, io3 stdio) error {
	// Se aplana a izquierda: a | b | c.
	var partes []*syntax.Stmt
	var todo []bool
	var aplanar func(st *syntax.Stmt, all bool)
	aplanar = func(st *syntax.Stmt, all bool) {
		if b, ok := st.Cmd.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) && len(st.Redirs) == 0 && !st.Negated {
			aplanar(b.X, b.Op == syntax.PipeAll)
			aplanar(b.Y, all)
			return
		}
		partes = append(partes, st)
		todo = append(todo, all)
	}
	aplanar(x.X, x.Op == syntax.PipeAll)
	aplanar(x.Y, false)
	var entrada io.Reader = io3.in
	codigos := make([]int, len(partes))
	for i, st := range partes {
		var buf bytes.Buffer
		sal := io3.out
		errw := io3.err
		if i < len(partes)-1 {
			sal = &acotado{w: &buf, max: MaxPipe}
			if todo[i] {
				errw = sal
			}
		}
		// Cada parte corre en un subshell (como en bash, salvo lastpipe).
		err := s.subshell(func() error { return s.stmt(st, stdio{in: entrada, out: sal, err: errw}) })
		if err != nil {
			return err
		}
		codigos[i] = s.ultimo
		entrada = bytes.NewReader(buf.Bytes())
	}
	if s.optPipe {
		for i := len(codigos) - 1; i >= 0; i-- {
			if codigos[i] != 0 {
				s.ultimo = codigos[i]
				break
			}
		}
	}
	return s.errexit()
}

func (s *Shell) mientras(x *syntax.WhileClause, io3 stdio) error {
	ultimo := 0
	for {
		s.cond++
		err := s.stmts(x.Cond, io3)
		s.cond--
		if err != nil {
			return err
		}
		if (s.ultimo == 0) == x.Until {
			break
		}
		err = s.stmts(x.Do, io3)
		ultimo = s.ultimo
		if done, err2 := bucleCtl(err); done || err2 != nil {
			if err2 != nil {
				return err2
			}
			break
		}
	}
	s.ultimo = ultimo
	return nil
}

// bucleCtl interpreta break/continue: devuelve (salir del bucle, error a propagar).
func bucleCtl(err error) (bool, error) {
	var b breakErr
	var c contErr
	switch {
	case err == nil:
		return false, nil
	case errors.As(err, &b):
		if b.n > 1 {
			return true, breakErr{b.n - 1}
		}
		return true, nil
	case errors.As(err, &c):
		if c.n > 1 {
			return true, contErr{c.n - 1}
		}
		return false, nil
	}
	return true, err
}

func (s *Shell) para(x *syntax.ForClause, io3 stdio) error {
	switch l := x.Loop.(type) {
	case *syntax.WordIter:
		var items []string
		if l.InPos.IsValid() {
			var err error
			items, err = s.campos(io3, l.Items...)
			if err != nil {
				fmt.Fprintf(io3.err, "bash: %v\n", err)
				s.ultimo = 1
				return s.errexit()
			}
		} else {
			items = append([]string(nil), s.pos...)
		}
		s.ultimo = 0
		for _, it := range items {
			s.setVar(l.Name.Value, it, false)
			err := s.stmts(x.Do, io3)
			if done, err2 := bucleCtl(err); done || err2 != nil {
				return err2
			}
		}
	case *syntax.CStyleLoop:
		cfg := s.cfg(io3)
		if l.Init != nil {
			if _, err := expand.Arithm(cfg, l.Init); err != nil {
				return s.fallo(io3, err)
			}
		}
		for {
			if l.Cond != nil {
				n, err := expand.Arithm(cfg, l.Cond)
				if err != nil {
					return s.fallo(io3, err)
				}
				if n == 0 {
					break
				}
			}
			err := s.stmts(x.Do, io3)
			if done, err2 := bucleCtl(err); done || err2 != nil {
				return err2
			}
			if l.Post != nil {
				if _, err := expand.Arithm(cfg, l.Post); err != nil {
					return s.fallo(io3, err)
				}
			}
		}
	}
	return nil
}

func (s *Shell) fallo(io3 stdio, err error) error {
	fmt.Fprintf(io3.err, "bash: %v\n", err)
	s.ultimo = 1
	return s.errexit()
}

func (s *Shell) caso(x *syntax.CaseClause, io3 stdio) error {
	cfg := s.cfg(io3)
	w, err := expand.Literal(cfg, x.Word)
	if err != nil {
		return s.fallo(io3, err)
	}
	s.ultimo = 0
	for i := 0; i < len(x.Items); i++ {
		it := x.Items[i]
		for _, p := range it.Patterns {
			pat, err := expand.Pattern(cfg, p)
			if err != nil {
				return s.fallo(io3, err)
			}
			if coincide(pat, w) {
				if err := s.stmts(it.Stmts, io3); err != nil {
					return err
				}
				for it.Op == syntax.Fallthrough && i+1 < len(x.Items) {
					i++
					it = x.Items[i]
					if err := s.stmts(it.Stmts, io3); err != nil {
						return err
					}
				}
				return nil
			}
		}
	}
	return nil
}

var cacheRe = map[string]*regexp.Regexp{}

func coincide(pat, s string) bool {
	re, ok := cacheRe[pat]
	if !ok {
		expr, err := pattern.Regexp(pat, pattern.EntireString)
		if err != nil {
			return false
		}
		re, err = regexp.Compile(expr)
		if err != nil {
			return false
		}
		if len(cacheRe) > 512 {
			cacheRe = map[string]*regexp.Regexp{}
		}
		cacheRe[pat] = re
	}
	return re.MatchString(s)
}

func (s *Shell) decl(x *syntax.DeclClause, io3 stdio) error {
	cfg := s.cfg(io3)
	variante := x.Variant.Value
	s.ultimo = 0
	if len(x.Args) == 0 && (variante == "export" || variante == "declare") {
		nombres := make([]string, 0, len(s.vars))
		for k, v := range s.vars {
			if v.Exported || variante == "declare" {
				nombres = append(nombres, k)
			}
		}
		sort.Strings(nombres)
		for _, k := range nombres {
			fmt.Fprintf(io3.out, "declare -x %s=%q\n", k, s.vars[k].Str)
		}
		return nil
	}
	for _, a := range x.Args {
		if a.Naked && a.Name == nil && a.Value != nil {
			// flags como -x, -r o nombres sin asignar
			lit, _ := expand.Literal(cfg, a.Value)
			if strings.HasPrefix(lit, "-") {
				continue
			}
			s.marcar(lit, variante)
			continue
		}
		if a.Name == nil {
			continue
		}
		nombre := a.Name.Value
		if a.Naked {
			s.marcar(nombre, variante)
			continue
		}
		val := ""
		if a.Value != nil {
			v, err := expand.AssignValue(cfg, a.Value)
			if err != nil {
				return s.fallo(io3, err)
			}
			val = v
		}
		if a.Append {
			val = s.vars[nombre].Str + val
		}
		if v := s.vars[nombre]; v.ReadOnly {
			fmt.Fprintf(io3.err, "bash: %s: readonly variable\n", nombre)
			s.ultimo = 1
			continue
		}
		s.setVar(nombre, val, variante == "export")
		s.marcar(nombre, variante)
	}
	return nil
}

func (s *Shell) marcar(nombre, variante string) {
	v := s.vars[nombre]
	switch variante {
	case "export":
		v.Exported = true
	case "readonly":
		v.ReadOnly = true
	case "local":
		v.Local = true
	}
	if !v.Set && variante != "local" {
		if variante == "export" {
			s.vars[nombre] = v
		}
		return
	}
	if variante == "local" && !v.Set {
		v.Set, v.Kind = true, expand.String
	}
	s.vars[nombre] = v
}

func (s *Shell) setVar(nombre, val string, exportar bool) {
	v := s.vars[nombre]
	v.Set, v.Kind, v.Str = true, expand.String, val
	if exportar {
		v.Exported = true
	}
	s.vars[nombre] = v
	if nombre == "PWD" {
		return
	}
}

// Var devuelve el valor de una variable.
func (s *Shell) Var(nombre string) string { return s.vars[nombre].Str }

// Entorno devuelve las variables exportadas ordenadas como "K=V".
func (s *Shell) Entorno() []string {
	var out []string
	for k, v := range s.vars {
		if v.Exported && v.Set {
			out = append(out, k+"="+v.Str)
		}
	}
	sort.Strings(out)
	return out
}

func (s *Shell) call(x *syntax.CallExpr, io3 stdio) error {
	s.pasos++
	if s.pasos > MaxPasos {
		return errPasos
	}
	cfg := s.cfg(io3)
	if len(x.Args) == 0 {
		for _, a := range x.Assigns {
			val := ""
			if a.Value != nil {
				v, err := expand.AssignValue(cfg, a.Value)
				if err != nil {
					return s.fallo(io3, err)
				}
				val = v
			}
			if a.Append {
				val = s.vars[a.Name.Value].Str + val
			}
			if s.vars[a.Name.Value].ReadOnly {
				fmt.Fprintf(io3.err, "bash: %s: readonly variable\n", a.Name.Value)
				s.ultimo = 1
				return s.errexit()
			}
			s.setVar(a.Name.Value, val, false)
		}
		s.ultimo = 0
		return nil
	}
	args, err := s.campos(io3, x.Args...)
	if err != nil {
		return s.fallo(io3, err)
	}
	if len(args) == 0 {
		s.ultimo = 0
		return nil
	}
	if s.optX {
		fmt.Fprintf(io3.err, "+ %s\n", strings.Join(args, " "))
	}
	// Asignaciones temporales: VAR=x orden.
	var restaurar []func()
	for _, a := range x.Assigns {
		val := ""
		if a.Value != nil {
			v, err := expand.AssignValue(cfg, a.Value)
			if err != nil {
				return s.fallo(io3, err)
			}
			val = v
		}
		nombre := a.Name.Value
		viejo, tenia := s.vars[nombre]
		restaurar = append(restaurar, func() {
			if tenia {
				s.vars[nombre] = viejo
			} else {
				delete(s.vars, nombre)
			}
		})
		s.setVar(nombre, val, true)
	}
	err = s.Ejecutar(args, io3, false)
	for i := len(restaurar) - 1; i >= 0; i-- {
		restaurar[i]()
	}
	if err != nil {
		return err
	}
	return s.errexit()
}

// Ejecutar busca y ejecuta una orden ya expandida.
func (s *Shell) Ejecutar(args []string, io3 stdio, bg bool) error {
	nombre := args[0]
	if body, ok := s.funcs[nombre]; ok {
		return s.funcion(body, args, io3)
	}
	if b, ok := builtins[nombre]; ok {
		return b(s, args, io3)
	}
	if strings.Contains(nombre, "/") {
		return s.ejecutarArchivo(vfs.Abs(s.Cwd, nombre), args, io3)
	}
	if fn, ok := s.Sis.Comandos[nombre]; ok && s.Sis.Disponible(nombre) {
		c := &Ctx{Sh: s, Args: args, In: io3.in, Out: io3.out, Err: io3.err, Bg: bg}
		if c.In == nil {
			c.In = strings.NewReader("")
		}
		s.ultimo = fn(c)
		return nil
	}
	// PATH en el sistema de archivos virtual (scripts del jugador).
	for _, dir := range strings.Split(s.Var("PATH"), ":") {
		if fn, ok := s.Sis.Comandos[nombre]; ok && s.Sis.Disponible(nombre) && (dir == "/usr/bin" || dir == "/bin") {
			_ = fn
			break
		}
		if dir == "" {
			continue
		}
		p := vfs.Abs(s.Cwd, dir+"/"+nombre)
		if i, err := s.FS.Stat(s.Cred, p); err == nil && !i.Dir {
			return s.ejecutarArchivo(p, args, io3)
		}
	}
	fmt.Fprintf(io3.err, "bash: %s: command not found\n", nombre)
	s.ultimo = 127
	return nil
}

func (s *Shell) funcion(body *syntax.Stmt, args []string, io3 stdio) error {
	s.prof++
	defer func() { s.prof-- }()
	if s.prof > MaxProfundidad {
		return errPasos
	}
	viejo := s.pos
	s.pos = args[1:]
	err := s.stmt(body, io3)
	s.pos = viejo
	var r returnErr
	if errors.As(err, &r) {
		s.ultimo = r.code
		return nil
	}
	return err
}

// ejecutarArchivo ejecuta un script del sistema de archivos virtual (exige permiso x).
func (s *Shell) ejecutarArchivo(p string, args []string, io3 stdio) error {
	i, err := s.FS.Stat(s.Cred, p)
	if err != nil {
		fmt.Fprintf(io3.err, "bash: %s: %v\n", args[0], err)
		s.ultimo = 127
		return nil
	}
	if i.Dir {
		fmt.Fprintf(io3.err, "bash: %s: Is a directory\n", args[0])
		s.ultimo = 126
		return nil
	}
	data, err := s.FS.Leer(s.Cred, p)
	if err != nil || !s.puedeEjecutar(i) {
		fmt.Fprintf(io3.err, "bash: %s: Permission denied\n", args[0])
		s.ultimo = 126
		return nil
	}
	return s.correrScript(string(data), args[0], args[1:], io3)
}

func (s *Shell) puedeEjecutar(i vfs.Info) bool {
	switch {
	case s.Cred.UID == 0:
		return i.Modo&0o111 != 0
	case s.Cred.UID == i.UID:
		return i.Modo&0o100 != 0
	}
	for _, g := range append([]int{s.Cred.GID}, s.Cred.Grupos...) {
		if g == i.GID {
			return i.Modo&0o010 != 0
		}
	}
	return i.Modo&0o001 != 0
}

// correrScript ejecuta un script en un subshell, con sus argumentos.
func (s *Shell) correrScript(src, nombre string, args []string, io3 stdio) error {
	if strings.HasPrefix(src, "#!") {
		linea, _, _ := strings.Cut(src, "\n")
		interp := strings.Fields(strings.TrimPrefix(linea, "#!"))
		if len(interp) > 0 {
			base := path.Base(interp[0])
			if base == "env" && len(interp) > 1 {
				base = interp[1]
			}
			if base != "bash" && base != "sh" && base != "dash" {
				fmt.Fprintf(io3.err, "bash: %s: [emulador] solo se ejecutan scripts de shell (#!/bin/bash)\n", nombre)
				s.ultimo = 126
				return nil
			}
		}
	}
	return s.subshell(func() error {
		s.funcs = map[string]*syntax.Stmt{}
		s.optE, s.optU, s.optPipe, s.optX = false, false, false, false
		for k, v := range s.vars {
			if !v.Exported {
				delete(s.vars, k)
			}
		}
		s.EjecutarScript(src, nombre, args, io3.out, io3.err, io3.in)
		return nil
	})
}

// --- Expansión ---

type entorno struct{ s *Shell }

func (e entorno) Get(name string) expand.Variable {
	s := e.s
	str := func(v string) expand.Variable { return expand.Variable{Set: true, Kind: expand.String, Str: v} }
	switch name {
	case "?":
		return str(strconv.Itoa(s.ultimo))
	case "#":
		return str(strconv.Itoa(len(s.pos)))
	case "@", "*":
		return expand.Variable{Set: true, Kind: expand.Indexed, List: s.pos}
	case "0":
		return str(s.nombre)
	case "$":
		return str("1")
	case "RANDOM":
		return str(strconv.Itoa(int(s.Sis.Ahora().Unix() % 32768)))
	case "UID", "EUID":
		return str(strconv.Itoa(s.Cred.UID))
	}
	if len(name) == 1 && name[0] >= '1' && name[0] <= '9' {
		i := int(name[0] - '1')
		if i < len(s.pos) {
			return str(s.pos[i])
		}
		return expand.Variable{}
	}
	if u, ok := strings.CutPrefix(name, "HOME "); ok {
		if us, ok := s.Sis.Usuario(u); ok {
			return str(us.Home)
		}
		return expand.Variable{}
	}
	return s.vars[name]
}

func (e entorno) Each(fn func(string, expand.Variable) bool) {
	for k, v := range e.s.vars {
		if !fn(k, v) {
			return
		}
	}
}

func (e entorno) Set(name string, vr expand.Variable) error {
	if e.s.vars[name].ReadOnly {
		return fmt.Errorf("%s: readonly variable", name)
	}
	if !vr.IsSet() {
		delete(e.s.vars, name)
		return nil
	}
	if vr.Kind == expand.KeepValue {
		old := e.s.vars[name]
		old.Exported, old.ReadOnly = vr.Exported, vr.ReadOnly
		e.s.vars[name] = old
		return nil
	}
	e.s.vars[name] = vr
	return nil
}

func (s *Shell) cfg(io3 stdio) *expand.Config {
	return &expand.Config{
		Env:     entorno{s},
		NoUnset: s.optU,
		CmdSubst: func(w io.Writer, cs *syntax.CmdSubst) error {
			return s.subshell(func() error {
				err := s.stmts(cs.Stmts, stdio{in: io3.in, out: &acotado{w: w, max: MaxPipe}, err: io3.err})
				var ex exitErr
				if errors.As(err, &ex) {
					s.ultimo = ex.code
					return nil
				}
				return err
			})
		},
		ReadDir2: s.leerDir,
	}
}

func (s *Shell) campos(io3 stdio, words ...*syntax.Word) ([]string, error) {
	return expand.Fields(s.cfg(io3), words...)
}

// --- Redirecciones ---

type salidaArchivo struct {
	s      *Shell
	ruta   string
	buf    bytes.Buffer
	anexar bool
}

func (f *salidaArchivo) Write(p []byte) (int, error) {
	if f.buf.Len()+len(p) > limits.MaxArchivoVirtual {
		return 0, vfs.ErrDemasiado
	}
	return f.buf.Write(p)
}

func (s *Shell) redirigir(rs []*syntax.Redirect, io3 stdio) (stdio, func() error, error) {
	if len(rs) == 0 {
		return io3, func() error { return nil }, nil
	}
	cfg := s.cfg(io3)
	var archivos []*salidaArchivo
	for _, r := range rs {
		fd := "1"
		if r.N != nil {
			fd = r.N.Value
		}
		switch r.Op {
		case syntax.Hdoc, syntax.DashHdoc:
			doc, err := expand.Document(cfg, r.Hdoc)
			if err != nil {
				return io3, nil, err
			}
			if r.Op == syntax.DashHdoc {
				lines := strings.Split(doc, "\n")
				for i := range lines {
					lines[i] = strings.TrimLeft(lines[i], "\t")
				}
				doc = strings.Join(lines, "\n")
			}
			io3.in = strings.NewReader(doc)
			continue
		case syntax.WordHdoc:
			w, err := expand.Literal(cfg, r.Word)
			if err != nil {
				return io3, nil, err
			}
			io3.in = strings.NewReader(w + "\n")
			continue
		}
		destino, err := expand.Literal(cfg, r.Word)
		if err != nil {
			return io3, nil, err
		}
		switch r.Op {
		case syntax.RdrIn, syntax.RdrInOut:
			if destino == "/dev/null" {
				io3.in = strings.NewReader("")
				continue
			}
			data, err := s.FS.Leer(s.Cred, vfs.Abs(s.Cwd, destino))
			if err != nil {
				return io3, nil, fmt.Errorf("%s: %v", destino, err)
			}
			io3.in = bytes.NewReader(data)
		case syntax.DplOut, syntax.DplIn:
			switch {
			case destino == "1" && fd == "2":
				io3.err = io3.out
			case destino == "2" && fd == "1":
				io3.out = io3.err
			case destino == "-":
				if fd == "2" {
					io3.err = io.Discard
				} else {
					io3.out = io.Discard
				}
			case fd == "0" || r.Op == syntax.DplIn:
			default:
				return io3, nil, fmt.Errorf("[emulador] redirección %s>&%s no soportada", fd, destino)
			}
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.RdrAll, syntax.AppAll:
			var w io.Writer
			switch destino {
			case "/dev/null":
				w = io.Discard
			case "/dev/stdout":
				w = io3.out
			case "/dev/stderr":
				w = io3.err
			default:
				abs := vfs.Abs(s.Cwd, destino)
				anexar := r.Op == syntax.AppOut || r.Op == syntax.AppAll
				// Se abre (y se trunca) antes de ejecutar la orden, como hace el shell.
				if err := s.FS.Escribir(s.Cred, abs, nil, anexar); err != nil {
					return io3, nil, fmt.Errorf("%s: %v", destino, err)
				}
				fa := &salidaArchivo{s: s, ruta: abs, anexar: true}
				archivos = append(archivos, fa)
				w = fa
			}
			if r.Op == syntax.RdrAll || r.Op == syntax.AppAll {
				io3.out, io3.err = w, w
			} else if fd == "2" {
				io3.err = w
			} else {
				io3.out = w
			}
		default:
			return io3, nil, fmt.Errorf("[emulador] redirección no soportada")
		}
	}
	fin := func() error {
		for _, f := range archivos {
			if f.buf.Len() == 0 {
				continue
			}
			if err := s.FS.Escribir(s.Cred, f.ruta, f.buf.Bytes(), true); err != nil {
				return fmt.Errorf("%s: %v", f.ruta, err)
			}
		}
		return nil
	}
	return io3, fin, nil
}

// --- Procesos en segundo plano ---

func (s *Shell) fondo(st *syntax.Stmt, io3 stdio) error {
	call, ok := st.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 {
		fmt.Fprintln(io3.err, "bash: [emulador] en segundo plano (&) solo se admite una orden simple")
		s.ultimo = 2
		return nil
	}
	args, err := s.campos(io3, call.Args...)
	if err != nil || len(args) == 0 {
		return s.fallo(io3, fmt.Errorf("expansión inválida"))
	}
	io2, fin, err := s.redirigir(st.Redirs, io3)
	if err != nil {
		return s.fallo(io3, err)
	}
	p := s.Sis.Lanzar(s, args, io2)
	_ = fin()
	if p != nil {
		fmt.Fprintf(io3.err, "[%d] %d\n", p.Job, p.PID)
	}
	s.ultimo = 0
	return nil
}

// acotado limita lo que se escribe en w.
type acotado struct {
	w   io.Writer
	max int
	n   int
}

func (a *acotado) Write(p []byte) (int, error) {
	if a.n >= a.max {
		return len(p), nil
	}
	if a.n+len(p) > a.max {
		q := p[:a.max-a.n]
		a.n = a.max
		_, err := a.w.Write(q)
		return len(p), err
	}
	a.n += len(p)
	_, err := a.w.Write(p)
	return len(p), err
}

// Duracion convierte "5", "2m", "1.5s" en una duración (sleep de GNU coreutils).
func Duracion(s string) (time.Duration, error) {
	mult := time.Second
	switch {
	case strings.HasSuffix(s, "s"):
		s = strings.TrimSuffix(s, "s")
	case strings.HasSuffix(s, "m"):
		s, mult = strings.TrimSuffix(s, "m"), time.Minute
	case strings.HasSuffix(s, "h"):
		s, mult = strings.TrimSuffix(s, "h"), time.Hour
	case strings.HasSuffix(s, "d"):
		s, mult = strings.TrimSuffix(s, "d"), 24*time.Hour
	}
	if s == "infinity" {
		return 1 << 62, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("invalid time interval '%s'", s)
	}
	return time.Duration(f * float64(mult)), nil
}

// EjecutarArgv ejecuta una orden ya separada en argumentos, sin pasar por el analizador (como
// docker exec). Lo usan las sondas: los parámetros nunca se interpretan como código de shell.
func (s *Shell) EjecutarArgv(argv []string, out, errw io.Writer) int {
	if len(argv) == 0 {
		return 0
	}
	s.pasos = 0
	err := s.Ejecutar(argv, stdio{in: strings.NewReader(""), out: &acotado{w: out, max: limits.MaxSalidaSonda}, err: errw}, false)
	var ex exitErr
	if errors.As(err, &ex) {
		return ex.code
	}
	return s.ultimo
}

// Exportar define una variable de entorno (como docker exec -e).
func (s *Shell) Exportar(k, v string) { s.setVar(k, v, true) }
