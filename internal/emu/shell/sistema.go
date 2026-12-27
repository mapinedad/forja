package shell

import (
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Sistema es la máquina emulada (el "taller"): archivos, usuarios, procesos y órdenes.
type Sistema struct {
	FS       *vfs.FS
	Comandos map[string]Comando
	Hostname string
	Ahora    func() time.Time
	Avanzar  func(time.Duration)
	// Servicio decide si una orden lanzada con & queda viva (servidores) y qué puertos abre.
	Servicio func(args []string) (vivo bool, puertos []Puerto)
	// DNS resuelve nombres de la red emulada (servicios de la misión).
	DNS        func(nombre string) []string
	procs      []*Proceso
	sigPID     int
	sigJob     int
	instalados map[string]bool
	listas     bool
}

// Puerto es un socket en escucha.
type Puerto struct {
	Proto  string // tcp | udp
	Numero int
	Dir    string // dirección local, p. ej. 0.0.0.0
}

// Proceso es una entrada de la tabla de procesos.
type Proceso struct {
	PID     int
	PPID    int
	Usuario string
	Comando string
	Estado  string
	Inicio  time.Time
	Fin     time.Time // cero: no termina solo
	Job     int
	Puertos []Puerto
}

// Usuario es una entrada de /etc/passwd.
type Usuario struct {
	Nombre string
	UID    int
	GID    int
	Home   string
	Shell  string
}

// Grupo es una entrada de /etc/group.
type Grupo struct {
	Nombre   string
	GID      int
	Miembros []string
}

// NuevoSistema crea el taller emulado con el esqueleto de la imagen real (Debian, usuario forja
// con sudo sin contraseña). Ver images/taller/Dockerfile.
func NuevoSistema(f *vfs.FS, ahora func() time.Time, avanzar func(time.Duration)) *Sistema {
	s := &Sistema{FS: f, Comandos: map[string]Comando{}, Hostname: "taller", Ahora: ahora, Avanzar: avanzar, sigPID: 100}
	f.Ahora = ahora
	semilla := []struct {
		p    string
		modo uint32
		data string
	}{
		{"/etc/passwd", 0o644, "root:x:0:0:root:/root:/bin/bash\n" +
			"daemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin\n" +
			"bin:x:2:2:bin:/bin:/usr/sbin/nologin\n" +
			"sys:x:3:3:sys:/dev:/usr/sbin/nologin\n" +
			"www-data:x:33:33:www-data:/var/www:/usr/sbin/nologin\n" +
			"nobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\n" +
			"forja:x:1000:1000::/home/forja:/bin/bash\n"},
		{"/etc/group", 0o644, "root:x:0:\ndaemon:x:1:\nbin:x:2:\nsys:x:3:\nadm:x:4:\nsudo:x:27:forja\n" +
			"www-data:x:33:\nusers:x:100:\nnogroup:x:65534:\nforja:x:1000:\n"},
		{"/etc/hostname", 0o644, "taller\n"},
		{"/etc/hosts", 0o644, "127.0.0.1\tlocalhost\n::1\tlocalhost ip6-localhost ip6-loopback\n"},
		{"/etc/os-release", 0o644, "PRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\nNAME=\"Debian GNU/Linux\"\nVERSION_ID=\"13\"\nVERSION=\"13 (trixie)\"\nVERSION_CODENAME=trixie\nID=debian\n"},
		{"/etc/profile", 0o644, perfilSistema},
		{"/etc/gitconfig", 0o644, "[init]\n\tdefaultBranch = main\n"},
		{"/etc/skel/.profile", 0o644, perfilDebian},
		{"/etc/skel/.bashrc", 0o644, "# ~/.bashrc: executed by bash(1) for non-login shells.\n"},
		{"/etc/skel/.bash_logout", 0o644, "# ~/.bash_logout: executed by bash(1) when login shell exits.\n"},
		{"/home/forja/.profile", 0o644, perfilDebian},
		{"/home/forja/.bashrc", 0o644, "# ~/.bashrc del taller de Forja\n"},
	}
	for _, x := range semilla {
		uid := 0
		if strings.HasPrefix(x.p, vfs.Home) {
			uid = vfs.UIDJugador
		}
		_ = f.Sembrar(x.p, false, x.modo, uid, uid, []byte(x.data))
	}
	s.iniciarPaquetes()
	s.procs = []*Proceso{
		{PID: 1, Usuario: "root", Comando: "/sbin/docker-init -- sleep infinity", Estado: "Ss", Inicio: ahora()},
		{PID: 7, PPID: 1, Usuario: "root", Comando: "sleep infinity", Estado: "S", Inicio: ahora()},
	}
	return s
}

// perfilSistema reproduce la parte de /etc/profile de Debian (base-files) que fija el PATH.
const perfilSistema = `# /etc/profile: lo lee el shell de login (el de Debian, simplificado).
if [ "$(id -u)" -eq 0 ]; then
  PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
else
  PATH="/usr/local/bin:/usr/bin:/bin:/usr/local/games:/usr/games"
fi
export PATH
`

// perfilDebian reproduce la parte de /etc/skel/.profile de Debian que añade ~/bin al PATH.
const perfilDebian = `# ~/.profile: lo lee el shell de login (el de /etc/skel de Debian, simplificado).
if [ -n "$BASH_VERSION" ] && [ -f "$HOME/.bashrc" ]; then
    . "$HOME/.bashrc"
fi
if [ -d "$HOME/bin" ] ; then
    PATH="$HOME/bin:$PATH"
fi
if [ -d "$HOME/.local/bin" ] ; then
    PATH="$HOME/.local/bin:$PATH"
fi
`

// Usuarios lee /etc/passwd.
func (s *Sistema) Usuarios() []Usuario {
	data, _ := s.FS.Leer(vfs.Root, "/etc/passwd")
	var out []Usuario
	for _, l := range strings.Split(string(data), "\n") {
		f := strings.Split(l, ":")
		if len(f) < 7 {
			continue
		}
		uid, e1 := strconv.Atoi(f[2])
		gid, e2 := strconv.Atoi(f[3])
		if e1 != nil || e2 != nil {
			continue
		}
		out = append(out, Usuario{Nombre: f[0], UID: uid, GID: gid, Home: f[5], Shell: f[6]})
	}
	return out
}

// Grupos lee /etc/group.
func (s *Sistema) Grupos() []Grupo {
	data, _ := s.FS.Leer(vfs.Root, "/etc/group")
	var out []Grupo
	for _, l := range strings.Split(string(data), "\n") {
		f := strings.Split(l, ":")
		if len(f) < 4 {
			continue
		}
		gid, err := strconv.Atoi(f[2])
		if err != nil {
			continue
		}
		var m []string
		if f[3] != "" {
			m = strings.Split(f[3], ",")
		}
		out = append(out, Grupo{Nombre: f[0], GID: gid, Miembros: m})
	}
	return out
}

// Usuario busca por nombre o por UID numérico.
func (s *Sistema) Usuario(nombre string) (Usuario, bool) {
	for _, u := range s.Usuarios() {
		if u.Nombre == nombre || strconv.Itoa(u.UID) == nombre {
			return u, true
		}
	}
	return Usuario{}, false
}

// Grupo busca por nombre o GID numérico.
func (s *Sistema) Grupo(nombre string) (Grupo, bool) {
	for _, g := range s.Grupos() {
		if g.Nombre == nombre || strconv.Itoa(g.GID) == nombre {
			return g, true
		}
	}
	return Grupo{}, false
}

// NombreUID y NombreGID traducen identificadores a nombres (o el número si no existe).
func (s *Sistema) NombreUID(uid int) string {
	for _, u := range s.Usuarios() {
		if u.UID == uid {
			return u.Nombre
		}
	}
	return strconv.Itoa(uid)
}

func (s *Sistema) NombreGID(gid int) string {
	for _, g := range s.Grupos() {
		if g.GID == gid {
			return g.Nombre
		}
	}
	return strconv.Itoa(gid)
}

// GruposDe devuelve los grupos de un usuario (primario primero, luego los suplementarios por GID).
func (s *Sistema) GruposDe(u Usuario) []Grupo {
	var prim []Grupo
	var sup []Grupo
	for _, g := range s.Grupos() {
		if g.GID == u.GID {
			prim = append(prim, g)
			continue
		}
		for _, m := range g.Miembros {
			if m == u.Nombre {
				sup = append(sup, g)
			}
		}
	}
	return append(prim, sup...)
}

// Cred construye las credenciales de un usuario.
func (s *Sistema) Cred(u Usuario) vfs.Cred {
	c := vfs.Cred{UID: u.UID, GID: u.GID}
	for _, g := range s.GruposDe(u) {
		c.Grupos = append(c.Grupos, g.GID)
	}
	return c
}

// --- Procesos ---

func (s *Sistema) purgar() {
	now := s.Ahora()
	vivos := s.procs[:0]
	for _, p := range s.procs {
		if p.Fin.IsZero() || p.Fin.After(now) {
			vivos = append(vivos, p)
		}
	}
	s.procs = vivos
}

// Procesos devuelve la tabla de procesos vivos ordenada por PID.
func (s *Sistema) Procesos() []*Proceso {
	s.purgar()
	out := append([]*Proceso(nil), s.procs...)
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// Matar termina un proceso; devuelve un error con el texto de kill(1).
func (s *Sistema) Matar(pid int, c vfs.Cred, usuario string) error {
	s.purgar()
	for i, p := range s.procs {
		if p.PID != pid {
			continue
		}
		if c.UID != 0 && p.Usuario != usuario {
			return fmt.Errorf("(%d) - Operation not permitted", pid)
		}
		if p.PID == 1 {
			return nil // el init del contenedor ignora las señales por defecto
		}
		s.procs = append(s.procs[:i], s.procs[i+1:]...)
		return nil
	}
	return fmt.Errorf("(%d) - No such process", pid)
}

// NuevoProceso registra un proceso (máximo 256, como --pids-limit del taller real).
func (s *Sistema) NuevoProceso(usuario, comando string, dur time.Duration, job bool, puertos []Puerto) *Proceso {
	s.purgar()
	if len(s.procs) >= 256 {
		return nil
	}
	s.sigPID += 1 + int(s.Ahora().Unix()%3)
	p := &Proceso{PID: s.sigPID, PPID: 1, Usuario: usuario, Comando: comando, Estado: "S", Inicio: s.Ahora(), Puertos: puertos}
	if dur > 0 && dur < 1<<62 {
		p.Fin = s.Ahora().Add(dur)
	}
	if job {
		s.sigJob++
		p.Job = s.sigJob
	}
	s.procs = append(s.procs, p)
	return p
}

// Lanzar ejecuta una orden en segundo plano. sleep y los servicios quedan vivos; el resto se
// ejecuta en el acto (el emulador no tiene concurrencia real) y se informa como terminado.
func (s *Sistema) Lanzar(sh *Shell, args []string, io3 stdio) *Proceso {
	cmd := strings.Join(args, " ")
	if args[0] == "nohup" && len(args) > 1 {
		args = args[1:]
		cmd = strings.Join(args, " ")
	}
	if args[0] == "sleep" && len(args) == 2 {
		d, err := Duracion(args[1])
		if err == nil {
			return s.NuevoProceso(sh.Usuario, cmd, d, true, nil)
		}
	}
	if s.Servicio != nil {
		if vivo, puertos := s.Servicio(args); vivo {
			return s.NuevoProceso(sh.Usuario, cmd, 0, true, puertos)
		}
	}
	_ = sh.Ejecutar(args, io3, true)
	s.sigJob++
	s.sigPID += 2
	return &Proceso{PID: s.sigPID, Job: s.sigJob, Comando: cmd}
}

// Puertos devuelve los sockets en escucha de los procesos vivos.
func (s *Sistema) Puertos() []Puerto {
	var out []Puerto
	for _, p := range s.Procesos() {
		out = append(out, p.Puertos...)
	}
	return out
}

// --- Globbing ---

type entrada struct{ i vfs.Info }

func (e entrada) Name() string { return e.i.Nombre }
func (e entrada) IsDir() bool  { return e.i.Dir }
func (e entrada) Type() fs.FileMode {
	if e.i.Dir {
		return fs.ModeDir
	}
	return 0
}
func (e entrada) Info() (fs.FileInfo, error) { return info{e.i}, nil }

type info struct{ i vfs.Info }

func (f info) Name() string { return f.i.Nombre }
func (f info) Size() int64  { return int64(f.i.Tam) }
func (f info) Mode() fs.FileMode {
	m := fs.FileMode(f.i.Modo & 0o777)
	if f.i.Dir {
		m |= fs.ModeDir
	}
	return m
}
func (f info) ModTime() time.Time { return f.i.MTime }
func (f info) IsDir() bool        { return f.i.Dir }
func (f info) Sys() any           { return nil }

func (s *Shell) leerDir(p string) ([]fs.DirEntry, error) {
	l, err := s.FS.Listar(s.Cred, vfs.Abs(s.Cwd, p))
	if err != nil {
		return nil, err
	}
	out := make([]fs.DirEntry, len(l))
	for i, x := range l {
		out[i] = entrada{x}
	}
	return out, nil
}
