// Package git emula un subconjunto de Git sobre el sistema de archivos virtual. Los objetos se
// identifican con el mismo SHA-1 que calcula Git (blob, tree y commit), así que los árboles de
// un repositorio emulado coinciden byte a byte con los del taller real (se comprueba con golden).
// El almacenamiento en .git/ imita la estructura de Git, pero sin compresión zlib ni packfiles.
package git

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Repo es un repositorio abierto (de trabajo o desnudo).
type Repo struct {
	c      *shell.Ctx
	Raiz   string // carpeta de trabajo ("" si es desnudo)
	GitDir string // .git o el propio directorio desnudo
	Bare   bool
}

type entradaArbol struct {
	modo   string // 100644, 100755, 40000
	nombre string
	sha    string
}

// Commit es un commit decodificado.
type Commit struct {
	SHA       string
	Arbol     string
	Padres    []string
	Autor     string // "Nombre <email> 1767225600 +0000"
	Committer string
	Mensaje   string
}

func hashObjeto(tipo string, data []byte) (string, []byte) {
	full := append([]byte(fmt.Sprintf("%s %d\x00", tipo, len(data))), data...)
	h := sha1.Sum(full)
	return hex.EncodeToString(h[:]), full
}

func (r *Repo) fs() *vfs.FS       { return r.c.Sh.FS }
func (r *Repo) cred() vfs.Cred    { return r.c.Sh.Cred }
func (r *Repo) g(p string) string { return r.GitDir + "/" + p }

func (r *Repo) leer(p string) ([]byte, error) { return r.fs().Leer(r.cred(), p) }
func (r *Repo) escribir(p string, data []byte) error {
	if err := r.fs().Mkdir(r.cred(), path.Dir(p), true); err != nil {
		return err
	}
	return r.fs().Escribir(r.cred(), p, data, false)
}

// guardar escribe un objeto y devuelve su SHA.
func (r *Repo) guardar(tipo string, data []byte) (string, error) {
	sha, full := hashObjeto(tipo, data)
	p := r.g("objects/" + sha[:2] + "/" + sha[2:])
	if _, err := r.fs().Stat(r.cred(), p); err == nil {
		return sha, nil
	}
	return sha, r.escribir(p, full)
}

func (r *Repo) objeto(sha string) (string, []byte, error) {
	if len(sha) < 4 {
		return "", nil, fmt.Errorf("objeto inválido %q", sha)
	}
	full, err := r.leer(r.g("objects/" + sha[:2] + "/" + sha[2:]))
	if err != nil {
		return "", nil, fmt.Errorf("objeto %s no encontrado", sha)
	}
	i := bytes.IndexByte(full, 0)
	if i < 0 {
		return "", nil, fmt.Errorf("objeto %s corrupto", sha)
	}
	tipo, _, _ := strings.Cut(string(full[:i]), " ")
	return tipo, full[i+1:], nil
}

func (r *Repo) guardarArbol(es []entradaArbol) (string, error) {
	sort.Slice(es, func(i, j int) bool {
		a, b := es[i].nombre, es[j].nombre
		if es[i].modo == "40000" {
			a += "/"
		}
		if es[j].modo == "40000" {
			b += "/"
		}
		return a < b
	})
	var buf bytes.Buffer
	for _, e := range es {
		raw, _ := hex.DecodeString(e.sha)
		fmt.Fprintf(&buf, "%s %s\x00", e.modo, e.nombre)
		buf.Write(raw)
	}
	return r.guardar("tree", buf.Bytes())
}

func (r *Repo) leerArbol(sha string) ([]entradaArbol, error) {
	tipo, data, err := r.objeto(sha)
	if err != nil {
		return nil, err
	}
	if tipo != "tree" {
		return nil, fmt.Errorf("%s no es un árbol", sha)
	}
	var out []entradaArbol
	for len(data) > 0 {
		sp := bytes.IndexByte(data, ' ')
		nul := bytes.IndexByte(data, 0)
		if sp < 0 || nul < sp || nul+21 > len(data) {
			return nil, fmt.Errorf("árbol %s corrupto", sha)
		}
		out = append(out, entradaArbol{modo: string(data[:sp]), nombre: string(data[sp+1 : nul]), sha: hex.EncodeToString(data[nul+1 : nul+21])})
		data = data[nul+21:]
	}
	return out, nil
}

// Plano aplana un árbol en ruta → (modo, sha).
type Plano map[string]EntradaIndice

// EntradaIndice es una entrada del índice (stage 0 normal; 1, 2 y 3 en conflicto).
type EntradaIndice struct {
	Modo  string
	SHA   string
	Stage int
}

func (r *Repo) aplanar(sha, pref string, out Plano) error {
	if sha == "" {
		return nil
	}
	es, err := r.leerArbol(sha)
	if err != nil {
		return err
	}
	for _, e := range es {
		p := e.nombre
		if pref != "" {
			p = pref + "/" + e.nombre
		}
		if e.modo == "40000" {
			if err := r.aplanar(e.sha, p, out); err != nil {
				return err
			}
			continue
		}
		out[p] = EntradaIndice{Modo: e.modo, SHA: e.sha}
	}
	return nil
}

// arbolDe construye (y guarda) los árboles de un plano y devuelve el SHA raíz.
func (r *Repo) arbolDe(p Plano) (string, error) {
	type dir struct {
		archivos []entradaArbol
		subdirs  map[string]*dir
	}
	raiz := &dir{subdirs: map[string]*dir{}}
	for ruta, e := range p {
		if e.Stage != 0 {
			continue
		}
		partes := strings.Split(ruta, "/")
		d := raiz
		for _, x := range partes[:len(partes)-1] {
			s, ok := d.subdirs[x]
			if !ok {
				s = &dir{subdirs: map[string]*dir{}}
				d.subdirs[x] = s
			}
			d = s
		}
		d.archivos = append(d.archivos, entradaArbol{modo: e.Modo, nombre: partes[len(partes)-1], sha: e.SHA})
	}
	var escribir func(d *dir) (string, error)
	escribir = func(d *dir) (string, error) {
		es := append([]entradaArbol(nil), d.archivos...)
		for n, s := range d.subdirs {
			sha, err := escribir(s)
			if err != nil {
				return "", err
			}
			es = append(es, entradaArbol{modo: "40000", nombre: n, sha: sha})
		}
		return r.guardarArbol(es)
	}
	return escribir(raiz)
}

func (r *Repo) leerCommit(sha string) (*Commit, error) {
	tipo, data, err := r.objeto(sha)
	if err != nil {
		return nil, err
	}
	if tipo != "commit" {
		return nil, fmt.Errorf("%s no es un commit", sha)
	}
	cab, msg, _ := strings.Cut(string(data), "\n\n")
	c := &Commit{SHA: sha, Mensaje: msg}
	for _, l := range strings.Split(cab, "\n") {
		k, v, _ := strings.Cut(l, " ")
		switch k {
		case "tree":
			c.Arbol = v
		case "parent":
			c.Padres = append(c.Padres, v)
		case "author":
			c.Autor = v
		case "committer":
			c.Committer = v
		}
	}
	return c, nil
}

// firma devuelve "Nombre <email> SEGUNDOS +0000".
func firma(nombre, email string, t time.Time) string {
	return fmt.Sprintf("%s <%s> %d +0000", nombre, email, t.Unix())
}

func (r *Repo) guardarCommit(arbol string, padres []string, autor, committer, msg string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "tree %s\n", arbol)
	for _, p := range padres {
		fmt.Fprintf(&b, "parent %s\n", p)
	}
	fmt.Fprintf(&b, "author %s\ncommitter %s\n\n%s", autor, committer, msg)
	return r.guardar("commit", []byte(b.String()))
}

// --- Referencias ---

func (r *Repo) ref(nombre string) string {
	b, err := r.leer(r.g(nombre))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (r *Repo) setRef(nombre, sha string) error { return r.escribir(r.g(nombre), []byte(sha+"\n")) }

// Head devuelve (rama, sha). rama es "" si HEAD está separado.
func (r *Repo) Head() (string, string) {
	h := r.ref("HEAD")
	if ref, ok := strings.CutPrefix(h, "ref: "); ok {
		return strings.TrimPrefix(ref, "refs/heads/"), r.ref(ref)
	}
	return "", h
}

func (r *Repo) refs(prefijo string) map[string]string {
	out := map[string]string{}
	base := r.g(prefijo)
	_ = r.fs().Recorrer(r.cred(), base, func(p string, i vfs.Info) error {
		if !i.Dir {
			if b, err := r.leer(p); err == nil {
				out[strings.TrimPrefix(p, base+"/")] = strings.TrimSpace(string(b))
			}
		}
		return nil
	})
	return out
}

// resolver interpreta HEAD, ramas, remotas, SHA (abreviados) y sufijos ~N / ^.
func (r *Repo) resolver(rev string) (string, error) {
	base, sufijo := rev, ""
	if i := strings.IndexAny(rev, "~^"); i > 0 {
		base, sufijo = rev[:i], rev[i:]
	}
	var sha string
	switch {
	case base == "HEAD":
		_, sha = r.Head()
	case r.ref("refs/heads/"+base) != "":
		sha = r.ref("refs/heads/" + base)
	case r.ref("refs/remotes/"+base) != "":
		sha = r.ref("refs/remotes/" + base)
	case r.ref("refs/tags/"+base) != "":
		sha = r.ref("refs/tags/" + base)
	case base == "MERGE_HEAD" || base == "ORIG_HEAD":
		sha = r.ref(base)
	case len(base) >= 4 && esHex(base):
		dir := r.g("objects/" + base[:2])
		if l, err := r.fs().Listar(r.cred(), dir); err == nil {
			for _, x := range l {
				if strings.HasPrefix(base[:2]+x.Nombre, base) {
					sha = base[:2] + x.Nombre
				}
			}
		}
	}
	if sha == "" {
		return "", fmt.Errorf("ambiguous argument '%s': unknown revision or path not in the working tree.", rev)
	}
	for len(sufijo) > 0 {
		n := 1
		op := sufijo[0]
		j := 1
		for j < len(sufijo) && sufijo[j] >= '0' && sufijo[j] <= '9' {
			j++
		}
		if j > 1 {
			n, _ = strconv.Atoi(sufijo[1:j])
		}
		sufijo = sufijo[j:]
		for k := 0; k < n; k++ {
			c, err := r.leerCommit(sha)
			if err != nil || len(c.Padres) == 0 {
				return "", fmt.Errorf("ambiguous argument '%s': unknown revision or path not in the working tree.", rev)
			}
			sha = c.Padres[0]
			if op == '^' {
				break
			}
		}
	}
	return sha, nil
}

func esHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ancestros devuelve el conjunto de commits alcanzables desde sha (incluido).
func (r *Repo) ancestros(sha string) map[string]bool {
	vistos := map[string]bool{}
	pila := []string{sha}
	for len(pila) > 0 && len(vistos) < 100000 {
		x := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		if x == "" || vistos[x] {
			continue
		}
		vistos[x] = true
		if c, err := r.leerCommit(x); err == nil {
			pila = append(pila, c.Padres...)
		}
	}
	return vistos
}

// base devuelve un ancestro común "mejor" de a y b (el más cercano a b por BFS).
func (r *Repo) base(a, b string) string {
	anc := r.ancestros(a)
	cola := []string{b}
	vistos := map[string]bool{}
	for len(cola) > 0 {
		x := cola[0]
		cola = cola[1:]
		if vistos[x] {
			continue
		}
		vistos[x] = true
		if anc[x] {
			return x
		}
		if c, err := r.leerCommit(x); err == nil {
			cola = append(cola, c.Padres...)
		}
	}
	return ""
}

// historial devuelve los commits desde sha en orden topológico inverso por fecha (como git log).
func (r *Repo) historial(sha string, max int) []*Commit {
	var out []*Commit
	vistos := map[string]bool{}
	cola := []string{sha}
	for len(cola) > 0 && len(out) < max {
		// el más reciente primero
		sort.SliceStable(cola, func(i, j int) bool { return r.fecha(cola[i]) > r.fecha(cola[j]) })
		x := cola[0]
		cola = cola[1:]
		if x == "" || vistos[x] {
			continue
		}
		vistos[x] = true
		c, err := r.leerCommit(x)
		if err != nil {
			continue
		}
		out = append(out, c)
		cola = append(cola, c.Padres...)
	}
	return out
}

func (r *Repo) fecha(sha string) int64 {
	c, err := r.leerCommit(sha)
	if err != nil {
		return 0
	}
	f := strings.Fields(c.Committer)
	if len(f) < 2 {
		return 0
	}
	n, _ := strconv.ParseInt(f[len(f)-2], 10, 64)
	return n
}
