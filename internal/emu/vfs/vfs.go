// Package vfs es el sistema de archivos virtual y acotado del emulador: árbol de directorios con
// modo, propietario y fecha, y comprobación de permisos al estilo Unix (propietario, grupo, otros;
// root lo puede todo). No toca el sistema real: se compila a WebAssembly.
package vfs

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/limits"
)

// Home es el directorio de trabajo del jugador (el mismo que en el taller real).
const Home = "/home/forja"

// UID/GID del jugador y de root (los mismos que crea la imagen del taller).
const (
	UIDJugador = 1000
	GIDJugador = 1000
)

// Errores con el texto de las coreutils en locale C (el taller real usa LANG=C.UTF-8).
var (
	ErrNoExiste   = errors.New("No such file or directory")
	ErrPermiso    = errors.New("Permission denied")
	ErrEsDir      = errors.New("Is a directory")
	ErrNoEsDir    = errors.New("Not a directory")
	ErrExiste     = errors.New("File exists")
	ErrNoVacio    = errors.New("Directory not empty")
	ErrLleno      = errors.New("No space left on device")
	ErrDemasiado  = errors.New("File too large")
	ErrInvalido   = errors.New("Invalid argument")
	ErrNoPermitid = errors.New("Operation not permitted")
)

// Cred son las credenciales de quien opera.
type Cred struct {
	UID, GID int
	Grupos   []int
}

// Root son las credenciales de root.
var Root = Cred{UID: 0, GID: 0}

// Jugador son las credenciales por defecto del jugador.
var Jugador = Cred{UID: UIDJugador, GID: GIDJugador, Grupos: []int{GIDJugador}}

func (c Cred) enGrupo(g int) bool {
	if c.GID == g {
		return true
	}
	for _, x := range c.Grupos {
		if x == g {
			return true
		}
	}
	return false
}

type nodo struct {
	dir   bool
	modo  uint32 // bits de permiso 0o7777
	uid   int
	gid   int
	mtime time.Time
	datos []byte
	hijos map[string]*nodo
}

// Info describe un archivo o directorio.
type Info struct {
	Nombre string
	Dir    bool
	Modo   uint32
	UID    int
	GID    int
	Tam    int
	MTime  time.Time
	Hijos  int
}

// FS es el sistema de archivos.
type FS struct {
	raiz  *nodo
	total int
	nodos int
	Ahora func() time.Time
	Umask uint32
}

const maxNodos = 20000

// New crea un FS con el esqueleto mínimo del taller (/home/forja, /tmp, /etc...).
func New() *FS {
	f := &FS{Ahora: func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }, Umask: 0o022}
	f.raiz = &nodo{dir: true, modo: 0o755, hijos: map[string]*nodo{}, mtime: f.Ahora()}
	for _, d := range []struct {
		p    string
		modo uint32
		uid  int
	}{
		{"/etc", 0o755, 0}, {"/home", 0o755, 0}, {Home, 0o750, UIDJugador}, {"/root", 0o700, 0},
		{"/tmp", 0o1777, 0}, {"/var", 0o755, 0}, {"/var/log", 0o755, 0}, {"/srv", 0o755, 0},
		{"/usr", 0o755, 0}, {"/usr/bin", 0o755, 0}, {"/usr/local", 0o755, 0}, {"/usr/local/bin", 0o755, 0},
		{"/opt", 0o755, 0},
	} {
		n := f.mkNodo(true, d.modo, d.uid, d.uid)
		_ = f.enlazar(d.p, n)
	}
	return f
}

func (f *FS) mkNodo(dir bool, modo uint32, uid, gid int) *nodo {
	n := &nodo{dir: dir, modo: modo, uid: uid, gid: gid, mtime: f.Ahora()}
	if dir {
		n.hijos = map[string]*nodo{}
	}
	return n
}

// enlazar coloca n en p sin comprobar permisos (esqueleto y semillas de escenario).
func (f *FS) enlazar(p string, n *nodo) error {
	dir, base := path.Split(Limpiar(p))
	padre, err := f.buscar(Root, path.Clean(dir))
	if err != nil {
		return err
	}
	if !padre.dir {
		return ErrNoEsDir
	}
	if _, ok := padre.hijos[base]; !ok {
		f.nodos++
	}
	padre.hijos[base] = n
	return nil
}

// Limpiar devuelve la ruta absoluta y limpia (las relativas se toman desde /).
func Limpiar(p string) string {
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

// Abs resuelve p contra cwd, con ~ como Home.
func Abs(cwd, p string) string {
	switch {
	case p == "~":
		return Home
	case strings.HasPrefix(p, "~/"):
		return path.Clean(Home + p[1:])
	case strings.HasPrefix(p, "/"):
		return path.Clean(p)
	}
	return path.Clean(cwd + "/" + p)
}

func (n *nodo) puede(c Cred, bit uint32) bool {
	if c.UID == 0 {
		if bit == 1 && !n.dir {
			return n.modo&0o111 != 0
		}
		return true
	}
	switch {
	case c.UID == n.uid:
		return n.modo&(bit<<6) != 0
	case c.enGrupo(n.gid):
		return n.modo&(bit<<3) != 0
	}
	return n.modo&bit != 0
}

// buscar recorre la ruta exigiendo permiso de paso (x) en cada directorio.
func (f *FS) buscar(c Cred, p string) (*nodo, error) {
	p = Limpiar(p)
	n := f.raiz
	if p == "/" {
		return n, nil
	}
	for _, part := range strings.Split(p[1:], "/") {
		if !n.dir {
			return nil, ErrNoEsDir
		}
		if !n.puede(c, 1) {
			return nil, ErrPermiso
		}
		h, ok := n.hijos[part]
		if !ok {
			return nil, ErrNoExiste
		}
		n = h
	}
	return n, nil
}

func (f *FS) padreDe(c Cred, p string) (*nodo, string, error) {
	p = Limpiar(p)
	if p == "/" {
		return nil, "", ErrExiste
	}
	dir, base := path.Split(p)
	padre, err := f.buscar(c, path.Clean(dir))
	if err != nil {
		return nil, "", err
	}
	if !padre.dir {
		return nil, "", ErrNoEsDir
	}
	return padre, base, nil
}

func info(nombre string, n *nodo) Info {
	return Info{Nombre: nombre, Dir: n.dir, Modo: n.modo, UID: n.uid, GID: n.gid, Tam: len(n.datos), MTime: n.mtime, Hijos: len(n.hijos)}
}

// Stat devuelve la información de p.
func (f *FS) Stat(c Cred, p string) (Info, error) {
	n, err := f.buscar(c, p)
	if err != nil {
		return Info{}, err
	}
	return info(path.Base(Limpiar(p)), n), nil
}

// Leer devuelve el contenido de un archivo.
func (f *FS) Leer(c Cred, p string) ([]byte, error) {
	n, err := f.buscar(c, p)
	if err != nil {
		return nil, err
	}
	if n.dir {
		return nil, ErrEsDir
	}
	if !n.puede(c, 4) {
		return nil, ErrPermiso
	}
	return append([]byte(nil), n.datos...), nil
}

// Escribir crea o reemplaza (o amplía, si anexar) un archivo.
func (f *FS) Escribir(c Cred, p string, data []byte, anexar bool) error {
	padre, base, err := f.padreDe(c, p)
	if err != nil {
		return err
	}
	n, ok := padre.hijos[base]
	if ok {
		if n.dir {
			return ErrEsDir
		}
		if !n.puede(c, 2) {
			return ErrPermiso
		}
	} else {
		if !padre.puede(c, 2) || !padre.puede(c, 1) {
			return ErrPermiso
		}
		if f.nodos >= maxNodos {
			return ErrLleno
		}
		n = f.mkNodo(false, 0o666&^f.Umask, c.UID, c.GID)
	}
	nuevo := data
	if anexar {
		nuevo = append(append([]byte(nil), n.datos...), data...)
	}
	if len(nuevo) > limits.MaxArchivoVirtual {
		return ErrDemasiado
	}
	total := f.total - len(n.datos) + len(nuevo)
	if total > limits.MaxFSVirtual {
		return ErrLleno
	}
	if !ok {
		padre.hijos[base] = n
		f.nodos++
		padre.mtime = f.Ahora()
	}
	n.datos = append([]byte(nil), nuevo...)
	n.mtime = f.Ahora()
	f.total = total
	return nil
}

// Tocar crea un archivo vacío o actualiza su fecha.
func (f *FS) Tocar(c Cred, p string) error {
	n, err := f.buscar(c, p)
	if err == nil {
		if c.UID != 0 && c.UID != n.uid && !n.puede(c, 2) {
			return ErrPermiso
		}
		n.mtime = f.Ahora()
		return nil
	}
	if !errors.Is(err, ErrNoExiste) {
		return err
	}
	return f.Escribir(c, p, nil, true)
}

// Mkdir crea un directorio (con padres, como mkdir -p).
func (f *FS) Mkdir(c Cred, p string, padres bool) error {
	p = Limpiar(p)
	if padres {
		acc := ""
		for _, part := range strings.Split(strings.TrimPrefix(p, "/"), "/") {
			acc += "/" + part
			n, err := f.buscar(c, acc)
			if err == nil {
				if !n.dir {
					return ErrNoEsDir
				}
				continue
			}
			if !errors.Is(err, ErrNoExiste) {
				return err
			}
			if err := f.Mkdir(c, acc, false); err != nil {
				return err
			}
		}
		return nil
	}
	padre, base, err := f.padreDe(c, p)
	if err != nil {
		return err
	}
	if _, ok := padre.hijos[base]; ok {
		return ErrExiste
	}
	if !padre.puede(c, 2) {
		return ErrPermiso
	}
	if f.nodos >= maxNodos {
		return ErrLleno
	}
	padre.hijos[base] = f.mkNodo(true, 0o777&^f.Umask, c.UID, c.GID)
	padre.mtime = f.Ahora()
	f.nodos++
	return nil
}

// Listar devuelve los nombres de un directorio, ordenados por bytes (LC_ALL=C).
func (f *FS) Listar(c Cred, p string) ([]Info, error) {
	n, err := f.buscar(c, p)
	if err != nil {
		return nil, err
	}
	if !n.dir {
		return []Info{info(path.Base(Limpiar(p)), n)}, nil
	}
	if !n.puede(c, 4) {
		return nil, ErrPermiso
	}
	out := make([]Info, 0, len(n.hijos))
	for k, h := range n.hijos {
		out = append(out, info(k, h))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out, nil
}

func (n *nodo) bytes() (int, int) {
	if !n.dir {
		return len(n.datos), 1
	}
	b, k := 0, 1
	for _, h := range n.hijos {
		x, y := h.bytes()
		b += x
		k += y
	}
	return b, k
}

// puedeQuitar aplica la regla del sticky bit (/tmp).
func puedeQuitar(c Cred, padre, n *nodo) bool {
	if !padre.puede(c, 2) {
		return false
	}
	if padre.modo&0o1000 != 0 && c.UID != 0 && c.UID != n.uid && c.UID != padre.uid {
		return false
	}
	return true
}

// Borrar elimina un archivo o, si recursivo, un árbol.
func (f *FS) Borrar(c Cred, p string, recursivo bool) error {
	padre, base, err := f.padreDe(c, p)
	if err != nil {
		return err
	}
	n, ok := padre.hijos[base]
	if !ok {
		return ErrNoExiste
	}
	if n.dir && !recursivo {
		return ErrEsDir
	}
	if n.dir {
		if err := f.vaciar(c, n); err != nil {
			return err
		}
	}
	if !puedeQuitar(c, padre, n) {
		return ErrPermiso
	}
	b, k := n.bytes()
	f.total -= b
	f.nodos -= k
	delete(padre.hijos, base)
	padre.mtime = f.Ahora()
	return nil
}

func (f *FS) vaciar(c Cred, n *nodo) error {
	if len(n.hijos) == 0 {
		return nil
	}
	if !n.puede(c, 2) || !n.puede(c, 1) {
		return ErrPermiso
	}
	for k, h := range n.hijos {
		if h.dir {
			if err := f.vaciar(c, h); err != nil {
				return err
			}
		}
		if !puedeQuitar(c, n, h) {
			return ErrPermiso
		}
		b, cnt := h.bytes()
		f.total -= b
		f.nodos -= cnt
		delete(n.hijos, k)
	}
	return nil
}

// Rmdir elimina un directorio vacío.
func (f *FS) Rmdir(c Cred, p string) error {
	padre, base, err := f.padreDe(c, p)
	if err != nil {
		return err
	}
	n, ok := padre.hijos[base]
	if !ok {
		return ErrNoExiste
	}
	if !n.dir {
		return ErrNoEsDir
	}
	if len(n.hijos) > 0 {
		return ErrNoVacio
	}
	if !puedeQuitar(c, padre, n) {
		return ErrPermiso
	}
	delete(padre.hijos, base)
	f.nodos--
	return nil
}

// Renombrar mueve src a dst (dst es la ruta final, no el directorio contenedor).
func (f *FS) Renombrar(c Cred, src, dst string) error {
	src, dst = Limpiar(src), Limpiar(dst)
	if dst == src {
		return nil
	}
	if strings.HasPrefix(dst+"/", src+"/") {
		return ErrInvalido
	}
	ps, bs, err := f.padreDe(c, src)
	if err != nil {
		return err
	}
	n, ok := ps.hijos[bs]
	if !ok {
		return ErrNoExiste
	}
	pd, bd, err := f.padreDe(c, dst)
	if err != nil {
		return err
	}
	if !puedeQuitar(c, ps, n) || !pd.puede(c, 2) {
		return ErrPermiso
	}
	if viejo, ok := pd.hijos[bd]; ok {
		if viejo.dir != n.dir {
			if viejo.dir {
				return ErrEsDir
			}
			return ErrNoEsDir
		}
		if viejo.dir && len(viejo.hijos) > 0 {
			return ErrNoVacio
		}
		b, k := viejo.bytes()
		f.total -= b
		f.nodos -= k
	}
	delete(ps.hijos, bs)
	pd.hijos[bd] = n
	ps.mtime, pd.mtime = f.Ahora(), f.Ahora()
	return nil
}

// Copiar copia src a dst (la ruta final). recursivo permite directorios.
func (f *FS) Copiar(c Cred, src, dst string, recursivo bool) error {
	n, err := f.buscar(c, src)
	if err != nil {
		return err
	}
	if strings.HasPrefix(Limpiar(dst)+"/", Limpiar(src)+"/") {
		return ErrInvalido
	}
	if !n.dir {
		data, err := f.Leer(c, src)
		if err != nil {
			return err
		}
		existia := true
		if _, err := f.buscar(c, dst); err != nil {
			existia = false
		}
		if err := f.Escribir(c, dst, data, false); err != nil {
			return err
		}
		if !existia {
			d, _ := f.buscar(c, dst)
			d.modo = n.modo &^ f.Umask & 0o777
		}
		return nil
	}
	if !recursivo {
		return ErrEsDir
	}
	if !n.puede(c, 4) {
		return ErrPermiso
	}
	if d, err := f.buscar(c, dst); err == nil {
		if !d.dir {
			return ErrNoEsDir
		}
	} else if err := f.Mkdir(c, dst, false); err != nil {
		return err
	}
	nombres := make([]string, 0, len(n.hijos))
	for k := range n.hijos {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)
	for _, k := range nombres {
		if err := f.Copiar(c, Limpiar(src)+"/"+k, Limpiar(dst)+"/"+k, true); err != nil {
			return err
		}
	}
	return nil
}

// Chmod cambia los bits de permiso (solo el propietario o root).
func (f *FS) Chmod(c Cred, p string, modo uint32) error {
	n, err := f.buscar(c, p)
	if err != nil {
		return err
	}
	if c.UID != 0 && c.UID != n.uid {
		return ErrNoPermitid
	}
	n.modo = modo & 0o7777
	return nil
}

// Chown cambia propietario y grupo (uid o gid -1 = sin cambio). Solo root cambia el propietario;
// el propietario puede cambiar el grupo a uno de los suyos.
func (f *FS) Chown(c Cred, p string, uid, gid int) error {
	n, err := f.buscar(c, p)
	if err != nil {
		return err
	}
	if c.UID != 0 {
		if uid != -1 && uid != n.uid {
			return ErrNoPermitid
		}
		if gid != -1 && (c.UID != n.uid || !c.enGrupo(gid)) {
			return ErrNoPermitid
		}
	}
	if uid != -1 {
		n.uid = uid
	}
	if gid != -1 {
		n.gid = gid
	}
	return nil
}

// Recorrer visita el árbol bajo p en orden (directorio antes que su contenido).
func (f *FS) Recorrer(c Cred, p string, fn func(ruta string, i Info) error) error {
	n, err := f.buscar(c, p)
	if err != nil {
		return err
	}
	return f.recorrer(c, Limpiar(p), n, fn)
}

func (f *FS) recorrer(c Cred, p string, n *nodo, fn func(string, Info) error) error {
	if err := fn(p, info(path.Base(p), n)); err != nil {
		return err
	}
	if !n.dir {
		return nil
	}
	if !n.puede(c, 4) || !n.puede(c, 1) {
		return fs.ErrPermission
	}
	nombres := make([]string, 0, len(n.hijos))
	for k := range n.hijos {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)
	for _, k := range nombres {
		hp := p + "/" + k
		if p == "/" {
			hp = "/" + k
		}
		if err := f.recorrer(c, hp, n.hijos[k], fn); err != nil {
			return err
		}
	}
	return nil
}

// Sembrar crea un archivo o directorio con propietario y modo dados, sin comprobar permisos
// (escenarios e imagen del taller). Crea los directorios padre que falten con 0755 de root.
func (f *FS) Sembrar(p string, dir bool, modo uint32, uid, gid int, data []byte) error {
	p = Limpiar(p)
	acc := ""
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for _, part := range parts[:len(parts)-1] {
		acc += "/" + part
		if _, err := f.buscar(Root, acc); errors.Is(err, ErrNoExiste) {
			if err := f.enlazar(acc, f.mkNodo(true, 0o755, 0, 0)); err != nil {
				return err
			}
		}
	}
	if viejo, err := f.buscar(Root, p); err == nil {
		b, k := viejo.bytes()
		f.total -= b
		f.nodos -= k
	}
	n := f.mkNodo(dir, modo, uid, gid)
	if !dir {
		if f.total+len(data) > limits.MaxFSVirtual {
			return ErrLleno
		}
		n.datos = append([]byte(nil), data...)
		f.total += len(data)
	}
	return f.enlazar(p, n)
}

// FormatoModo da la representación de ls -l ("drwxr-xr-x").
func FormatoModo(dir bool, m uint32) string {
	b := []byte("----------")
	if dir {
		b[0] = 'd'
	}
	const rwx = "rwx"
	for i := 0; i < 9; i++ {
		if m&(1<<(8-i)) != 0 {
			b[i+1] = rwx[i%3]
		}
	}
	if m&0o4000 != 0 {
		b[3] = sOrS(b[3])
	}
	if m&0o2000 != 0 {
		b[6] = sOrS(b[6])
	}
	if m&0o1000 != 0 {
		if b[9] == 'x' {
			b[9] = 't'
		} else {
			b[9] = 'T'
		}
	}
	return string(b)
}

func sOrS(c byte) byte {
	if c == 'x' {
		return 's'
	}
	return 'S'
}

// --- API sencilla para el editor de la web y kubectl -f (rutas dentro de Home, como el jugador) ---

// Resolver convierte una ruta del jugador en absoluta, sin salir de Home.
func Resolver(p string) (string, error) {
	if p == "" {
		return "", errors.New("ruta vacía")
	}
	if strings.ContainsRune(p, 0) {
		return "", errors.New("ruta inválida")
	}
	abs := Abs(Home, p)
	if abs != Home && !strings.HasPrefix(abs, Home+"/") {
		return "", fmt.Errorf("%s: el editor solo abre archivos dentro de %s", p, Home)
	}
	return abs, nil
}

// Write escribe como el jugador una ruta dentro de Home.
func (f *FS) Write(p string, data []byte) error {
	abs, err := Resolver(p)
	if err != nil {
		return err
	}
	if err := f.Escribir(Jugador, abs, data, false); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	return nil
}

// Read lee como el jugador una ruta (relativa a Home o absoluta).
func (f *FS) Read(p string) ([]byte, error) {
	b, err := f.Leer(Jugador, Abs(Home, p))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return b, nil
}
