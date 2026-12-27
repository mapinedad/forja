package shell

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Subconjunto de GNU sed: -n, -i, -e, -E; direcciones N, $, /re/ y rangos; órdenes s, d, p, q.
type sedDir struct {
	linea int // 0 = no numérica
	ult   bool
	re    *regexp.Regexp
}

type sedCmd struct {
	d1, d2  *sedDir
	op      byte
	re      *regexp.Regexp
	rep     string
	global  bool
	imprime bool
	enRango bool
}

func (d *sedDir) coincide(n int, ultima bool, l string) bool {
	switch {
	case d.ult:
		return ultima
	case d.re != nil:
		return d.re.MatchString(l)
	}
	return n == d.linea
}

func sedRegex(p string, ere bool) (*regexp.Regexp, error) {
	if !ere {
		p = breAERE(p)
	}
	return regexp.Compile(p)
}

// sedReemplazo traduce & y \1..\9 a la sintaxis de Go.
func sedReemplazo(r string) string {
	var b strings.Builder
	for i := 0; i < len(r); i++ {
		switch {
		case r[i] == '\\' && i+1 < len(r):
			n := r[i+1]
			switch {
			case n >= '0' && n <= '9':
				b.WriteString("${" + string(n) + "}")
			case n == 'n':
				b.WriteByte('\n')
			case n == 't':
				b.WriteByte('\t')
			case n == '$':
				b.WriteString("$$")
			default:
				b.WriteByte(n)
			}
			i++
		case r[i] == '&':
			b.WriteString("${0}")
		case r[i] == '$':
			b.WriteString("$$")
		default:
			b.WriteByte(r[i])
		}
	}
	return b.String()
}

func parsearSed(script string, ere bool) ([]*sedCmd, error) {
	var cmds []*sedCmd
	s := script
	i := 0
	saltar := func() {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == ';') {
			i++
		}
	}
	dir := func() (*sedDir, error) {
		switch {
		case i < len(s) && s[i] == '$':
			i++
			return &sedDir{ult: true}, nil
		case i < len(s) && s[i] >= '0' && s[i] <= '9':
			j := i
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			n, _ := strconv.Atoi(s[i:j])
			i = j
			return &sedDir{linea: n}, nil
		case i < len(s) && s[i] == '/':
			j := i + 1
			for j < len(s) && s[j] != '/' {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(s) {
				return nil, fmt.Errorf("unterminated address regex")
			}
			re, err := sedRegex(s[i+1:j], ere)
			if err != nil {
				return nil, err
			}
			i = j + 1
			return &sedDir{re: re}, nil
		}
		return nil, nil
	}
	for {
		saltar()
		if i >= len(s) {
			break
		}
		c := &sedCmd{}
		var err error
		if c.d1, err = dir(); err != nil {
			return nil, err
		}
		if c.d1 != nil && i < len(s) && s[i] == ',' {
			i++
			if c.d2, err = dir(); err != nil || c.d2 == nil {
				return nil, fmt.Errorf("unexpected `,'")
			}
		}
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) {
			return nil, fmt.Errorf("missing command")
		}
		c.op = s[i]
		i++
		switch c.op {
		case 'd', 'p', 'q':
		case 's':
			if i >= len(s) {
				return nil, fmt.Errorf("unterminated `s' command")
			}
			sep := s[i]
			partes := []string{}
			j := i + 1
			var cur strings.Builder
			for j < len(s) && len(partes) < 2 {
				if s[j] == '\\' && j+1 < len(s) && s[j+1] == sep {
					cur.WriteByte(sep)
					j += 2
					continue
				}
				if s[j] == '\\' && j+1 < len(s) {
					cur.WriteByte(s[j])
					cur.WriteByte(s[j+1])
					j += 2
					continue
				}
				if s[j] == sep {
					partes = append(partes, cur.String())
					cur.Reset()
					j++
					continue
				}
				cur.WriteByte(s[j])
				j++
			}
			if len(partes) < 2 {
				return nil, fmt.Errorf("unterminated `s' command")
			}
			i = j
			for i < len(s) && strings.IndexByte("gpI", s[i]) >= 0 {
				switch s[i] {
				case 'g':
					c.global = true
				case 'p':
					c.imprime = true
				case 'I':
					partes[0] = "(?i)" + partes[0]
				}
				i++
			}
			if c.re, err = sedRegex(partes[0], ere); err != nil {
				return nil, err
			}
			c.rep = sedReemplazo(partes[1])
		default:
			return nil, fmt.Errorf("[emulador] orden de sed no soportada: `%c' (se emulan s, d, p y q)", c.op)
		}
		cmds = append(cmds, c)
	}
	return cmds, nil
}

func ejecutarSed(cmds []*sedCmd, texto string, silencio bool) string {
	ls := lineas(texto)
	var out strings.Builder
	for n, l := range ls {
		ultima := n == len(ls)-1
		borrar, salir := false, false
		for _, c := range cmds {
			aplica := true
			if c.d1 != nil {
				switch {
				case c.d2 == nil:
					aplica = c.d1.coincide(n+1, ultima, l)
				case c.enRango:
					aplica = true
					if c.d2.coincide(n+1, ultima, l) || (c.d2.linea > 0 && n+1 >= c.d2.linea) {
						c.enRango = false
					}
				case c.d1.coincide(n+1, ultima, l):
					aplica = true
					c.enRango = !(c.d2.linea > 0 && n+1 >= c.d2.linea)
				default:
					aplica = false
				}
			}
			if !aplica {
				continue
			}
			switch c.op {
			case 'd':
				borrar = true
			case 'p':
				out.WriteString(l + "\n")
			case 'q':
				salir = true
			case 's':
				nuevo := l
				if c.global {
					nuevo = c.re.ReplaceAllString(l, c.rep)
				} else if loc := c.re.FindStringSubmatchIndex(l); loc != nil {
					var dst []byte
					dst = c.re.ExpandString(dst, c.rep, l, loc)
					nuevo = l[:loc[0]] + string(dst) + l[loc[1]:]
				}
				if nuevo != l && c.imprime {
					out.WriteString(nuevo + "\n")
				}
				l = nuevo
			}
			if borrar {
				break
			}
		}
		if !borrar && !silencio {
			out.WriteString(l + "\n")
		}
		if salir {
			break
		}
	}
	return out.String()
}

func cSed(c *Ctx) int {
	o, ok := conOpciones(c, "e", map[string]rune{"quiet": 'n', "silent": 'n', "in-place": 'i', "regexp-extended": 'E', "expression=": 'e'}, "niEr")
	if !ok {
		return 1
	}
	scripts := o.cortas['e']
	files := o.pos
	if len(scripts) == 0 {
		if len(files) == 0 {
			fmt.Fprintln(c.Err, "Usage: sed [OPTION]... {script-only-if-no-other-script} [input-file]...")
			return 1
		}
		scripts, files = files[:1], files[1:]
	}
	cmds, err := parsearSed(strings.Join(scripts, "\n"), o.tiene('E') || o.tiene('r'))
	if err != nil {
		c.Errf("-e expression #1, char 0: %v", err)
		return 1
	}
	if o.tiene('i') {
		if len(files) == 0 {
			c.Errf("no input files")
			return 1
		}
		code := 0
		for _, f := range files {
			data, err := c.Sh.FS.Leer(c.Sh.Cred, c.Abs(f))
			if err != nil {
				c.Errf("can't read %s: %s", f, errArchivo(err))
				code = 2
				continue
			}
			for _, cmd := range cmds {
				cmd.enRango = false
			}
			if err := c.Sh.FS.Escribir(c.Sh.Cred, c.Abs(f), []byte(ejecutarSed(cmds, string(data), o.tiene('n'))), false); err != nil {
				c.Errf("couldn't edit %s: %s", f, errArchivo(err))
				code = 4
			}
		}
		return code
	}
	ins, code := c.entradas(files)
	var todo strings.Builder
	for _, in := range ins {
		todo.WriteString(in[1])
		if in[1] != "" && !strings.HasSuffix(in[1], "\n") {
			todo.WriteByte('\n')
		}
	}
	fmt.Fprint(c.Out, ejecutarSed(cmds, todo.String(), o.tiene('n')))
	if code != 0 {
		return 2
	}
	return 0
}
