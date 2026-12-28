package git

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/pattern"

	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

// abrir busca el repositorio que contiene dir (subiendo por los padres, como Git).
func abrir(c *shell.Ctx, dir string) (*Repo, error) {
	d := dir
	for {
		if i, err := c.Sh.FS.Stat(c.Sh.Cred, d+"/.git"); err == nil && i.Dir {
			return &Repo{c: c, Raiz: d, GitDir: d + "/.git"}, nil
		}
		if _, err := c.Sh.FS.Stat(c.Sh.Cred, d+"/HEAD"); err == nil {
			if _, err := c.Sh.FS.Stat(c.Sh.Cred, d+"/objects"); err == nil {
				return &Repo{c: c, GitDir: d, Bare: true}, nil
			}
		}
		if d == "/" {
			return nil, fmt.Errorf("not a git repository (or any of the parent directories): .git")
		}
		d = path.Dir(d)
	}
}

// --- Configuración (formato INI de Git, subconjunto) ---

type config struct {
	secciones []string
	valores   map[string][]string // "seccion.clave" o "seccion.sub.clave"
}

func leerConfig(data string) *config {
	cf := &config{valores: map[string][]string{}}
	sec := ""
	for _, l := range strings.Split(data, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, ";") {
			continue
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			x := strings.TrimSuffix(strings.TrimPrefix(l, "["), "]")
			nombre, sub, conSub := strings.Cut(x, " ")
			sec = strings.ToLower(nombre)
			if conSub {
				sec += "." + strings.Trim(sub, `"`)
			}
			cf.secciones = append(cf.secciones, sec)
			continue
		}
		k, v, _ := strings.Cut(l, "=")
		cf.valores[sec+"."+strings.ToLower(strings.TrimSpace(k))] = append(cf.valores[sec+"."+strings.ToLower(strings.TrimSpace(k))], strings.Trim(strings.TrimSpace(v), `"`))
	}
	return cf
}

func (cf *config) get(k string) string {
	v := cf.valores[k]
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

// escribirConfig serializa en el formato de git config (tabulador antes de cada clave).
func (cf *config) texto() string {
	por := map[string][]string{}
	var orden []string
	for k := range cf.valores {
		i := strings.LastIndex(k, ".")
		sec := k[:i]
		if _, ok := por[sec]; !ok {
			orden = append(orden, sec)
		}
		por[sec] = append(por[sec], k[i+1:])
	}
	pos := map[string]int{}
	for i, s := range cf.secciones {
		if _, ok := pos[s]; !ok {
			pos[s] = i
		}
	}
	sort.SliceStable(orden, func(i, j int) bool {
		pi, oki := pos[orden[i]]
		pj, okj := pos[orden[j]]
		if oki && okj {
			return pi < pj
		}
		return oki && !okj
	})
	var b strings.Builder
	for _, sec := range orden {
		nombre, sub, conSub := strings.Cut(sec, ".")
		if conSub {
			fmt.Fprintf(&b, "[%s \"%s\"]\n", nombre, sub)
		} else {
			fmt.Fprintf(&b, "[%s]\n", nombre)
		}
		claves := por[sec]
		sort.Strings(claves)
		for _, k := range claves {
			for _, v := range cf.valores[sec+"."+k] {
				fmt.Fprintf(&b, "\t%s = %s\n", k, v)
			}
		}
	}
	return b.String()
}

func (cf *config) set(k, v string) {
	sec := k[:strings.LastIndex(k, ".")]
	found := false
	for _, s := range cf.secciones {
		if s == sec {
			found = true
		}
	}
	if !found {
		cf.secciones = append(cf.secciones, sec)
	}
	cf.valores[k] = []string{v}
}

func (r *Repo) config() *config {
	data, _ := r.leer(r.g("config"))
	return leerConfig(string(data))
}

func (r *Repo) guardarConfig(cf *config) error { return r.escribir(r.g("config"), []byte(cf.texto())) }

func globalConfig(c *shell.Ctx) *config {
	data, _ := c.Sh.FS.Leer(c.Sh.Cred, c.Sh.Var("HOME")+"/.gitconfig")
	sys, _ := c.Sh.FS.Leer(vfs.Root, "/etc/gitconfig")
	return leerConfig(string(sys) + "\n" + string(data))
}

// valor busca una clave en el repositorio y después en la configuración global y del sistema.
func (r *Repo) valor(k string) string {
	if v := r.config().get(k); v != "" {
		return v
	}
	return globalConfig(r.c).get(k)
}

// --- Índice ---

func (r *Repo) indice() Plano {
	out := Plano{}
	data, err := r.leer(r.g("index"))
	if err != nil {
		return out
	}
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := strings.SplitN(l, " ", 4)
		if len(f) != 4 || strings.HasPrefix(l, "#") || len(f[2]) != 1 {
			continue
		}
		st := int(f[2][0] - '0')
		clave := f[3]
		if st != 0 {
			clave = fmt.Sprintf("%s\x00%d", f[3], st)
		}
		out[clave] = EntradaIndice{Modo: f[0], SHA: f[1], Stage: st}
	}
	return out
}

func (r *Repo) guardarIndice(p Plano) error {
	claves := make([]string, 0, len(p))
	for k := range p {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	var b strings.Builder
	b.WriteString("# índice de Forja (emulado): modo sha stage ruta\n")
	for _, k := range claves {
		e := p[k]
		ruta, _, _ := strings.Cut(k, "\x00")
		fmt.Fprintf(&b, "%s %s %d %s\n", e.Modo, e.SHA, e.Stage, ruta)
	}
	return r.escribir(r.g("index"), []byte(b.String()))
}

// sinConflictos devuelve solo las entradas de stage 0.
func soloNormales(p Plano) Plano {
	out := Plano{}
	for k, e := range p {
		if e.Stage == 0 {
			out[k] = e
		}
	}
	return out
}

func conflictos(p Plano) map[string]bool {
	out := map[string]bool{}
	for k, e := range p {
		if e.Stage != 0 {
			ruta, _, _ := strings.Cut(k, "\x00")
			out[ruta] = true
		}
	}
	return out
}

// --- Árbol de trabajo ---

// trabajo lee los archivos del árbol de trabajo (sin .git) como plano con su SHA de blob.
func (r *Repo) trabajo() (Plano, error) {
	out := Plano{}
	if r.Bare {
		return out, nil
	}
	err := r.fs().Recorrer(r.cred(), r.Raiz, func(p string, i vfs.Info) error {
		rel := strings.TrimPrefix(strings.TrimPrefix(p, r.Raiz), "/")
		if rel == ".git" || strings.HasPrefix(rel, ".git/") || i.Dir {
			return nil
		}
		data, err := r.fs().Leer(r.cred(), p)
		if err != nil {
			return nil
		}
		sha, _ := hashObjeto("blob", data)
		modo := "100644"
		if i.Modo&0o100 != 0 {
			modo = "100755"
		}
		out[rel] = EntradaIndice{Modo: modo, SHA: sha}
		return nil
	})
	return out, err
}

// --- .gitignore ---

type regla struct {
	re      *regexp.Regexp
	negada  bool
	soloDir bool
	base    string
}

func (r *Repo) reglas() []regla {
	var out []regla
	if r.Bare {
		return out
	}
	_ = r.fs().Recorrer(r.cred(), r.Raiz, func(p string, i vfs.Info) error {
		if i.Dir || path.Base(p) != ".gitignore" || strings.Contains(p, "/.git/") {
			return nil
		}
		dir := strings.TrimPrefix(strings.TrimPrefix(path.Dir(p), r.Raiz), "/")
		data, _ := r.fs().Leer(r.cred(), p)
		for _, l := range strings.Split(string(data), "\n") {
			l = strings.TrimRight(l, " \r")
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			rg := regla{base: dir}
			if strings.HasPrefix(l, "!") {
				rg.negada, l = true, l[1:]
			}
			if strings.HasSuffix(l, "/") {
				rg.soloDir, l = true, strings.TrimSuffix(l, "/")
			}
			anclada := strings.Contains(strings.TrimPrefix(l, "/"), "/") || strings.HasPrefix(l, "/")
			l = strings.TrimPrefix(l, "/")
			expr, err := pattern.Regexp(l, pattern.Filenames|pattern.EntireString)
			if err != nil {
				continue
			}
			if !anclada {
				expr = `^(?:.*/)?` + strings.TrimPrefix(expr, "^")
			}
			if re, err := regexp.Compile(expr); err == nil {
				rg.re = re
				out = append(out, rg)
			}
		}
		return nil
	})
	return out
}

// ignorado indica si rel (o alguno de sus directorios) coincide con las reglas.
func ignorado(reglas []regla, rel string) bool {
	partes := strings.Split(rel, "/")
	for i := range partes {
		prefijo := strings.Join(partes[:i+1], "/")
		esDir := i < len(partes)-1
		ign := false
		for _, rg := range reglas {
			x := prefijo
			if rg.base != "" {
				if !strings.HasPrefix(prefijo, rg.base+"/") {
					continue
				}
				x = strings.TrimPrefix(prefijo, rg.base+"/")
			}
			if rg.soloDir && !esDir {
				continue
			}
			if rg.re.MatchString(x) {
				ign = !rg.negada
			}
		}
		if ign {
			return true
		}
	}
	return false
}

// --- Checkout ---

// aplicarArbol hace que el árbol de trabajo y el índice coincidan con el plano destino,
// partiendo del plano origen (solo toca los archivos que cambian).
func (r *Repo) aplicarArbol(desde, hasta Plano) error {
	for p := range desde {
		if _, ok := hasta[p]; !ok {
			_ = r.fs().Borrar(r.cred(), r.Raiz+"/"+p, false)
			r.limpiarDirs(path.Dir(p))
		}
	}
	for p, e := range hasta {
		if d, ok := desde[p]; ok && d.SHA == e.SHA && d.Modo == e.Modo {
			continue
		}
		_, data, err := r.objeto(e.SHA)
		if err != nil {
			return err
		}
		abs := r.Raiz + "/" + p
		if err := r.escribir(abs, data); err != nil {
			return err
		}
		modo := uint32(0o644)
		if e.Modo == "100755" {
			modo = 0o755
		}
		_ = r.fs().Chmod(r.cred(), abs, modo&^r.fs().Umask)
	}
	return r.guardarIndice(hasta)
}

func (r *Repo) limpiarDirs(rel string) {
	for rel != "." && rel != "/" && rel != "" {
		if err := r.fs().Rmdir(r.cred(), r.Raiz+"/"+rel); err != nil {
			return
		}
		rel = path.Dir(rel)
	}
}

func (r *Repo) planoDe(commit string) (Plano, error) {
	p := Plano{}
	if commit == "" {
		return p, nil
	}
	c, err := r.leerCommit(commit)
	if err != nil {
		return nil, err
	}
	return p, r.aplanar(c.Arbol, "", p)
}
