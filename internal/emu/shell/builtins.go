package shell

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

type builtin func(s *Shell, args []string, io3 stdio) error

var builtins map[string]builtin

func init() {
	builtins = map[string]builtin{
		"cd": bCd, "pwd": bPwd, "echo": bEcho, "printf": bPrintf, "true": bTrue, ":": bTrue,
		"false": bFalse, "exit": bExit, "return": bReturn, "break": bBreak, "continue": bContinue,
		"test": bTest, "[": bTest, "source": bSource, ".": bSource, "type": bType, "command": bCommand,
		"set": bSet, "shift": bShift, "read": bRead, "unset": bUnset, "history": bHistory,
		"clear": bClear, "umask": bUmask, "eval": bEval, "help": bHelp, "ayuda": bHelp,
		"jobs": bJobs, "wait": bTrue, "hash": bTrue, "alias": bAlias, "unalias": bTrue,
	}
}

func ret(s *Shell, code int) error {
	s.ultimo = code
	return nil
}

func bTrue(s *Shell, _ []string, _ stdio) error  { return ret(s, 0) }
func bFalse(s *Shell, _ []string, _ stdio) error { return ret(s, 1) }

func bCd(s *Shell, args []string, io3 stdio) error {
	dest := s.Var("HOME")
	if len(args) > 1 {
		dest = args[1]
	}
	if dest == "-" {
		dest = s.Var("OLDPWD")
		if dest == "" {
			fmt.Fprintln(io3.err, "bash: cd: OLDPWD not set")
			return ret(s, 1)
		}
		fmt.Fprintln(io3.out, dest)
	}
	if len(args) > 2 {
		fmt.Fprintln(io3.err, "bash: cd: too many arguments")
		return ret(s, 1)
	}
	abs := vfs.Abs(s.Cwd, dest)
	i, err := s.FS.Stat(s.Cred, abs)
	if err == nil && !i.Dir {
		err = vfs.ErrNoEsDir
	}
	if err == nil && !s.puedeEntrar(i) {
		err = vfs.ErrPermiso
	}
	if err != nil {
		fmt.Fprintf(io3.err, "bash: cd: %s: %v\n", dest, err)
		return ret(s, 1)
	}
	s.setVar("OLDPWD", s.Cwd, true)
	s.Cwd = abs
	s.setVar("PWD", abs, true)
	return ret(s, 0)
}

func (s *Shell) puedeEntrar(i vfs.Info) bool {
	if s.Cred.UID == 0 {
		return true
	}
	if s.Cred.UID == i.UID {
		return i.Modo&0o100 != 0
	}
	for _, g := range append([]int{s.Cred.GID}, s.Cred.Grupos...) {
		if g == i.GID {
			return i.Modo&0o010 != 0
		}
	}
	return i.Modo&0o001 != 0
}

func bPwd(s *Shell, _ []string, io3 stdio) error {
	fmt.Fprintln(io3.out, s.Cwd)
	return ret(s, 0)
}

func bEcho(s *Shell, args []string, io3 stdio) error {
	args = args[1:]
	nl, esc := true, false
	for len(args) > 0 {
		a := args[0]
		if len(a) < 2 || a[0] != '-' || strings.Trim(a[1:], "neE") != "" {
			break
		}
		for _, r := range a[1:] {
			switch r {
			case 'n':
				nl = false
			case 'e':
				esc = true
			case 'E':
				esc = false
			}
		}
		args = args[1:]
	}
	out := strings.Join(args, " ")
	if esc {
		out = escapes(out)
	}
	if nl {
		out += "\n"
	}
	io.WriteString(io3.out, out)
	return ret(s, 0)
}

func escapes(s string) string {
	r := strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\\`, `\`, `\a`, "\a", `\r`, "\r", `\e`, "\x1b", `\033`, "\x1b")
	return r.Replace(s)
}

func bPrintf(s *Shell, args []string, io3 stdio) error {
	if len(args) < 2 {
		fmt.Fprintln(io3.err, "printf: usage: printf format [arguments]")
		return ret(s, 2)
	}
	out, _, err := expand.Format(s.cfg(io3), args[1], args[2:])
	if err != nil {
		fmt.Fprintf(io3.err, "bash: printf: %v\n", err)
		return ret(s, 1)
	}
	// printf reutiliza el formato mientras queden argumentos.
	io.WriteString(io3.out, out)
	return ret(s, 0)
}

func numArg(args []string, def int) (int, bool) {
	if len(args) < 2 {
		return def, true
	}
	n, err := strconv.Atoi(args[1])
	return n, err == nil
}

func bExit(s *Shell, args []string, io3 stdio) error {
	n, ok := numArg(args, s.ultimo)
	if !ok {
		fmt.Fprintf(io3.err, "bash: exit: %s: numeric argument required\n", args[1])
		n = 2
	}
	return exitErr{n & 0xff}
}

func bReturn(s *Shell, args []string, _ stdio) error {
	n, _ := numArg(args, s.ultimo)
	return returnErr{n & 0xff}
}

func bBreak(_ *Shell, args []string, _ stdio) error {
	n, _ := numArg(args, 1)
	return breakErr{max(n, 1)}
}

func bContinue(_ *Shell, args []string, _ stdio) error {
	n, _ := numArg(args, 1)
	return contErr{max(n, 1)}
}

func bSource(s *Shell, args []string, io3 stdio) error {
	if len(args) < 2 {
		fmt.Fprintf(io3.err, "bash: %s: filename argument required\n", args[0])
		return ret(s, 2)
	}
	data, err := s.FS.Leer(s.Cred, vfs.Abs(s.Cwd, args[1]))
	if err != nil {
		fmt.Fprintf(io3.err, "bash: %s: %v\n", args[1], err)
		return ret(s, 1)
	}
	var pos []string
	if len(args) > 2 {
		pos = args[2:]
	}
	s.prof++
	defer func() { s.prof-- }()
	if s.prof > MaxProfundidad {
		return errPasos
	}
	code := s.EjecutarScript(string(data), args[1], pos, io3.out, io3.err, io3.in)
	return ret(s, code)
}

func bEval(s *Shell, args []string, io3 stdio) error {
	code := s.EjecutarScript(strings.Join(args[1:], " "), "eval", nil, io3.out, io3.err, io3.in)
	return ret(s, code)
}

func (s *Shell) tipo(nombre string) (string, bool) {
	switch {
	case s.funcs[nombre] != nil:
		return nombre + " is a function", true
	case builtins[nombre] != nil || nombre == "export" || nombre == "local" || nombre == "declare" || nombre == "readonly":
		return nombre + " is a shell builtin", true
	case s.Sis.Comandos[nombre] != nil && s.Sis.Disponible(nombre):
		return nombre + " is /usr/bin/" + nombre, true
	}
	for _, dir := range strings.Split(s.Var("PATH"), ":") {
		p := vfs.Abs(s.Cwd, dir+"/"+nombre)
		if i, err := s.FS.Stat(s.Cred, p); err == nil && !i.Dir {
			return nombre + " is " + p, true
		}
	}
	return "", false
}

func bType(s *Shell, args []string, io3 stdio) error {
	code := 0
	for _, a := range args[1:] {
		if t, ok := s.tipo(a); ok {
			fmt.Fprintln(io3.out, t)
		} else {
			fmt.Fprintf(io3.err, "bash: type: %s: not found\n", a)
			code = 1
		}
	}
	return ret(s, code)
}

func bCommand(s *Shell, args []string, io3 stdio) error {
	if len(args) >= 3 && (args[1] == "-v" || args[1] == "-V") {
		code := 0
		for _, a := range args[2:] {
			t, ok := s.tipo(a)
			if !ok {
				code = 1
				continue
			}
			if args[1] == "-V" {
				fmt.Fprintln(io3.out, t)
			} else if i := strings.LastIndex(t, " is "); i >= 0 && strings.HasPrefix(t[i+4:], "/") {
				fmt.Fprintln(io3.out, t[i+4:])
			} else {
				fmt.Fprintln(io3.out, a)
			}
		}
		return ret(s, code)
	}
	if len(args) < 2 {
		return ret(s, 0)
	}
	return s.Ejecutar(args[1:], io3, false)
}

func bSet(s *Shell, args []string, io3 stdio) error {
	if len(args) == 1 {
		nombres := make([]string, 0, len(s.vars))
		for k := range s.vars {
			nombres = append(nombres, k)
		}
		sort.Strings(nombres)
		for _, k := range nombres {
			fmt.Fprintf(io3.out, "%s=%s\n", k, s.vars[k].Str)
		}
		return ret(s, 0)
	}
	for i := 1; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			s.pos = append([]string(nil), args[i+1:]...)
			break
		}
		if len(a) < 2 || (a[0] != '-' && a[0] != '+') {
			s.pos = append([]string(nil), args[i:]...)
			break
		}
		on := a[0] == '-'
		if a[1:] == "o" {
			if i+1 >= len(args) {
				break
			}
			i++
			switch args[i] {
			case "pipefail":
				s.optPipe = on
			case "errexit":
				s.optE = on
			case "nounset":
				s.optU = on
			case "xtrace":
				s.optX = on
			default:
				fmt.Fprintf(io3.err, "bash: set: %s: [emulador] opción no soportada\n", args[i])
			}
			continue
		}
		for _, r := range a[1:] {
			switch r {
			case 'e':
				s.optE = on
			case 'u':
				s.optU = on
			case 'x':
				s.optX = on
			}
		}
	}
	return ret(s, 0)
}

func bShift(s *Shell, args []string, io3 stdio) error {
	n, ok := numArg(args, 1)
	if !ok || n < 0 || n > len(s.pos) {
		return ret(s, 1)
	}
	s.pos = s.pos[n:]
	return ret(s, 0)
}

func bRead(s *Shell, args []string, io3 stdio) error {
	nombres := []string{}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-r":
		case "-p":
			if i+1 < len(args) {
				io.WriteString(io3.err, args[i+1])
				i++
			}
		default:
			nombres = append(nombres, args[i])
		}
	}
	if len(nombres) == 0 {
		nombres = []string{"REPLY"}
	}
	if io3.in == nil {
		return ret(s, 1)
	}
	br, ok := io3.in.(*bufio.Reader)
	if !ok {
		br = bufio.NewReader(io3.in)
	}
	linea, err := br.ReadString('\n')
	if err != nil && linea == "" {
		return ret(s, 1)
	}
	linea = strings.TrimRight(linea, "\n")
	campos := strings.Fields(linea)
	for i, n := range nombres {
		v := ""
		if i == len(nombres)-1 && i < len(campos) {
			v = strings.Join(campos[i:], " ")
		} else if i < len(campos) {
			v = campos[i]
		}
		s.setVar(n, v, false)
	}
	return ret(s, 0)
}

func bUnset(s *Shell, args []string, io3 stdio) error {
	for _, a := range args[1:] {
		if a == "-v" || a == "-f" {
			continue
		}
		if s.vars[a].ReadOnly {
			fmt.Fprintf(io3.err, "bash: unset: %s: cannot unset: readonly variable\n", a)
			return ret(s, 1)
		}
		delete(s.vars, a)
		delete(s.funcs, a)
	}
	return ret(s, 0)
}

func bHistory(s *Shell, _ []string, io3 stdio) error {
	for i, h := range s.Hist {
		fmt.Fprintf(io3.out, "%5d  %s\n", i+1, h)
	}
	return ret(s, 0)
}

func bClear(s *Shell, _ []string, _ stdio) error {
	s.Limpiar = true
	return ret(s, 0)
}

func bUmask(s *Shell, args []string, io3 stdio) error {
	if len(args) == 1 {
		fmt.Fprintf(io3.out, "%04o\n", s.FS.Umask)
		return ret(s, 0)
	}
	n, err := strconv.ParseUint(args[1], 8, 32)
	if err != nil || n > 0o777 {
		fmt.Fprintf(io3.err, "bash: umask: %s: octal number out of range\n", args[1])
		return ret(s, 1)
	}
	s.FS.Umask = uint32(n)
	return ret(s, 0)
}

func bJobs(s *Shell, _ []string, io3 stdio) error {
	for _, p := range s.Sis.Procesos() {
		if p.Job > 0 && p.Usuario == s.Usuario {
			fmt.Fprintf(io3.out, "[%d]  Running                 %s &\n", p.Job, p.Comando)
		}
	}
	return ret(s, 0)
}

func bAlias(s *Shell, _ []string, io3 stdio) error {
	fmt.Fprintln(io3.err, "bash: alias: [emulador] los alias no se emulan; usa una función")
	return ret(s, 1)
}

const textoAyuda = `Terminal emulada de Forja. Nada de lo que escribas se ejecuta de verdad:
es un intérprete de bash acotado sobre un sistema de archivos virtual.

  Shell        tuberías (|), redirecciones (> >> < 2>&1), variables, $(...), if, for, while, case
  Archivos     ls cd pwd mkdir touch cp mv rm rmdir cat head tail wc less nano find stat tree
  Texto        echo printf grep sort uniq cut tr tee diff
  Sistema      whoami id groups sudo useradd usermod groupadd chmod chown ps kill sleep env
  Juego        forja list | show | start ID | check | hint | reset | progreso
  Herramientas docker, kubectl (según la misión)

Lo que no se emula está en docs/EMULADOR.md.
`

func bHelp(s *Shell, _ []string, io3 stdio) error {
	io.WriteString(io3.out, textoAyuda)
	return ret(s, 0)
}
