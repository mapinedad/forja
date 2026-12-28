package shell

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Texto registra las órdenes de texto.
func Texto(m map[string]Comando) {
	for k, v := range map[string]Comando{
		"head": cHead, "tail": cTail, "wc": cWc, "grep": cGrep, "egrep": cGrep, "sort": cSort,
		"uniq": cUniq, "cut": cCut, "tr": cTr, "seq": cSeq, "diff": cDiff, "xargs": cXargs, "rev": cRev, "sed": cSed,
	} {
		m[k] = v
	}
}

// entradas devuelve (nombre, contenido) de los archivos o de la entrada estándar.
func (c *Ctx) entradas(files []string) ([][2]string, int) {
	if len(files) == 0 {
		return [][2]string{{"-", string(c.Leer())}}, 0
	}
	code := 0
	var out [][2]string
	for _, f := range files {
		if f == "-" {
			out = append(out, [2]string{"-", string(c.Leer())})
			continue
		}
		data, err := c.Sh.FS.Leer(c.Sh.Cred, c.Abs(f))
		if err != nil {
			c.Errf("%s: %s", f, errArchivo(err))
			code = 1
			continue
		}
		out = append(out, [2]string{f, string(data)})
	}
	return out, code
}

func numLineas(o *opciones, def int) (int, bool, error) {
	v := o.valor('n', "")
	if v == "" {
		v = o.valor('#', "")
	}
	if v == "" {
		return def, false, nil
	}
	desde := strings.HasPrefix(v, "+")
	n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimPrefix(v, "+"), "-"))
	if err != nil {
		return 0, false, fmt.Errorf("invalid number of lines: '%s'", v)
	}
	return n, desde, nil
}

func cHead(c *Ctx) int { return headTail(c, true) }
func cTail(c *Ctx) int { return headTail(c, false) }
func headTail(c *Ctx, cabeza bool) int {
	o, ok := conOpciones(c, "nc#", map[string]rune{"lines=": 'n', "quiet": 'q'}, "qvf")
	if !ok {
		return 1
	}
	n, desde, err := numLineas(o, 10)
	if err != nil {
		c.Errf("%v", err)
		return 1
	}
	ins, code := c.entradas(o.pos)
	if cabeza && o.tiene('c') {
		nb, err := strconv.Atoi(o.valor('c', ""))
		if err != nil || nb < 0 {
			c.Errf("invalid number of bytes: '%s'", o.valor('c', ""))
			return 1
		}
		for _, in := range ins {
			b := in[1]
			if len(b) > nb {
				b = b[:nb]
			}
			fmt.Fprint(c.Out, b)
		}
		return code
	}
	for i, in := range ins {
		if len(ins) > 1 {
			if i > 0 {
				fmt.Fprintln(c.Out)
			}
			fmt.Fprintf(c.Out, "==> %s <==\n", in[0])
		}
		ls := lineas(in[1])
		switch {
		case cabeza && n < len(ls):
			ls = ls[:n]
		case !cabeza && desde:
			if n > 0 {
				n--
			}
			if n < len(ls) {
				ls = ls[n:]
			} else {
				ls = nil
			}
		case !cabeza && n < len(ls):
			ls = ls[len(ls)-n:]
		}
		for _, l := range ls {
			fmt.Fprintln(c.Out, l)
		}
	}
	return code
}

func cWc(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"lines": 'l', "words": 'w', "bytes": 'c', "chars": 'm'}, "lwcm")
	if !ok {
		return 1
	}
	todos := !o.tiene('l') && !o.tiene('w') && !o.tiene('c') && !o.tiene('m')
	ins, code := c.entradas(o.pos)
	type fila struct {
		n    []int
		name string
	}
	var filas []fila
	tot := make([]int, 4)
	for _, in := range ins {
		v := []int{strings.Count(in[1], "\n"), len(strings.Fields(in[1])), len([]rune(in[1])), len(in[1])}
		var sel []int
		for i, letra := range []rune{'l', 'w', 'm', 'c'} {
			if (todos && letra != 'm') || o.tiene(letra) {
				sel = append(sel, v[i])
			}
			tot[i] += v[i]
		}
		name := in[0]
		if name == "-" && len(o.pos) == 0 {
			name = ""
		}
		filas = append(filas, fila{sel, name})
	}
	if len(ins) > 1 {
		var sel []int
		for i, letra := range []rune{'l', 'w', 'm', 'c'} {
			if (todos && letra != 'm') || o.tiene(letra) {
				sel = append(sel, tot[i])
			}
		}
		filas = append(filas, fila{sel, "total"})
	}
	ancho := 1
	for _, f := range filas {
		for _, x := range f.n {
			ancho = max(ancho, len(strconv.Itoa(x)))
		}
	}
	if len(o.pos) == 0 && len(filas) > 0 && len(filas[0].n) > 1 {
		ancho = 7
	}
	if len(filas) == 1 && len(filas[0].n) == 1 {
		ancho = 1
	}
	for _, f := range filas {
		parts := make([]string, len(f.n))
		for i, x := range f.n {
			parts[i] = fmt.Sprintf("%*d", ancho, x)
		}
		s := strings.Join(parts, " ")
		if f.name != "" {
			s += " " + f.name
		}
		fmt.Fprintln(c.Out, s)
	}
	return code
}

// breAERE traduce una expresión regular básica de POSIX (grep sin -E) a la sintaxis de Go.
func breAERE(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		ch := p[i]
		if ch == '\\' && i+1 < len(p) {
			n := p[i+1]
			if strings.IndexByte("(){}|+?", n) >= 0 {
				b.WriteByte(n)
			} else {
				b.WriteByte('\\')
				b.WriteByte(n)
			}
			i++
			continue
		}
		if strings.IndexByte("(){}|+?", ch) >= 0 {
			b.WriteByte('\\')
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func cGrep(c *Ctx) int {
	o, ok := conOpciones(c, "efmABC", map[string]rune{"ignore-case": 'i', "invert-match": 'v', "line-number": 'n', "count": 'c',
		"recursive": 'r', "files-with-matches": 'l', "extended-regexp": 'E', "fixed-strings": 'F', "word-regexp": 'w',
		"only-matching": 'o', "quiet": 'q', "silent": 'q', "no-filename": 'h', "with-filename": 'H', "color=": 0, "colour=": 0}, "ivncrRlEFwoqhHsx")
	if !ok {
		return 2
	}
	pats := o.cortas['e']
	files := o.pos
	if len(pats) == 0 {
		if len(files) == 0 {
			fmt.Fprintln(c.Err, "Usage: grep [OPTION]... PATTERNS [FILE]...")
			return 2
		}
		pats, files = strings.Split(files[0], "\n"), files[1:]
	}
	var exprs []string
	for _, p := range pats {
		switch {
		case o.tiene('F'):
			p = regexp.QuoteMeta(p)
		case !o.tiene('E') && c.Nombre() != "egrep":
			p = breAERE(p)
		}
		if o.tiene('w') {
			p = `\b(?:` + p + `)\b`
		}
		if o.tiene('x') {
			p = `^(?:` + p + `)$`
		}
		exprs = append(exprs, p)
	}
	expr := strings.Join(exprs, "|")
	if o.tiene('i') {
		expr = "(?i)" + expr
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		c.Errf("invalid regular expression")
		return 2
	}
	rec := o.tiene('r') || o.tiene('R')
	code := 0
	if rec {
		if len(files) == 0 {
			files = []string{"."}
		}
		var exp []string
		for _, f := range files {
			base := c.Abs(f)
			err := c.Sh.FS.Recorrer(c.Sh.Cred, base, func(p string, i vfs.Info) error {
				if !i.Dir {
					exp = append(exp, strings.TrimSuffix(f, "/")+strings.TrimPrefix(p, base))
				}
				return nil
			})
			if err != nil {
				c.Errf("%s: %s", f, errArchivo(err))
				code = 2
			}
		}
		files = exp
	}
	ins, ecode := c.entradas(files)
	if ecode != 0 {
		code = 2
	}
	conNombre := (len(files) > 1 || rec) && !o.tiene('h') || o.tiene('H')
	alguna := false
	for _, in := range ins {
		n := 0
		nombre := in[0]
		if nombre == "-" {
			nombre = "(standard input)"
		}
		for i, l := range lineas(in[1]) {
			m := re.MatchString(l)
			if m == o.tiene('v') {
				continue
			}
			n++
			alguna = true
			if o.tiene('q') {
				return 0
			}
			if o.tiene('c') || o.tiene('l') {
				continue
			}
			pref := ""
			if conNombre {
				pref = nombre + ":"
			}
			if o.tiene('n') {
				pref += strconv.Itoa(i+1) + ":"
			}
			if o.tiene('o') && !o.tiene('v') {
				for _, x := range re.FindAllString(l, -1) {
					fmt.Fprintln(c.Out, pref+x)
				}
				continue
			}
			fmt.Fprintln(c.Out, pref+l)
		}
		if o.tiene('c') {
			if conNombre {
				fmt.Fprintf(c.Out, "%s:%d\n", nombre, n)
			} else {
				fmt.Fprintln(c.Out, n)
			}
		}
		if o.tiene('l') && n > 0 {
			fmt.Fprintln(c.Out, nombre)
		}
	}
	if code != 0 && !o.tiene('s') {
		return code
	}
	if !alguna {
		return 1
	}
	return 0
}

func cSort(c *Ctx) int {
	o, ok := conOpciones(c, "kto", map[string]rune{"reverse": 'r', "numeric-sort": 'n', "unique": 'u', "key=": 'k', "field-separator=": 't'}, "rnufh")
	if !ok {
		return 2
	}
	ins, code := c.entradas(o.pos)
	var ls []string
	for _, in := range ins {
		ls = append(ls, lineas(in[1])...)
	}
	clave := func(l string) string {
		k := o.valor('k', "")
		if k == "" {
			return l
		}
		k, _, _ = strings.Cut(k, ",")
		n, err := strconv.Atoi(strings.TrimRight(k, "nr"))
		if err != nil || n < 1 {
			return l
		}
		var campos []string
		if t := o.valor('t', ""); t != "" {
			campos = strings.Split(l, t)
		} else {
			campos = strings.Fields(l)
		}
		if n-1 < len(campos) {
			return strings.Join(campos[n-1:], " ")
		}
		return ""
	}
	num := o.tiene('n') || strings.ContainsRune(o.valor('k', ""), 'n')
	sort.SliceStable(ls, func(i, j int) bool {
		a, b := clave(ls[i]), clave(ls[j])
		if num {
			fa, _ := strconv.ParseFloat(strings.Fields(a + " 0")[0], 64)
			fb, _ := strconv.ParseFloat(strings.Fields(b + " 0")[0], 64)
			if fa != fb {
				return fa < fb
			}
		}
		if o.tiene('f') {
			a, b = strings.ToLower(a), strings.ToLower(b)
		}
		return a < b
	})
	if o.tiene('r') {
		for i, j := 0, len(ls)-1; i < j; i, j = i+1, j-1 {
			ls[i], ls[j] = ls[j], ls[i]
		}
	}
	prev := "\x00"
	for _, l := range ls {
		if o.tiene('u') && l == prev {
			continue
		}
		prev = l
		fmt.Fprintln(c.Out, l)
	}
	return code
}

func cUniq(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"count": 'c', "repeated": 'd', "unique": 'u', "ignore-case": 'i'}, "cdui")
	if !ok {
		return 1
	}
	ins, code := c.entradas(o.pos)
	if len(ins) == 0 {
		return code
	}
	ls := lineas(ins[0][1])
	for i := 0; i < len(ls); {
		j := i + 1
		for j < len(ls) && (ls[j] == ls[i] || (o.tiene('i') && strings.EqualFold(ls[j], ls[i]))) {
			j++
		}
		n := j - i
		if (o.tiene('d') && n < 2) || (o.tiene('u') && n > 1) {
			i = j
			continue
		}
		if o.tiene('c') {
			fmt.Fprintf(c.Out, "%7d %s\n", n, ls[i])
		} else {
			fmt.Fprintln(c.Out, ls[i])
		}
		i = j
	}
	return code
}

// rangos interpreta listas de cut como "1,3-5,7-".
func rangos(spec string) (func(int) bool, error) {
	type r struct{ a, b int }
	var rs []r
	for _, p := range strings.Split(spec, ",") {
		a, b, guion := strings.Cut(p, "-")
		x, y := 1, 1<<30
		var err error
		if a != "" {
			if x, err = strconv.Atoi(a); err != nil {
				return nil, err
			}
		}
		if !guion {
			y = x
		} else if b != "" {
			if y, err = strconv.Atoi(b); err != nil {
				return nil, err
			}
		}
		if x < 1 {
			return nil, fmt.Errorf("fields and positions are numbered from 1")
		}
		rs = append(rs, r{x, y})
	}
	return func(i int) bool {
		for _, x := range rs {
			if i >= x.a && i <= x.b {
				return true
			}
		}
		return false
	}, nil
}

func cCut(c *Ctx) int {
	o, ok := conOpciones(c, "dfcb", map[string]rune{"delimiter=": 'd', "fields=": 'f', "characters=": 'c'}, "s")
	if !ok {
		return 1
	}
	spec, porCampo := o.valor('f', ""), true
	if spec == "" {
		spec, porCampo = o.valor('c', o.valor('b', "")), false
	}
	if spec == "" {
		c.Errf("you must specify a list of bytes, characters, or fields")
		return 1
	}
	sel, err := rangos(spec)
	if err != nil {
		c.Errf("invalid field value '%s'", spec)
		return 1
	}
	delim := o.valor('d', "\t")
	ins, code := c.entradas(o.pos)
	for _, in := range ins {
		for _, l := range lineas(in[1]) {
			var out []string
			if porCampo {
				campos := strings.Split(l, delim)
				if len(campos) == 1 {
					if !o.tiene('s') {
						fmt.Fprintln(c.Out, l)
					}
					continue
				}
				for i, x := range campos {
					if sel(i + 1) {
						out = append(out, x)
					}
				}
				fmt.Fprintln(c.Out, strings.Join(out, delim))
				continue
			}
			var b strings.Builder
			for i, r := range []rune(l) {
				if sel(i + 1) {
					b.WriteRune(r)
				}
			}
			fmt.Fprintln(c.Out, b.String())
		}
	}
	return code
}

func expandirSet(s string) []rune {
	clases := map[string]string{"[:lower:]": "a-z", "[:upper:]": "A-Z", "[:digit:]": "0-9", "[:space:]": " \t\n\r\v\f", "[:alpha:]": "a-zA-Z", "[:alnum:]": "a-zA-Z0-9"}
	for k, v := range clases {
		s = strings.ReplaceAll(s, k, v)
	}
	s = escapes(s)
	rs := []rune(s)
	var out []rune
	for i := 0; i < len(rs); i++ {
		if i+2 < len(rs) && rs[i+1] == '-' && rs[i] <= rs[i+2] {
			for r := rs[i]; r <= rs[i+2]; r++ {
				out = append(out, r)
			}
			i += 2
			continue
		}
		out = append(out, rs[i])
	}
	return out
}

func cTr(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"delete": 'd', "squeeze-repeats": 's'}, "dsc")
	if !ok {
		return 1
	}
	if len(o.pos) == 0 || (len(o.pos) < 2 && !o.tiene('d') && !o.tiene('s')) {
		c.Errf("missing operand")
		return 1
	}
	a := expandirSet(o.pos[0])
	var b []rune
	if len(o.pos) > 1 {
		b = expandirSet(o.pos[1])
	}
	en := map[rune]int{}
	for i, r := range a {
		en[r] = i
	}
	in := []rune(string(c.Leer()))
	var out strings.Builder
	var prev rune = -1
	for _, r := range in {
		i, esta := en[r]
		switch {
		case esta && o.tiene('d'):
			continue
		case esta && len(b) > 0:
			if i >= len(b) {
				i = len(b) - 1
			}
			r = b[i]
		}
		if o.tiene('s') && r == prev && (esta || len(b) > 0 && strings.ContainsRune(string(b), r)) {
			continue
		}
		prev = r
		out.WriteRune(r)
	}
	fmt.Fprint(c.Out, out.String())
	return 0
}

func cSeq(c *Ctx) int {
	var n []int
	for _, a := range c.Args[1:] {
		x, err := strconv.Atoi(a)
		if err != nil {
			c.Errf("invalid floating point argument: '%s'", a)
			return 1
		}
		n = append(n, x)
	}
	ini, paso, fin := 1, 1, 0
	switch len(n) {
	case 1:
		fin = n[0]
	case 2:
		ini, fin = n[0], n[1]
	case 3:
		ini, paso, fin = n[0], n[1], n[2]
	default:
		c.Errf("missing operand")
		return 1
	}
	if paso == 0 {
		c.Errf("invalid Zero increment value: '0'")
		return 1
	}
	for i, k := ini, 0; (paso > 0 && i <= fin) || (paso < 0 && i >= fin); i, k = i+paso, k+1 {
		if k > 100000 {
			break
		}
		fmt.Fprintln(c.Out, i)
	}
	return 0
}

func cRev(c *Ctx) int {
	for _, l := range lineas(string(c.Leer())) {
		r := []rune(l)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		fmt.Fprintln(c.Out, string(r))
	}
	return 0
}

func cXargs(c *Ctx) int {
	args := c.Args[1:]
	if len(args) == 0 {
		args = []string{"echo"}
	}
	palabras := strings.Fields(string(c.Leer()))
	if len(palabras) == 0 {
		return 0
	}
	full := append(append([]string(nil), args...), palabras...)
	err := c.Sh.Ejecutar(full, stdio{in: strings.NewReader(""), out: c.Out, err: c.Err}, false)
	if err != nil {
		return 1
	}
	if c.Sh.ultimo != 0 {
		return 123
	}
	return 0
}

// Diff devuelve un diff unificado mínimo entre dos textos (LCS por líneas).
func Diff(a, b []string) []string {
	n, m := len(a), len(b)
	if n*m > 4_000_000 {
		return []string{"[emulador] archivos demasiado grandes para comparar"}
	}
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			out = append(out, " "+a[i])
			i++
			j++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			out = append(out, "+"+b[j])
			j++
		default:
			out = append(out, "-"+a[i])
			i++
		}
	}
	return out
}

func cDiff(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"unified": 'u', "brief": 'q'}, "uq")
	if !ok || len(o.pos) != 2 {
		if ok {
			c.Errf("missing operand")
		}
		return 2
	}
	ins, code := c.entradas(o.pos)
	if code != 0 || len(ins) != 2 {
		return 2
	}
	if ins[0][1] == ins[1][1] {
		return 0
	}
	if o.tiene('q') {
		fmt.Fprintf(c.Out, "Files %s and %s differ\n", o.pos[0], o.pos[1])
		return 1
	}
	fmt.Fprintf(c.Out, "--- %s\n+++ %s\n", o.pos[0], o.pos[1])
	for _, l := range Diff(lineas(ins[0][1]), lineas(ins[1][1])) {
		if !strings.HasPrefix(l, " ") || o.tiene('u') {
			fmt.Fprintln(c.Out, l)
		}
	}
	return 1
}
