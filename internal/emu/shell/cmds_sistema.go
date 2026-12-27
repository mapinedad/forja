package shell

import (
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// SistemaCmds registra las órdenes de usuarios, procesos y entorno.
func SistemaCmds(m map[string]Comando) {
	for k, v := range map[string]Comando{
		"whoami": cWhoami, "id": cId, "groups": cGroups, "sudo": cSudo, "useradd": cUseradd,
		"usermod": cUsermod, "groupadd": cGroupadd, "userdel": cUserdel, "passwd": cPasswd, "su": cSu,
		"ps": cPs, "kill": cKill, "pkill": cPkill, "pgrep": cPgrep, "top": cTop, "sleep": cSleep,
		"env": cEnv, "printenv": cPrintenv, "uname": cUname, "hostname": cHostname, "date": cDate,
		"which": cWhich, "bash": cBash, "sh": cBash, "nano": cNano, "vi": cNano, "vim": cNano, "man": cMan, "getent": cGetent, "nohup": cNohup,
	} {
		m[k] = v
	}
}

func cWhoami(c *Ctx) int {
	fmt.Fprintln(c.Out, c.Sh.Usuario)
	return 0
}

func (c *Ctx) usuarioArg(args []string) (Usuario, bool) {
	nombre := c.Sh.Usuario
	if len(args) > 0 {
		nombre = args[0]
	}
	u, ok := c.Sh.Sis.Usuario(nombre)
	if !ok {
		c.Errf("'%s': no such user", nombre)
	}
	return u, ok
}

func cId(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"user": 'u', "group": 'g', "groups": 'G', "name": 'n'}, "ugGn")
	if !ok {
		return 1
	}
	u, ok := c.usuarioArg(o.pos)
	if !ok {
		return 1
	}
	gs := c.Sh.Sis.GruposDe(u)
	switch {
	case o.tiene('u'):
		if o.tiene('n') {
			fmt.Fprintln(c.Out, u.Nombre)
		} else {
			fmt.Fprintln(c.Out, u.UID)
		}
		return 0
	case o.tiene('g'):
		if o.tiene('n') {
			fmt.Fprintln(c.Out, c.nombreG(u.GID))
		} else {
			fmt.Fprintln(c.Out, u.GID)
		}
		return 0
	case o.tiene('G'):
		var p []string
		for _, g := range gs {
			if o.tiene('n') {
				p = append(p, g.Nombre)
			} else {
				p = append(p, strconv.Itoa(g.GID))
			}
		}
		fmt.Fprintln(c.Out, strings.Join(p, " "))
		return 0
	}
	var p []string
	for _, g := range gs {
		p = append(p, fmt.Sprintf("%d(%s)", g.GID, g.Nombre))
	}
	fmt.Fprintf(c.Out, "uid=%d(%s) gid=%d(%s) groups=%s\n", u.UID, u.Nombre, u.GID, c.nombreG(u.GID), strings.Join(p, ","))
	return 0
}

func cGroups(c *Ctx) int {
	u, ok := c.usuarioArg(c.Args[1:])
	if !ok {
		return 1
	}
	var p []string
	for _, g := range c.Sh.Sis.GruposDe(u) {
		p = append(p, g.Nombre)
	}
	if len(c.Args) > 1 {
		fmt.Fprintf(c.Out, "%s : %s\n", u.Nombre, strings.Join(p, " "))
	} else {
		fmt.Fprintln(c.Out, strings.Join(p, " "))
	}
	return 0
}

func (c *Ctx) esSudoer() bool {
	if c.Sh.Cred.UID == 0 {
		return true
	}
	g, ok := c.Sh.Sis.Grupo("sudo")
	if !ok {
		return false
	}
	for _, x := range c.Sh.Cred.Grupos {
		if x == g.GID {
			return true
		}
	}
	return false
}

// ComoUsuario ejecuta fn con la identidad de otro usuario y la restaura después.
func (s *Shell) ComoUsuario(nombre string, fn func()) bool {
	u, ok := s.Sis.Usuario(nombre)
	if !ok {
		return false
	}
	cred, usr, home, user := s.Cred, s.Usuario, s.vars["HOME"], s.vars["USER"]
	s.Cred, s.Usuario = s.Sis.Cred(u), u.Nombre
	s.setVar("USER", u.Nombre, true)
	fn()
	s.Cred, s.Usuario = cred, usr
	s.vars["HOME"], s.vars["USER"] = home, user
	return true
}

func cSudo(c *Ctx) int {
	args := c.Args[1:]
	objetivo := "root"
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "-u":
			if len(args) < 2 {
				c.Errf("option requires an argument -- 'u'")
				return 1
			}
			objetivo, args = args[1], args[2:]
			continue
		case "-i", "-s":
			c.Errf("[emulador] no se abre un shell de root: antepón sudo a cada orden")
			return 1
		case "--":
			args = args[1:]
		default:
			args = args[1:]
		}
	}
	if len(args) == 0 {
		fmt.Fprintln(c.Err, "usage: sudo [-u user] command")
		return 1
	}
	if !c.esSudoer() {
		fmt.Fprintf(c.Err, "%s is not in the sudoers file.\n", c.Sh.Usuario)
		return 1
	}
	if args[0] == "su" || args[0] == "bash" && len(args) == 1 {
		c.Errf("[emulador] no se abre un shell de root: antepón sudo a cada orden")
		return 1
	}
	code := 0
	ok := c.Sh.ComoUsuario(objetivo, func() {
		_ = c.Sh.Ejecutar(args, stdio{in: c.In, out: c.Out, err: c.Err}, c.Bg)
		code = c.Sh.ultimo
	})
	if !ok {
		c.Errf("unknown user %s", objetivo)
		return 1
	}
	return code
}

func cSu(c *Ctx) int {
	c.Errf("[emulador] su no se emula; usa sudo -u USUARIO ORDEN")
	return 1
}

func (c *Ctx) exigirRoot() bool {
	if c.Sh.Cred.UID != 0 {
		c.Errf("Permission denied.")
		fmt.Fprintf(c.Err, "%s: cannot lock /etc/passwd; try again later.\n", c.Nombre())
		return false
	}
	return true
}

func (c *Ctx) anexarLinea(archivo, linea string) error {
	data, err := c.Sh.FS.Leer(vfs.Root, archivo)
	if err != nil {
		return err
	}
	return c.Sh.FS.Escribir(vfs.Root, archivo, append(data, []byte(linea+"\n")...), false)
}

var nombreValido = func(s string) bool {
	if s == "" || len(s) > 32 {
		return false
	}
	for i, r := range s {
		if !(r >= 'a' && r <= 'z' || r == '_' || i > 0 && (r >= '0' && r <= '9' || r == '-')) {
			return false
		}
	}
	return true
}

func (c *Ctx) siguienteID(usados func(int) bool) int {
	for i := 1001; i < 60000; i++ {
		if !usados(i) {
			return i
		}
	}
	return 60000
}

func cUseradd(c *Ctx) int {
	o, ok := conOpciones(c, "sGgdcu", map[string]rune{"create-home": 'm', "shell=": 's', "groups=": 'G', "gid=": 'g', "home-dir=": 'd', "uid=": 'u', "comment=": 'c'}, "mMrN")
	if !ok {
		return 2
	}
	if !c.exigirRoot() {
		return 1
	}
	if len(o.pos) != 1 || !nombreValido(o.pos[0]) {
		c.Errf("invalid user name '%s'", strings.Join(o.pos, " "))
		return 3
	}
	nombre := o.pos[0]
	if _, existe := c.Sh.Sis.Usuario(nombre); existe {
		c.Errf("user '%s' already exists", nombre)
		return 9
	}
	uid := c.siguienteID(func(i int) bool {
		for _, u := range c.Sh.Sis.Usuarios() {
			if u.UID == i {
				return true
			}
		}
		return false
	})
	if v := o.valor('u', ""); v != "" {
		uid, _ = strconv.Atoi(v)
	}
	gid := -1
	if g := o.valor('g', ""); g != "" {
		gr, ok := c.Sh.Sis.Grupo(g)
		if !ok {
			c.Errf("group '%s' does not exist", g)
			return 6
		}
		gid = gr.GID
	}
	var sup []string
	if gs := o.valor('G', ""); gs != "" {
		for _, g := range strings.Split(gs, ",") {
			if _, ok := c.Sh.Sis.Grupo(g); !ok {
				c.Errf("group '%s' does not exist", g)
				return 6
			}
			sup = append(sup, g)
		}
	}
	if gid == -1 {
		if _, existe := c.Sh.Sis.Grupo(nombre); existe {
			c.Errf("group %s exists - if you want to add this user to that group, use -g.", nombre)
			return 9
		}
		gid = uid
		if _, usado := c.Sh.Sis.Grupo(strconv.Itoa(gid)); usado {
			gid = c.siguienteID(func(i int) bool { _, u := c.Sh.Sis.Grupo(strconv.Itoa(i)); return u })
		}
		if err := c.anexarLinea("/etc/group", fmt.Sprintf("%s:x:%d:", nombre, gid)); err != nil {
			c.Errf("%v", err)
			return 1
		}
	}
	home := o.valor('d', "/home/"+nombre)
	shellU := o.valor('s', "/bin/sh")
	if err := c.anexarLinea("/etc/passwd", fmt.Sprintf("%s:x:%d:%d:%s:%s:%s", nombre, uid, gid, o.valor('c', ""), home, shellU)); err != nil {
		c.Errf("%v", err)
		return 1
	}
	for _, g := range sup {
		c.Sh.Sis.AñadirAGrupo(nombre, g)
	}
	if o.tiene('m') {
		// Como useradd -m: crea el home (0700, HOME_MODE de Debian) y copia /etc/skel.
		if err := c.Sh.FS.Sembrar(home, true, 0o700, uid, gid, nil); err == nil {
			if skel, err := c.Sh.FS.Listar(vfs.Root, "/etc/skel"); err == nil {
				for _, f := range skel {
					data, _ := c.Sh.FS.Leer(vfs.Root, "/etc/skel/"+f.Nombre)
					_ = c.Sh.FS.Sembrar(home+"/"+f.Nombre, false, f.Modo, uid, gid, data)
				}
			}
		}
	}
	return 0
}

// AñadirAGrupo añade usuario a la lista de miembros del grupo.
func (s *Sistema) AñadirAGrupo(usuario, grupo string) {
	data, _ := s.FS.Leer(vfs.Root, "/etc/group")
	ls := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, l := range ls {
		f := strings.Split(l, ":")
		if len(f) < 4 || (f[0] != grupo && f[2] != grupo) {
			continue
		}
		var m []string
		if f[3] != "" {
			m = strings.Split(f[3], ",")
		}
		for _, x := range m {
			if x == usuario {
				return
			}
		}
		f[3] = strings.Join(append(m, usuario), ",")
		ls[i] = strings.Join(f, ":")
	}
	_ = s.FS.Escribir(vfs.Root, "/etc/group", []byte(strings.Join(ls, "\n")+"\n"), false)
}

func (s *Sistema) quitarDeGrupos(usuario string, conservar map[string]bool) {
	data, _ := s.FS.Leer(vfs.Root, "/etc/group")
	ls := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, l := range ls {
		f := strings.Split(l, ":")
		if len(f) < 4 || f[3] == "" || conservar[f[0]] {
			continue
		}
		var m []string
		for _, x := range strings.Split(f[3], ",") {
			if x != usuario {
				m = append(m, x)
			}
		}
		f[3] = strings.Join(m, ",")
		ls[i] = strings.Join(f, ":")
	}
	_ = s.FS.Escribir(vfs.Root, "/etc/group", []byte(strings.Join(ls, "\n")+"\n"), false)
}

func cUsermod(c *Ctx) int {
	o, ok := conOpciones(c, "Gs", map[string]rune{"append": 'a', "groups=": 'G', "shell=": 's'}, "aL")
	if !ok {
		return 2
	}
	if !c.exigirRoot() {
		return 1
	}
	if len(o.pos) != 1 {
		fmt.Fprintln(c.Err, "Usage: usermod [options] LOGIN")
		return 2
	}
	u, ok := c.Sh.Sis.Usuario(o.pos[0])
	if !ok {
		c.Errf("user '%s' does not exist", o.pos[0])
		return 6
	}
	if gs := o.valor('G', ""); o.tiene('G') {
		lista := strings.Split(gs, ",")
		keep := map[string]bool{}
		for _, g := range lista {
			if _, ok := c.Sh.Sis.Grupo(g); !ok {
				c.Errf("group '%s' does not exist", g)
				return 6
			}
			keep[g] = true
		}
		if !o.tiene('a') {
			c.Sh.Sis.quitarDeGrupos(u.Nombre, keep)
		}
		for _, g := range lista {
			c.Sh.Sis.AñadirAGrupo(u.Nombre, g)
		}
	}
	if sh := o.valor('s', ""); sh != "" {
		c.Sh.Sis.cambiarCampo(u.Nombre, 6, sh)
	}
	return 0
}

func (s *Sistema) cambiarCampo(usuario string, campo int, valor string) {
	data, _ := s.FS.Leer(vfs.Root, "/etc/passwd")
	ls := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, l := range ls {
		f := strings.Split(l, ":")
		if len(f) == 7 && f[0] == usuario {
			f[campo] = valor
			ls[i] = strings.Join(f, ":")
		}
	}
	_ = s.FS.Escribir(vfs.Root, "/etc/passwd", []byte(strings.Join(ls, "\n")+"\n"), false)
}

func cGroupadd(c *Ctx) int {
	o, ok := conOpciones(c, "g", map[string]rune{"gid=": 'g'}, "rf")
	if !ok {
		return 2
	}
	if !c.exigirRoot() {
		return 10
	}
	if len(o.pos) != 1 || !nombreValido(o.pos[0]) {
		c.Errf("'%s' is not a valid group name", strings.Join(o.pos, " "))
		return 3
	}
	if _, existe := c.Sh.Sis.Grupo(o.pos[0]); existe {
		if o.tiene('f') {
			return 0
		}
		c.Errf("group '%s' already exists", o.pos[0])
		return 9
	}
	gid := c.siguienteID(func(i int) bool { _, u := c.Sh.Sis.Grupo(strconv.Itoa(i)); return u })
	if v := o.valor('g', ""); v != "" {
		gid, _ = strconv.Atoi(v)
	}
	if err := c.anexarLinea("/etc/group", fmt.Sprintf("%s:x:%d:", o.pos[0], gid)); err != nil {
		c.Errf("%v", err)
		return 10
	}
	return 0
}

func cUserdel(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"remove": 'r'}, "rf")
	if !ok {
		return 2
	}
	if !c.exigirRoot() {
		return 1
	}
	if len(o.pos) != 1 {
		fmt.Fprintln(c.Err, "Usage: userdel [options] LOGIN")
		return 2
	}
	u, ok := c.Sh.Sis.Usuario(o.pos[0])
	if !ok {
		c.Errf("user '%s' does not exist", o.pos[0])
		return 6
	}
	data, _ := c.Sh.FS.Leer(vfs.Root, "/etc/passwd")
	var keep []string
	for _, l := range lineas(string(data)) {
		if !strings.HasPrefix(l, u.Nombre+":") {
			keep = append(keep, l)
		}
	}
	_ = c.Sh.FS.Escribir(vfs.Root, "/etc/passwd", []byte(strings.Join(keep, "\n")+"\n"), false)
	c.Sh.Sis.quitarDeGrupos(u.Nombre, nil)
	data, _ = c.Sh.FS.Leer(vfs.Root, "/etc/group")
	keep = nil
	for _, l := range lineas(string(data)) {
		if !strings.HasPrefix(l, u.Nombre+":x:"+strconv.Itoa(u.GID)+":") {
			keep = append(keep, l)
		}
	}
	_ = c.Sh.FS.Escribir(vfs.Root, "/etc/group", []byte(strings.Join(keep, "\n")+"\n"), false)
	if o.tiene('r') {
		_ = c.Sh.FS.Borrar(vfs.Root, u.Home, true)
	}
	return 0
}

func cPasswd(c *Ctx) int {
	c.Errf("[emulador] las contraseñas no se emulan (en el taller real, usa sudo passwd USUARIO)")
	return 1
}

// --- Procesos ---

func (c *Ctx) tiempoCPU(p *Proceso) string { return "00:00:00" }

func cPs(c *Ctx) int {
	args := c.Args[1:]
	todos, bsd, completo := false, false, false
	var campos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "aux" || a == "axu" || a == "-aux":
			todos, bsd = true, true
		case a == "-e" || a == "-A" || a == "ax":
			todos = true
		case a == "-ef":
			todos, completo = true, true
		case a == "-f":
			completo = true
		case a == "-o" || a == "-eo":
			if a == "-eo" {
				todos = true
			}
			if i+1 < len(args) {
				i++
				campos = append(campos, strings.Split(args[i], ",")...)
			}
		case strings.HasPrefix(a, "-o"):
			campos = append(campos, strings.Split(a[2:], ",")...)
		case a == "-u" || a == "-U":
			i++
		default:
			c.Errf("[emulador] opción no soportada: %s (se emulan aux, -e, -ef y -o)", a)
			return 1
		}
	}
	procs := c.Sh.Sis.Procesos()
	if !todos {
		var mios []*Proceso
		for _, p := range procs {
			if p.Usuario == c.Sh.Usuario && p.PID != 1 {
				mios = append(mios, p)
			}
		}
		procs = mios
	}
	shell := &Proceso{PID: 20, PPID: 0, Usuario: c.Sh.Usuario, Comando: "bash", Estado: "Ss", Inicio: c.Sh.Sis.Ahora()}
	propio := &Proceso{PID: 999, PPID: 20, Usuario: c.Sh.Usuario, Comando: strings.Join(c.Args, " "), Estado: "R+", Inicio: c.Sh.Sis.Ahora()}
	procs = append(procs, shell, propio)
	sort.SliceStable(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	var filas [][]string
	switch {
	case len(campos) > 0:
		cab := []string{}
		for _, f := range campos {
			nombre, titulo, conTitulo := strings.Cut(f, "=")
			if !conTitulo {
				titulo = map[string]string{"pid": "PID", "ppid": "PPID", "user": "USER", "stat": "STAT", "args": "COMMAND", "cmd": "CMD", "comm": "COMMAND"}[nombre]
			}
			cab = append(cab, titulo)
		}
		vacia := true
		for _, h := range cab {
			if h != "" {
				vacia = false
			}
		}
		if !vacia {
			filas = append(filas, cab)
		}
		for _, p := range procs {
			var f []string
			for _, campo := range campos {
				nombre, _, _ := strings.Cut(campo, "=")
				switch nombre {
				case "pid":
					f = append(f, strconv.Itoa(p.PID))
				case "ppid":
					f = append(f, strconv.Itoa(p.PPID))
				case "user":
					f = append(f, p.Usuario)
				case "stat":
					f = append(f, p.Estado)
				case "args", "cmd":
					f = append(f, p.Comando)
				case "comm":
					f = append(f, path.Base(strings.Fields(p.Comando)[0]))
				default:
					c.Errf("unknown user-defined format specifier \"%s\"", nombre)
					return 1
				}
			}
			filas = append(filas, f)
		}
	case bsd:
		filas = append(filas, []string{"USER", "PID", "%CPU", "%MEM", "VSZ", "RSS", "TTY", "STAT", "START", "TIME", "COMMAND"})
		for _, p := range procs {
			filas = append(filas, []string{p.Usuario, strconv.Itoa(p.PID), "0.0", "0.0", "2484", "1536", "?", p.Estado, p.Inicio.Format("15:04"), "0:00", p.Comando})
		}
	case completo:
		filas = append(filas, []string{"UID", "PID", "PPID", "C", "STIME", "TTY", "TIME", "CMD"})
		for _, p := range procs {
			filas = append(filas, []string{p.Usuario, strconv.Itoa(p.PID), strconv.Itoa(p.PPID), "0", p.Inicio.Format("15:04"), "?", "00:00:00", p.Comando})
		}
	default:
		filas = append(filas, []string{"PID", "TTY", "TIME", "CMD"})
		for _, p := range procs {
			filas = append(filas, []string{strconv.Itoa(p.PID), "pts/0", "00:00:00", path.Base(strings.Fields(p.Comando)[0])})
		}
	}
	imprimirTabla(c.Out, filas)
	return 0
}

func imprimirTabla(w io.Writer, filas [][]string) {
	if len(filas) == 0 {
		return
	}
	anchos := make([]int, len(filas[0]))
	for _, f := range filas {
		for i, x := range f {
			if i < len(anchos) && len(x) > anchos[i] {
				anchos[i] = len(x)
			}
		}
	}
	for _, f := range filas {
		var b strings.Builder
		for i, x := range f {
			if i == len(f)-1 {
				b.WriteString(x)
				break
			}
			if _, err := strconv.Atoi(x); err == nil || x == "PID" || x == "PPID" {
				fmt.Fprintf(&b, "%*s ", anchos[i], x)
			} else {
				fmt.Fprintf(&b, "%-*s ", anchos[i], x)
			}
		}
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
	}
}

var señales = []string{"HUP", "INT", "QUIT", "ILL", "TRAP", "ABRT", "BUS", "FPE", "KILL", "USR1", "SEGV", "USR2", "PIPE", "ALRM", "TERM"}

func cKill(c *Ctx) int {
	args := c.Args[1:]
	if len(args) > 0 && args[0] == "-l" {
		for i, s := range señales {
			fmt.Fprintf(c.Out, "%2d) SIG%s\n", i+1, s)
		}
		return 0
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if args[0] == "-s" && len(args) > 1 {
			args = args[1:]
		}
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(c.Err, "kill: usage: kill [-s sigspec | -n signum | -sigspec] pid | jobspec ... or kill -l [sigspec]")
		return 2
	}
	code := 0
	for _, a := range args {
		if strings.HasPrefix(a, "%") {
			n, _ := strconv.Atoi(a[1:])
			for _, p := range c.Sh.Sis.Procesos() {
				if p.Job == n {
					a = strconv.Itoa(p.PID)
				}
			}
		}
		pid, err := strconv.Atoi(a)
		if err != nil {
			fmt.Fprintf(c.Err, "bash: kill: %s: arguments must be process or job IDs\n", a)
			code = 1
			continue
		}
		if err := c.Sh.Sis.Matar(pid, c.Sh.Cred, c.Sh.Usuario); err != nil {
			fmt.Fprintf(c.Err, "bash: kill: %v\n", err)
			code = 1
		}
	}
	return code
}

func (c *Ctx) buscarProcs(args []string) ([]*Proceso, bool, bool) {
	o, ok := conOpciones(c, "u", nil, "flx")
	if !ok || len(o.pos) == 0 {
		if ok {
			fmt.Fprintf(c.Err, "%s: no matching criteria specified\n", c.Nombre())
		}
		return nil, false, false
	}
	pat := o.pos[0]
	var out []*Proceso
	for _, p := range c.Sh.Sis.Procesos() {
		objetivo := path.Base(strings.Fields(p.Comando)[0])
		if o.tiene('f') {
			objetivo = p.Comando
		}
		if u := o.valor('u', ""); u != "" && p.Usuario != u {
			continue
		}
		if (o.tiene('x') && objetivo == pat) || (!o.tiene('x') && strings.Contains(objetivo, pat)) {
			out = append(out, p)
		}
	}
	return out, o.tiene('l'), true
}

func cPgrep(c *Ctx) int {
	ps, largo, ok := c.buscarProcs(c.Args[1:])
	if !ok {
		return 2
	}
	for _, p := range ps {
		if largo {
			fmt.Fprintf(c.Out, "%d %s\n", p.PID, path.Base(strings.Fields(p.Comando)[0]))
		} else {
			fmt.Fprintln(c.Out, p.PID)
		}
	}
	if len(ps) == 0 {
		return 1
	}
	return 0
}

func cPkill(c *Ctx) int {
	args := c.Args[1:]
	if len(args) > 0 && strings.HasPrefix(args[0], "-") && len(args[0]) > 1 && args[0] != "-f" && args[0] != "-u" && args[0] != "-x" {
		c.Args = append(c.Args[:1], args[1:]...)
	}
	ps, _, ok := c.buscarProcs(c.Args[1:])
	if !ok {
		return 2
	}
	n := 0
	for _, p := range ps {
		if err := c.Sh.Sis.Matar(p.PID, c.Sh.Cred, c.Sh.Usuario); err == nil {
			n++
		} else {
			c.Errf("killing pid %d failed: Operation not permitted", p.PID)
		}
	}
	if n == 0 {
		return 1
	}
	return 0
}

func cTop(c *Ctx) int {
	lote := false
	for _, a := range c.Args[1:] {
		if a == "-b" || strings.HasPrefix(a, "-bn") {
			lote = true
		}
	}
	if !lote {
		c.Errf("[emulador] top interactivo no se emula; usa `top -b -n 1` o `ps aux`")
		return 1
	}
	procs := c.Sh.Sis.Procesos()
	fmt.Fprintf(c.Out, "top - %s up  0 min,  0 users,  load average: 0.00, 0.00, 0.00\nTasks: %3d total,   0 running, %3d sleeping,   0 stopped,   0 zombie\n\n",
		c.Sh.Sis.Ahora().Format("15:04:05"), len(procs), len(procs))
	filas := [][]string{{"PID", "USER", "S", "%CPU", "%MEM", "COMMAND"}}
	for _, p := range procs {
		filas = append(filas, []string{strconv.Itoa(p.PID), p.Usuario, p.Estado[:1], "0.0", "0.0", path.Base(strings.Fields(p.Comando)[0])})
	}
	imprimirTabla(c.Out, filas)
	return 0
}

func cSleep(c *Ctx) int {
	if len(c.Args) < 2 {
		c.Errf("missing operand")
		return 1
	}
	var total time.Duration
	for _, a := range c.Args[1:] {
		d, err := Duracion(a)
		if err != nil {
			c.Errf("%v", err)
			return 1
		}
		total += d
	}
	if total > time.Hour {
		c.Errf("[emulador] en primer plano se limita a 1 hora; usa & para dejarlo en segundo plano")
		total = time.Hour
	}
	if c.Sh.Sis.Avanzar != nil {
		c.Sh.Sis.Avanzar(total)
	}
	return 0
}

func cEnv(c *Ctx) int {
	if len(c.Args) > 1 {
		// env VAR=x orden
		i := 1
		var asig []string
		for i < len(c.Args) && strings.Contains(c.Args[i], "=") && !strings.HasPrefix(c.Args[i], "-") {
			asig = append(asig, c.Args[i])
			i++
		}
		if i < len(c.Args) {
			viejos := map[string]string{}
			for _, a := range asig {
				k, v, _ := strings.Cut(a, "=")
				viejos[k] = c.Sh.Var(k)
				c.Sh.setVar(k, v, true)
			}
			_ = c.Sh.Ejecutar(c.Args[i:], stdio{in: c.In, out: c.Out, err: c.Err}, false)
			for k, v := range viejos {
				c.Sh.setVar(k, v, true)
			}
			return c.Sh.ultimo
		}
		for _, a := range asig {
			fmt.Fprintln(c.Out, a)
		}
	}
	for _, kv := range c.Sh.Entorno() {
		fmt.Fprintln(c.Out, kv)
	}
	return 0
}

func cPrintenv(c *Ctx) int {
	if len(c.Args) == 1 {
		return cEnv(c)
	}
	code := 0
	for _, k := range c.Args[1:] {
		v := c.Sh.vars[k]
		if !v.Set || !v.Exported {
			code = 1
			continue
		}
		fmt.Fprintln(c.Out, v.Str)
	}
	return code
}

func cUname(c *Ctx) int {
	o, ok := conOpciones(c, "", nil, "asnrvmo")
	if !ok {
		return 1
	}
	if o.tiene('a') {
		fmt.Fprintf(c.Out, "Linux %s [emulador] x86_64 GNU/Linux\n", c.Sh.Sis.Hostname)
		return 0
	}
	var p []string
	if o.tiene('s') || len(o.cortas) == 0 {
		p = append(p, "Linux")
	}
	if o.tiene('n') {
		p = append(p, c.Sh.Sis.Hostname)
	}
	if o.tiene('r') {
		p = append(p, "[emulador]")
	}
	if o.tiene('m') {
		p = append(p, "x86_64")
	}
	if o.tiene('o') {
		p = append(p, "GNU/Linux")
	}
	fmt.Fprintln(c.Out, strings.Join(p, " "))
	return 0
}

func cHostname(c *Ctx) int {
	if len(c.Args) > 1 && (c.Args[1] == "-I" || c.Args[1] == "-i") {
		fmt.Fprintln(c.Out, c.Sh.Sis.IP()+" ")
		return 0
	}
	fmt.Fprintln(c.Out, c.Sh.Sis.Hostname)
	return 0
}

// IP es la dirección del taller en la red de Forja (la emulada; la real la asigna Docker).
func (s *Sistema) IP() string { return "172.30.0.2" }

func cDate(c *Ctx) int {
	t := c.Sh.Sis.Ahora().UTC()
	for _, a := range c.Args[1:] {
		if strings.HasPrefix(a, "+") {
			r := strings.NewReplacer("%Y", t.Format("2006"), "%m", t.Format("01"), "%d", t.Format("02"), "%H", t.Format("15"),
				"%M", t.Format("04"), "%S", t.Format("05"), "%F", t.Format("2006-01-02"), "%T", t.Format("15:04:05"),
				"%s", strconv.FormatInt(t.Unix(), 10), "%A", t.Format("Monday"), "%B", t.Format("January"), "%Z", "UTC", "%%", "%")
			fmt.Fprintln(c.Out, r.Replace(a[1:]))
			return 0
		}
	}
	fmt.Fprintln(c.Out, t.Format("Mon Jan _2 15:04:05 MST 2006"))
	return 0
}

func cWhich(c *Ctx) int {
	code := 0
	for _, a := range c.Args[1:] {
		if strings.HasPrefix(a, "-") {
			continue
		}
		t, ok := c.Sh.tipo(a)
		i := strings.LastIndex(t, " is /")
		if !ok || i < 0 {
			code = 1
			continue
		}
		fmt.Fprintln(c.Out, t[i+4:])
	}
	return code
}

func cBash(c *Ctx) int {
	args := c.Args[1:]
	login := false
	for len(args) > 0 && (args[0] == "-l" || args[0] == "--login" || args[0] == "-e" || args[0] == "-x" || args[0] == "-u" || args[0] == "-lc") {
		if args[0] == "-l" || args[0] == "--login" {
			login = true
		}
		if args[0] == "-lc" {
			login = true
			args[0] = "-c"
			break
		}
		args = args[1:]
	}
	if login && len(args) >= 2 && args[0] == "-c" {
		// Shell de login nuevo: entorno limpio y lectura de ~/.profile.
		sub := Nuevo(c.Sh.Sis, c.Sh.Usuario)
		sub.term = nil
		nombre, pos := argsC(c.Nombre(), args[2:])
		return sub.EjecutarScript(args[1], nombre, pos, c.Out, c.Err, c.In)
	}
	if len(args) == 0 {
		c.Errf("[emulador] ya estás en bash; para ejecutar un script: bash script.sh")
		return 1
	}
	if args[0] == "-c" {
		if len(args) < 2 {
			c.Errf("-c: option requires an argument")
			return 2
		}
		nombre, pos := argsC(c.Nombre(), args[2:])
		_ = c.Sh.correrScript(args[1], nombre, pos, stdio{in: c.In, out: c.Out, err: c.Err})
		return c.Sh.ultimo
	}
	data, err := c.Sh.FS.Leer(c.Sh.Cred, c.Abs(args[0]))
	if err != nil {
		fmt.Fprintf(c.Err, "%s: %s: %s\n", c.Nombre(), args[0], errArchivo(err))
		return 127
	}
	_ = c.Sh.correrScript(string(data), args[0], args[1:], stdio{in: c.In, out: c.Out, err: c.Err})
	return c.Sh.ultimo
}

func cNano(c *Ctx) int {
	if len(c.Args) != 2 {
		c.Errf("[emulador] uso: nano ARCHIVO")
		return 2
	}
	abs := c.Abs(c.Args[1])
	if i, err := c.Sh.FS.Stat(c.Sh.Cred, abs); err == nil && i.Dir {
		c.Errf("%s: Is a directory", c.Args[1])
		return 1
	}
	if _, err := c.Sh.FS.Stat(c.Sh.Cred, abs); err == nil {
		if _, err := c.Sh.FS.Leer(c.Sh.Cred, abs); err != nil {
			c.Errf("%s: %s", c.Args[1], errArchivo(err))
			return 1
		}
	}
	c.Sh.Editar = abs
	fmt.Fprintf(c.Out, "[emulador] abriendo el editor para %s\n", abs)
	return 0
}

func cMan(c *Ctx) int {
	c.Errf("[emulador] las páginas de manual no se incluyen; en el taller real usa `man %s` o `%s --help`", strings.Join(c.Args[1:], " "), strings.Join(c.Args[1:], " "))
	return 16
}

func cGetent(c *Ctx) int {
	args := c.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) < 1 {
		fmt.Fprintln(c.Err, "Usage: getent [OPTION...] database [key ...]")
		return 1
	}
	db, claves := args[0], args[1:]
	if len(claves) > 0 && claves[0] == "--" {
		claves = claves[1:]
	}
	var archivo string
	switch db {
	case "passwd":
		archivo = "/etc/passwd"
	case "group":
		archivo = "/etc/group"
	case "hosts":
		return c.getentHosts(claves)
	default:
		fmt.Fprintf(c.Err, "Unknown database: %s\n", db)
		return 1
	}
	data, _ := c.Sh.FS.Leer(vfs.Root, archivo)
	if len(claves) == 0 {
		c.Out.Write(data)
		return 0
	}
	code := 0
	for _, k := range claves {
		hallado := false
		for _, l := range lineas(string(data)) {
			f := strings.Split(l, ":")
			if len(f) > 2 && (f[0] == k || f[2] == k) {
				fmt.Fprintln(c.Out, l)
				hallado = true
				break
			}
		}
		if !hallado {
			code = 2
		}
	}
	return code
}

// getentHosts resuelve con /etc/hosts del taller y el DNS emulado de la red de Forja.
func (c *Ctx) getentHosts(claves []string) int {
	data, _ := c.Sh.FS.Leer(vfs.Root, "/etc/hosts")
	code := 0
	for _, k := range claves {
		hallado := false
		for _, l := range lineas(string(data)) {
			f := strings.Fields(strings.SplitN(l, "#", 2)[0])
			for _, n := range f[min(1, len(f)):] {
				if n == k {
					fmt.Fprintf(c.Out, "%-15s %s\n", f[0], strings.Join(f[1:], " "))
					hallado = true
					break
				}
			}
			if hallado {
				break
			}
		}
		if !hallado && c.Sh.Sis.DNS != nil {
			if ips := c.Sh.Sis.DNS(k); len(ips) > 0 {
				for _, ip := range ips {
					fmt.Fprintf(c.Out, "%-15s %s\n", ip, k)
				}
				hallado = true
			}
		}
		if !hallado {
			code = 2
		}
	}
	return code
}

func cNohup(c *Ctx) int {
	if len(c.Args) < 2 {
		c.Errf("missing operand")
		return 125
	}
	_ = c.Sh.Ejecutar(c.Args[1:], stdio{in: c.In, out: c.Out, err: c.Err}, c.Bg)
	return c.Sh.ultimo
}

// argsC reparte los argumentos de bash -c CÓDIGO [ARG0 [ARG1...]]: ARG0 es $0.
func argsC(def string, resto []string) (string, []string) {
	if len(resto) == 0 {
		return def, []string{}
	}
	return resto[0], resto[1:]
}
