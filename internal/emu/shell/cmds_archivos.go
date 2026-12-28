package shell

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Archivos registra las órdenes de archivos (subconjunto de GNU coreutils y findutils).
func Archivos(m map[string]Comando) {
	for k, v := range map[string]Comando{
		"ls": cLs, "mkdir": cMkdir, "rmdir": cRmdir, "touch": cTouch, "cp": cCp, "mv": cMv, "rm": cRm,
		"cat": cCat, "less": cCat, "more": cCat, "chmod": cChmod, "chown": cChown, "chgrp": cChgrp,
		"stat": cStat, "find": cFind, "basename": cBasename, "dirname": cDirname, "realpath": cRealpath,
		"tee": cTee, "ln": cLn,
	} {
		m[k] = v
	}
}

// errArchivo devuelve el texto de error al estilo coreutils.
func errArchivo(err error) string {
	return strings.TrimPrefix(err.Error(), "vfs: ")
}

func (c *Ctx) nombre(uid int) string  { return c.Sh.Sis.NombreUID(uid) }
func (c *Ctx) nombreG(gid int) string { return c.Sh.Sis.NombreGID(gid) }

// esTerminal indica si la salida es la terminal (ls en columnas).
func (c *Ctx) esTerminal() bool { _, ok := c.Out.(*acotado); return ok && c.Out == c.Sh.term }

func cLs(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"all": 'a', "almost-all": 'A', "human-readable": 'h', "directory": 'd', "recursive": 'R'}, "laAhd1RFp")
	if !ok {
		return 2
	}
	objetivos := o.pos
	if len(objetivos) == 0 {
		objetivos = []string{"."}
	}
	code := 0
	var archivos []vfs.Info
	var dirs []string
	for _, t := range objetivos {
		i, err := c.Sh.FS.Stat(c.Sh.Cred, c.Abs(t))
		if err != nil {
			c.Errf("cannot access '%s': %s", t, errArchivo(err))
			code = 2
			continue
		}
		if i.Dir && !o.tiene('d') {
			dirs = append(dirs, t)
		} else {
			i.Nombre = t
			archivos = append(archivos, i)
		}
	}
	largo := o.tiene('l')
	if len(archivos) > 0 {
		c.lsImprimir(archivos, largo, o.tiene('h'), o.tiene('1'), o.tiene('F'), o.tiene('p'))
	}
	var listar func(d string, cabecera bool)
	listar = func(d string, cabecera bool) {
		l, err := c.Sh.FS.Listar(c.Sh.Cred, c.Abs(d))
		if err != nil {
			c.Errf("cannot open directory '%s': %s", d, errArchivo(err))
			code = 2
			return
		}
		var vis []vfs.Info
		if o.tiene('a') {
			self, _ := c.Sh.FS.Stat(c.Sh.Cred, c.Abs(d))
			padre, _ := c.Sh.FS.Stat(c.Sh.Cred, path.Dir(c.Abs(d)))
			self.Nombre, padre.Nombre = ".", ".."
			vis = append(vis, self, padre)
		}
		for _, x := range l {
			if strings.HasPrefix(x.Nombre, ".") && !o.tiene('a') && !o.tiene('A') {
				continue
			}
			vis = append(vis, x)
		}
		if cabecera {
			fmt.Fprintf(c.Out, "%s:\n", d)
		}
		if largo {
			total := 0
			for _, x := range vis {
				total += bloques(x)
			}
			fmt.Fprintf(c.Out, "total %d\n", total)
		}
		c.lsImprimir(vis, largo, o.tiene('h'), o.tiene('1'), o.tiene('F'), o.tiene('p'))
		if o.tiene('R') {
			for _, x := range vis {
				if x.Dir && x.Nombre != "." && x.Nombre != ".." {
					fmt.Fprintln(c.Out)
					listar(strings.TrimSuffix(d, "/")+"/"+x.Nombre, true)
				}
			}
		}
	}
	for i, d := range dirs {
		if i > 0 || len(archivos) > 0 {
			fmt.Fprintln(c.Out)
		}
		listar(d, len(dirs)+len(archivos) > 1 || o.tiene('R'))
	}
	return code
}

func bloques(i vfs.Info) int {
	if i.Dir {
		return 4
	}
	return (i.Tam + 4095) / 4096 * 4
}

func humano(n int) string {
	if n < 1024 {
		return strconv.Itoa(n)
	}
	f := float64(n)
	for _, u := range []string{"K", "M", "G"} {
		f /= 1024
		if f < 1024 {
			if f < 10 {
				return fmt.Sprintf("%.1f%s", f, u)
			}
			return fmt.Sprintf("%.0f%s", f, u)
		}
	}
	return fmt.Sprintf("%.0fT", f/1024)
}

func (c *Ctx) lsImprimir(l []vfs.Info, largo, hum, uno, clasif, barra bool) {
	nombre := func(x vfs.Info) string {
		n := x.Nombre
		if barra && x.Dir {
			n += "/"
		}
		if clasif {
			if x.Dir {
				n += "/"
			} else if x.Modo&0o111 != 0 {
				n += "*"
			}
		}
		return n
	}
	if !largo {
		if uno || !c.esTerminal() {
			for _, x := range l {
				fmt.Fprintln(c.Out, nombre(x))
			}
			return
		}
		ns := make([]string, len(l))
		for i, x := range l {
			ns[i] = nombre(x)
		}
		if len(ns) > 0 {
			fmt.Fprintln(c.Out, strings.Join(ns, "  "))
		}
		return
	}
	filas := make([][]string, len(l))
	anchos := make([]int, 5)
	for i, x := range l {
		enl := "1"
		if x.Dir {
			enl = strconv.Itoa(2 + x.Hijos)
		}
		tam := strconv.Itoa(x.Tam)
		if x.Dir {
			tam = "4096"
		}
		if hum {
			n, _ := strconv.Atoi(tam)
			tam = humano(n)
		}
		f := []string{vfs.FormatoModo(x.Dir, x.Modo), enl, c.nombre(x.UID), c.nombreG(x.GID), tam}
		for j, v := range f {
			anchos[j] = max(anchos[j], len(v))
		}
		filas[i] = f
	}
	ahora := c.Sh.Sis.Ahora()
	for i, x := range l {
		f := filas[i]
		fecha := x.MTime.Format("Jan _2 15:04")
		if ahora.Sub(x.MTime) > 182*24*time.Hour || x.MTime.After(ahora) {
			fecha = x.MTime.Format("Jan _2  2006")
		}
		fmt.Fprintf(c.Out, "%s %*s %-*s %-*s %*s %s %s\n", f[0], anchos[1], f[1], anchos[2], f[2], anchos[3], f[3], anchos[4], f[4], fecha, nombre(x))
	}
}

func cMkdir(c *Ctx) int {
	o, ok := conOpciones(c, "m", map[string]rune{"parents": 'p', "verbose": 'v', "mode=": 'm'}, "pv")
	if !ok {
		return 1
	}
	if len(o.pos) == 0 {
		c.Errf("missing operand")
		return 1
	}
	code := 0
	for _, d := range o.pos {
		if err := c.Sh.FS.Mkdir(c.Sh.Cred, c.Abs(d), o.tiene('p')); err != nil {
			c.Errf("cannot create directory '%s': %s", d, errArchivo(err))
			code = 1
			continue
		}
		if m := o.valor('m', ""); m != "" {
			if n, err := strconv.ParseUint(m, 8, 32); err == nil {
				_ = c.Sh.FS.Chmod(c.Sh.Cred, c.Abs(d), uint32(n))
			}
		}
		if o.tiene('v') {
			fmt.Fprintf(c.Out, "mkdir: created directory '%s'\n", d)
		}
	}
	return code
}

func cRmdir(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"parents": 'p'}, "p")
	if !ok {
		return 1
	}
	code := 0
	for _, d := range o.pos {
		if err := c.Sh.FS.Rmdir(c.Sh.Cred, c.Abs(d)); err != nil {
			c.Errf("failed to remove '%s': %s", d, errArchivo(err))
			code = 1
		}
	}
	return code
}

func cTouch(c *Ctx) int {
	o, ok := conOpciones(c, "", nil, "c")
	if !ok {
		return 1
	}
	if len(o.pos) == 0 {
		c.Errf("missing file operand")
		return 1
	}
	code := 0
	for _, f := range o.pos {
		if err := c.Sh.FS.Tocar(c.Sh.Cred, c.Abs(f)); err != nil {
			c.Errf("cannot touch '%s': %s", f, errArchivo(err))
			code = 1
		}
	}
	return code
}

// destino calcula la ruta final de cp/mv: si dst es un directorio, dst/base(src).
func (c *Ctx) destino(src, dst string, varios bool) (string, error) {
	abs := c.Abs(dst)
	i, err := c.Sh.FS.Stat(c.Sh.Cred, abs)
	if err == nil && i.Dir {
		return abs + "/" + path.Base(c.Abs(src)), nil
	}
	if varios {
		return "", fmt.Errorf("target '%s' is not a directory", dst)
	}
	return abs, nil
}

func cCp(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"recursive": 'r', "verbose": 'v', "archive": 'a', "force": 'f', "interactive": 'i'}, "rRvafip")
	if !ok {
		return 1
	}
	if len(o.pos) < 2 {
		c.Errf("missing destination file operand after '%s'", strings.Join(o.pos, " "))
		return 1
	}
	srcs, dst := o.pos[:len(o.pos)-1], o.pos[len(o.pos)-1]
	rec := o.tiene('r') || o.tiene('R') || o.tiene('a')
	code := 0
	for _, s := range srcs {
		fin, err := c.destino(s, dst, len(srcs) > 1)
		if err != nil {
			c.Errf("%v", err)
			return 1
		}
		i, err := c.Sh.FS.Stat(c.Sh.Cred, c.Abs(s))
		if err != nil {
			c.Errf("cannot stat '%s': %s", s, errArchivo(err))
			code = 1
			continue
		}
		if i.Dir && !rec {
			c.Errf("-r not specified; omitting directory '%s'", s)
			code = 1
			continue
		}
		if err := c.Sh.FS.Copiar(c.Sh.Cred, c.Abs(s), fin, rec); err != nil {
			c.Errf("cannot copy '%s': %s", s, errArchivo(err))
			code = 1
			continue
		}
		if o.tiene('v') {
			fmt.Fprintf(c.Out, "'%s' -> '%s'\n", s, fin)
		}
	}
	return code
}

func cMv(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"verbose": 'v', "force": 'f', "interactive": 'i'}, "vfin")
	if !ok {
		return 1
	}
	if len(o.pos) < 2 {
		c.Errf("missing destination file operand after '%s'", strings.Join(o.pos, " "))
		return 1
	}
	srcs, dst := o.pos[:len(o.pos)-1], o.pos[len(o.pos)-1]
	code := 0
	for _, s := range srcs {
		fin, err := c.destino(s, dst, len(srcs) > 1)
		if err != nil {
			c.Errf("%v", err)
			return 1
		}
		if err := c.Sh.FS.Renombrar(c.Sh.Cred, c.Abs(s), fin); err != nil {
			if err == vfs.ErrNoExiste {
				c.Errf("cannot stat '%s': %s", s, errArchivo(err))
			} else {
				c.Errf("cannot move '%s' to '%s': %s", s, dst, errArchivo(err))
			}
			code = 1
			continue
		}
		if o.tiene('v') {
			fmt.Fprintf(c.Out, "renamed '%s' -> '%s'\n", s, fin)
		}
	}
	return code
}

func cRm(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"recursive": 'r', "force": 'f', "verbose": 'v', "dir": 'd', "interactive": 'i'}, "rRfvdi")
	if !ok {
		return 1
	}
	if len(o.pos) == 0 && !o.tiene('f') {
		c.Errf("missing operand")
		return 1
	}
	rec := o.tiene('r') || o.tiene('R')
	code := 0
	for _, f := range o.pos {
		abs := c.Abs(f)
		if abs == "/" {
			c.Errf("it is dangerous to operate recursively on '/'")
			code = 1
			continue
		}
		i, err := c.Sh.FS.Stat(c.Sh.Cred, abs)
		if err == nil && i.Dir && !rec {
			if o.tiene('d') && i.Hijos == 0 {
				err = c.Sh.FS.Rmdir(c.Sh.Cred, abs)
			} else {
				c.Errf("cannot remove '%s': Is a directory", f)
				code = 1
				continue
			}
		} else if err == nil {
			err = c.Sh.FS.Borrar(c.Sh.Cred, abs, rec)
		}
		if err != nil {
			if o.tiene('f') && err == vfs.ErrNoExiste {
				continue
			}
			c.Errf("cannot remove '%s': %s", f, errArchivo(err))
			code = 1
			continue
		}
		if o.tiene('v') {
			fmt.Fprintf(c.Out, "removed '%s'\n", f)
		}
	}
	return code
}

func cCat(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"number": 'n'}, "nAeEsTvRrSXF")
	if !ok {
		return 1
	}
	archivos := o.pos
	if len(archivos) == 0 {
		archivos = []string{"-"}
	}
	code := 0
	n := 0
	for _, f := range archivos {
		var data []byte
		if f == "-" {
			data = c.Leer()
		} else {
			var err error
			data, err = c.Sh.FS.Leer(c.Sh.Cred, c.Abs(f))
			if err != nil {
				c.Errf("%s: %s", f, errArchivo(err))
				code = 1
				continue
			}
		}
		if o.tiene('n') && c.Nombre() == "cat" {
			for _, l := range lineas(string(data)) {
				n++
				fmt.Fprintf(c.Out, "%6d\t%s\n", n, l)
			}
			continue
		}
		c.Out.Write(data)
	}
	return code
}

// lineas divide sin la línea vacía final de un texto terminado en \n.
func lineas(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// --- Permisos ---

// modoSimbolico aplica "u+x,go-w", "a=r" o "755" sobre m.
func modoSimbolico(spec string, m uint32, dir bool, umask uint32) (uint32, error) {
	if n, err := strconv.ParseUint(spec, 8, 32); err == nil {
		if n > 0o7777 {
			return 0, fmt.Errorf("invalid mode: '%s'", spec)
		}
		return uint32(n), nil
	}
	for _, cl := range strings.Split(spec, ",") {
		i := 0
		var quien uint32
		for i < len(cl) && strings.ContainsRune("ugoa", rune(cl[i])) {
			switch cl[i] {
			case 'u':
				quien |= 0o4700
			case 'g':
				quien |= 0o2070
			case 'o':
				quien |= 0o1007
			case 'a':
				quien |= 0o7777
			}
			i++
		}
		implicito := quien == 0
		if implicito {
			quien = 0o7777
		}
		if i >= len(cl) {
			return 0, fmt.Errorf("invalid mode: '%s'", spec)
		}
		for i < len(cl) {
			op := cl[i]
			if op != '+' && op != '-' && op != '=' {
				return 0, fmt.Errorf("invalid mode: '%s'", spec)
			}
			i++
			var bits uint32
			for i < len(cl) && strings.ContainsRune("rwxXst", rune(cl[i])) {
				switch cl[i] {
				case 'r':
					bits |= 0o444
				case 'w':
					bits |= 0o222
				case 'x':
					bits |= 0o111
				case 'X':
					if dir || m&0o111 != 0 {
						bits |= 0o111
					}
				case 's':
					bits |= 0o6000
				case 't':
					bits |= 0o1000
				}
				i++
			}
			bits &= quien
			if implicito && op != '-' {
				bits &^= umask
			}
			switch op {
			case '+':
				m |= bits
			case '-':
				m &^= bits
			case '=':
				m = (m &^ (quien & 0o7777)) | bits
			}
		}
	}
	return m, nil
}

func (c *Ctx) recorrerSi(rec bool, p string, fn func(string) error) error {
	if !rec {
		return fn(p)
	}
	var rutas []string
	if err := c.Sh.FS.Recorrer(c.Sh.Cred, p, func(r string, _ vfs.Info) error { rutas = append(rutas, r); return nil }); err != nil && len(rutas) == 0 {
		return err
	}
	for _, r := range rutas {
		if err := fn(r); err != nil {
			return err
		}
	}
	return nil
}

func cChmod(c *Ctx) int {
	// chmod acepta modos como "-w": se separan antes del análisis de opciones.
	var rec, verb bool
	var resto []string
	for _, a := range c.Args[1:] {
		switch a {
		case "-R", "--recursive":
			rec = true
		case "-v", "--verbose":
			verb = true
		default:
			resto = append(resto, a)
		}
	}
	if len(resto) < 2 {
		c.Errf("missing operand")
		return 1
	}
	spec := resto[0]
	code := 0
	for _, f := range resto[1:] {
		err := c.recorrerSi(rec, c.Abs(f), func(p string) error {
			i, err := c.Sh.FS.Stat(c.Sh.Cred, p)
			if err != nil {
				return err
			}
			m, err := modoSimbolico(spec, i.Modo, i.Dir, c.Sh.FS.Umask)
			if err != nil {
				return err
			}
			if err := c.Sh.FS.Chmod(c.Sh.Cred, p, m); err != nil {
				return err
			}
			if verb {
				fmt.Fprintf(c.Out, "mode of '%s' changed from %04o to %04o\n", f, i.Modo, m)
			}
			return nil
		})
		if err != nil {
			if strings.HasPrefix(err.Error(), "invalid mode") {
				c.Errf("%v", err)
				return 1
			}
			if err == vfs.ErrNoExiste {
				c.Errf("cannot access '%s': %s", f, errArchivo(err))
			} else {
				c.Errf("changing permissions of '%s': %s", f, errArchivo(err))
			}
			code = 1
		}
	}
	return code
}

func (c *Ctx) resolverDueño(spec string) (int, int, error) {
	uid, gid := -1, -1
	u, g, conGrupo := strings.Cut(spec, ":")
	if !conGrupo {
		u, g, conGrupo = strings.Cut(spec, ".")
	}
	if u != "" {
		us, ok := c.Sh.Sis.Usuario(u)
		if !ok {
			return 0, 0, fmt.Errorf("invalid user: '%s'", spec)
		}
		uid = us.UID
		if conGrupo && g == "" {
			gid = us.GID
		}
	}
	if g != "" {
		gr, ok := c.Sh.Sis.Grupo(g)
		if !ok {
			return 0, 0, fmt.Errorf("invalid group: '%s'", spec)
		}
		gid = gr.GID
	}
	return uid, gid, nil
}

func cChown(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"recursive": 'R', "verbose": 'v'}, "Rvh")
	if !ok {
		return 1
	}
	if len(o.pos) < 2 {
		c.Errf("missing operand")
		return 1
	}
	uid, gid, err := c.resolverDueño(o.pos[0])
	if err != nil {
		c.Errf("%v", err)
		return 1
	}
	return c.chown(o.pos[1:], uid, gid, o.tiene('R'))
}

func cChgrp(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"recursive": 'R'}, "Rvh")
	if !ok {
		return 1
	}
	if len(o.pos) < 2 {
		c.Errf("missing operand")
		return 1
	}
	g, ok2 := c.Sh.Sis.Grupo(o.pos[0])
	if !ok2 {
		c.Errf("invalid group: '%s'", o.pos[0])
		return 1
	}
	return c.chown(o.pos[1:], -1, g.GID, o.tiene('R'))
}

func (c *Ctx) chown(files []string, uid, gid int, rec bool) int {
	code := 0
	for _, f := range files {
		err := c.recorrerSi(rec, c.Abs(f), func(p string) error { return c.Sh.FS.Chown(c.Sh.Cred, p, uid, gid) })
		if err != nil {
			if err == vfs.ErrNoExiste {
				c.Errf("cannot access '%s': %s", f, errArchivo(err))
			} else {
				c.Errf("changing ownership of '%s': %s", f, errArchivo(err))
			}
			code = 1
		}
	}
	return code
}

func cStat(c *Ctx) int {
	o, ok := conOpciones(c, "c", map[string]rune{"format=": 'c'}, "L")
	if !ok {
		return 1
	}
	if len(o.pos) == 0 {
		c.Errf("missing operand")
		return 1
	}
	code := 0
	for _, f := range o.pos {
		i, err := c.Sh.FS.Stat(c.Sh.Cred, c.Abs(f))
		if err != nil {
			c.Errf("cannot statx '%s': %s", f, errArchivo(err))
			code = 1
			continue
		}
		tipo := "regular file"
		if i.Dir {
			tipo = "directory"
		} else if i.Tam == 0 {
			tipo = "regular empty file"
		}
		formato := o.valor('c', "")
		if formato == "" {
			fmt.Fprintf(c.Out, "  File: %s\n  Size: %d\t\t%s\nAccess: (%04o/%s)  Uid: (%5d/%8s)   Gid: (%5d/%8s)\nModify: %s\n",
				f, i.Tam, tipo, i.Modo, vfs.FormatoModo(i.Dir, i.Modo), i.UID, c.nombre(i.UID), i.GID, c.nombreG(i.GID),
				i.MTime.Format("2006-01-02 15:04:05.000000000 -0700"))
			continue
		}
		r := strings.NewReplacer("%a", strconv.FormatUint(uint64(i.Modo), 8), "%A", vfs.FormatoModo(i.Dir, i.Modo),
			"%U", c.nombre(i.UID), "%G", c.nombreG(i.GID), "%u", strconv.Itoa(i.UID), "%g", strconv.Itoa(i.GID),
			"%s", strconv.Itoa(i.Tam), "%n", f, "%F", tipo, "%%", "%")
		fmt.Fprintln(c.Out, r.Replace(formato))
	}
	return code
}

func cFind(c *Ctx) int {
	args := c.Args[1:]
	var raices []string
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		raices = append(raices, args[0])
		args = args[1:]
	}
	if len(raices) == 0 {
		raices = []string{"."}
	}
	var nombre, inombre, tipo, usuario string
	maxd, mind := -1, 0
	for i := 0; i < len(args); i++ {
		sig := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch args[i] {
		case "-name":
			nombre = sig()
		case "-iname":
			inombre = strings.ToLower(sig())
		case "-type":
			tipo = sig()
		case "-user":
			usuario = sig()
		case "-maxdepth":
			maxd, _ = strconv.Atoi(sig())
		case "-mindepth":
			mind, _ = strconv.Atoi(sig())
		case "-print":
		default:
			c.Errf("[emulador] opción no soportada: %s (se emulan -name, -iname, -type, -user, -maxdepth, -mindepth)", args[i])
			return 1
		}
	}
	code := 0
	for _, r := range raices {
		base := c.Abs(r)
		err := c.Sh.FS.Recorrer(c.Sh.Cred, base, func(p string, i vfs.Info) error {
			rel := r + strings.TrimPrefix(p, base)
			prof := 0
			if p != base {
				prof = strings.Count(strings.TrimPrefix(p, base), "/")
			}
			if maxd >= 0 && prof > maxd {
				return nil
			}
			if prof < mind {
				return nil
			}
			if nombre != "" && !coincide(nombre, path.Base(p)) {
				return nil
			}
			if inombre != "" && !coincide(inombre, strings.ToLower(path.Base(p))) {
				return nil
			}
			if (tipo == "f" && i.Dir) || (tipo == "d" && !i.Dir) {
				return nil
			}
			if usuario != "" && c.nombre(i.UID) != usuario {
				return nil
			}
			fmt.Fprintln(c.Out, rel)
			return nil
		})
		if err != nil {
			c.Errf("'%s': %s", r, errArchivo(err))
			code = 1
		}
	}
	return code
}

func cBasename(c *Ctx) int {
	if len(c.Args) < 2 {
		c.Errf("missing operand")
		return 1
	}
	b := path.Base(c.Args[1])
	if len(c.Args) > 2 {
		b = strings.TrimSuffix(b, c.Args[2])
	}
	fmt.Fprintln(c.Out, b)
	return 0
}

func cDirname(c *Ctx) int {
	if len(c.Args) < 2 {
		c.Errf("missing operand")
		return 1
	}
	for _, a := range c.Args[1:] {
		fmt.Fprintln(c.Out, path.Dir(a))
	}
	return 0
}

func cRealpath(c *Ctx) int {
	for _, a := range c.Args[1:] {
		fmt.Fprintln(c.Out, c.Abs(a))
	}
	return 0
}

func cTee(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"append": 'a'}, "a")
	if !ok {
		return 1
	}
	data := c.Leer()
	c.Out.Write(data)
	code := 0
	for _, f := range o.pos {
		if err := c.Sh.FS.Escribir(c.Sh.Cred, c.Abs(f), data, o.tiene('a')); err != nil {
			c.Errf("%s: %s", f, errArchivo(err))
			code = 1
		}
	}
	return code
}

func cLn(c *Ctx) int {
	c.Errf("[emulador] los enlaces no se emulan; usa cp")
	return 1
}

// ordenarNombres ordena por bytes (LC_ALL=C).
func ordenarNombres(s []string) { sort.Strings(s) }
