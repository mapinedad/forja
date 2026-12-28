package git

import (
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Registrar añade la orden git.
func Registrar(m map[string]shell.Comando) { m["git"] = cGit }

type sub func(c *shell.Ctx, dir string, args []string) int

var subs map[string]sub

func init() {
	subs = map[string]sub{
		"init": gInit, "config": gConfig, "add": gAdd, "rm": gRm, "commit": gCommit, "status": gStatus,
		"log": gLog, "diff": gDiff, "branch": gBranch, "switch": gSwitch, "checkout": gCheckout,
		"merge": gMerge, "remote": gRemote, "push": gPush, "fetch": gFetch, "pull": gPull, "clone": gClone,
		"rebase": gRebase, "restore": gRestore, "reset": gReset, "rev-parse": gRevParse,
		"symbolic-ref": gSymbolicRef, "for-each-ref": gForEachRef, "ls-files": gLsFiles, "show": gShow,
		"check-ignore": gCheckIgnore, "tag": gTag, "mv": gMv, "version": gVersion, "help": gHelp,
	}
}

func fatal(c *shell.Ctx, f string, a ...any) int {
	fmt.Fprintf(c.Err, "fatal: "+f+"\n", a...)
	return 128
}

func cGit(c *shell.Ctx) int {
	args := c.Args[1:]
	dir := c.Sh.Cwd
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch {
		case args[0] == "-C" && len(args) > 1:
			dir = vfs.Abs(dir, args[1])
			args = args[2:]
		case args[0] == "-c" && len(args) > 1:
			args = args[2:] // configuración puntual: no se emula
		case args[0] == "--version":
			args = []string{"version"}
		case args[0] == "--no-pager" || args[0] == "-P":
			args = args[1:]
		default:
			fmt.Fprintf(c.Err, "unknown option: %s\n", args[0])
			return 129
		}
	}
	if len(args) == 0 {
		return gHelp(c, dir, nil)
	}
	fn, ok := subs[args[0]]
	if !ok {
		fmt.Fprintf(c.Err, "git: '%s' is not a git command. See 'git --help'.\n[emulador] Forja emula un subconjunto de git (git help).\n", args[0])
		return 1
	}
	return fn(c, dir, args[1:])
}

func gVersion(c *shell.Ctx, _ string, _ []string) int {
	fmt.Fprintln(c.Out, "git version [emulador de Forja]")
	return 0
}

func gHelp(c *shell.Ctx, _ string, _ []string) int {
	fmt.Fprintln(c.Out, `usage: git [-C <path>] <command> [<args>]

[emulador] Órdenes emuladas: init config add rm mv commit status log diff show branch switch
checkout merge rebase restore reset tag remote clone fetch pull push ls-files check-ignore`)
	return 0
}

func repo(c *shell.Ctx, dir string) (*Repo, int) {
	r, err := abrir(c, dir)
	if err != nil {
		return nil, fatal(c, "%v", err)
	}
	return r, 0
}

func trabajoReq(c *shell.Ctx, r *Repo) int {
	if r.Bare {
		return fatal(c, "this operation must be run in a work tree")
	}
	return 0
}

// relativa convierte una ruta del usuario en ruta relativa a la raíz del repositorio.
func (r *Repo) relativa(dir, p string) (string, bool) {
	abs := vfs.Abs(dir, p)
	if abs == r.Raiz {
		return "", true
	}
	if !strings.HasPrefix(abs, r.Raiz+"/") {
		return "", false
	}
	return strings.TrimPrefix(abs, r.Raiz+"/"), true
}

func dentro(rel, filtro string) bool {
	return filtro == "" || rel == filtro || strings.HasPrefix(rel, filtro+"/")
}

// --- init / config ---

func gInit(c *shell.Ctx, dir string, args []string) int {
	bare, silencio := false, false
	rama := ""
	var destino string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--bare":
			bare = true
		case (a == "-b" || a == "--initial-branch") && i+1 < len(args):
			rama = args[i+1]
			i++
		case strings.HasPrefix(a, "--initial-branch="):
			rama = strings.TrimPrefix(a, "--initial-branch=")
		case a == "-q" || a == "--quiet":
			silencio = true
		default:
			destino = a
		}
	}
	d := dir
	if destino != "" {
		d = vfs.Abs(dir, destino)
	}
	if err := c.Sh.FS.Mkdir(c.Sh.Cred, d, true); err != nil {
		return fatal(c, "cannot mkdir %s: %v", destino, err)
	}
	r := &Repo{c: c, Raiz: d, GitDir: d + "/.git", Bare: bare}
	if bare {
		r.Raiz, r.GitDir = "", d
	}
	if rama == "" {
		rama = globalConfig(c).get("init.defaultbranch")
		if rama == "" {
			rama = "master"
		}
	}
	existia := r.ref("HEAD") != ""
	if !existia {
		for _, sub := range []string{"objects", "refs/heads", "refs/tags"} {
			if err := c.Sh.FS.Mkdir(c.Sh.Cred, r.g(sub), true); err != nil {
				return fatal(c, "%v", err)
			}
		}
		_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+rama+"\n"))
		cf := &config{valores: map[string][]string{}}
		cf.set("core.repositoryformatversion", "0")
		cf.set("core.filemode", "true")
		cf.set("core.bare", strconv.FormatBool(bare))
		_ = r.guardarConfig(cf)
	}
	verbo := "Initialized empty"
	if existia {
		verbo = "Reinitialized existing"
	}
	if !silencio {
		fmt.Fprintf(c.Out, "%s Git repository in %s/\n", verbo, r.GitDir)
	}
	return 0
}

func gConfig(c *shell.Ctx, dir string, args []string) int {
	global, lista, unset := false, false, false
	var pos []string
	for _, a := range args {
		switch a {
		case "--global":
			global = true
		case "--system":
			fmt.Fprintln(c.Err, "error: could not lock config file /etc/gitconfig: Permission denied")
			return 255
		case "--list", "-l":
			lista = true
		case "--unset":
			unset = true
		case "--get", "--local":
		default:
			pos = append(pos, a)
		}
	}
	var leer func() *config
	var guardar func(*config) error
	if global {
		p := c.Sh.Var("HOME") + "/.gitconfig"
		leer = func() *config { d, _ := c.Sh.FS.Leer(c.Sh.Cred, p); return leerConfig(string(d)) }
		guardar = func(cf *config) error { return c.Sh.FS.Escribir(c.Sh.Cred, p, []byte(cf.texto()), false) }
	} else {
		r, err := abrir(c, dir)
		if err != nil {
			if len(pos) == 1 && !lista {
				v := globalConfig(c).get(strings.ToLower(pos[0]))
				if v == "" {
					return 1
				}
				fmt.Fprintln(c.Out, v)
				return 0
			}
			return fatal(c, "not in a git directory")
		}
		leer = func() *config {
			if len(pos) == 1 && !unset {
				g := globalConfig(c)
				for k, v := range r.config().valores {
					g.valores[k] = v
				}
				return g
			}
			return r.config()
		}
		guardar = r.guardarConfig
	}
	cf := leer()
	switch {
	case lista:
		claves := make([]string, 0, len(cf.valores))
		for k := range cf.valores {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		for _, k := range claves {
			for _, v := range cf.valores[k] {
				fmt.Fprintf(c.Out, "%s=%s\n", k, v)
			}
		}
		return 0
	case unset && len(pos) == 1:
		delete(cf.valores, strings.ToLower(pos[0]))
		return b2c(guardar(cf) == nil)
	case len(pos) == 1:
		v := cf.get(strings.ToLower(pos[0]))
		if v == "" {
			return 1
		}
		fmt.Fprintln(c.Out, v)
		return 0
	case len(pos) == 2:
		if !strings.Contains(pos[0], ".") {
			fmt.Fprintf(c.Err, "error: key does not contain a section: %s\n", pos[0])
			return 2
		}
		cf.set(strings.ToLower(pos[0]), pos[1])
		if err := guardar(cf); err != nil {
			fmt.Fprintf(c.Err, "error: %v\n", err)
			return 4
		}
		return 0
	}
	fmt.Fprintln(c.Err, "usage: git config [<options>]")
	return 129
}

func b2c(ok bool) int {
	if ok {
		return 0
	}
	return 1
}

// --- add / rm / mv ---

func gAdd(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if code := trabajoReq(c, r); code != 0 {
		return code
	}
	todo := false
	var rutas []string
	for _, a := range args {
		switch a {
		case "-A", "--all":
			todo = true
		case "-v", "--verbose", "-f", "--force":
		default:
			rutas = append(rutas, a)
		}
	}
	if len(rutas) == 0 && !todo {
		fmt.Fprintln(c.Err, "Nothing specified, nothing added.\nhint: Maybe you wanted to say 'git add .'?")
		return 0
	}
	idx := r.indice()
	wt, _ := r.trabajo()
	reglas := r.reglas()
	filtros := []string{}
	if todo {
		filtros = append(filtros, "")
	}
	for _, p := range rutas {
		rel, ok := r.relativa(dir, p)
		if !ok {
			return fatal(c, "%s: '%s' is outside repository at '%s'", p, p, r.Raiz)
		}
		existe := false
		for w := range wt {
			if dentro(w, rel) {
				existe = true
			}
		}
		for k := range idx {
			kr, _, _ := strings.Cut(k, "\x00")
			if dentro(kr, rel) {
				existe = true
			}
		}
		if !existe {
			return fatal(c, "pathspec '%s' did not match any files", p)
		}
		if rel != "" && ignorado(reglas, rel) {
			if _, seguido := idx[rel]; !seguido {
				fmt.Fprintf(c.Err, "The following paths are ignored by one of your .gitignore files:\n%s\nhint: Use -f if you really want to add them.\n", p)
				return 1
			}
		}
		filtros = append(filtros, rel)
	}
	for _, f := range filtros {
		for w, e := range wt {
			if !dentro(w, f) {
				continue
			}
			if _, seguido := idx[w]; !seguido && ignorado(reglas, w) {
				continue
			}
			data, _ := c.Sh.FS.Leer(c.Sh.Cred, r.Raiz+"/"+w)
			if _, err := r.guardar("blob", data); err != nil {
				return fatal(c, "%v", err)
			}
			for st := 1; st <= 3; st++ {
				delete(idx, fmt.Sprintf("%s\x00%d", w, st))
			}
			idx[w] = e
		}
		for k, e := range idx {
			kr, _, _ := strings.Cut(k, "\x00")
			if _, ok := wt[kr]; !ok && dentro(kr, f) && e.Stage == 0 {
				delete(idx, k)
			}
		}
	}
	if err := r.guardarIndice(idx); err != nil {
		return fatal(c, "%v", err)
	}
	return 0
}

func gRm(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	cached, rec := false, false
	var rutas []string
	for _, a := range args {
		switch a {
		case "--cached":
			cached = true
		case "-r":
			rec = true
		case "-f", "-q", "--":
		default:
			rutas = append(rutas, a)
		}
	}
	idx := r.indice()
	for _, p := range rutas {
		rel, _ := r.relativa(dir, p)
		hallado := false
		for k := range idx {
			if k == rel || (rec && dentro(k, rel)) {
				hallado = true
				delete(idx, k)
				if !cached {
					_ = c.Sh.FS.Borrar(c.Sh.Cred, r.Raiz+"/"+k, false)
				}
				fmt.Fprintf(c.Out, "rm '%s'\n", k)
			}
		}
		if !hallado {
			if !rec {
				for k := range idx {
					if dentro(k, rel) {
						return fatal(c, "not removing '%s' recursively without -r", p)
					}
				}
			}
			return fatal(c, "pathspec '%s' did not match any files", p)
		}
	}
	if err := r.guardarIndice(idx); err != nil {
		return fatal(c, "%v", err)
	}
	return 0
}

func gMv(c *shell.Ctx, dir string, args []string) int {
	if len(args) != 2 {
		fmt.Fprintln(c.Err, "usage: git mv <source> <destination>")
		return 129
	}
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	src, _ := r.relativa(dir, args[0])
	dst, _ := r.relativa(dir, args[1])
	idx := r.indice()
	e, ok := idx[src]
	if !ok {
		return fatal(c, "not under version control, source=%s, destination=%s", src, dst)
	}
	if i, err := c.Sh.FS.Stat(c.Sh.Cred, r.Raiz+"/"+dst); err == nil && i.Dir {
		dst = strings.TrimPrefix(dst+"/"+path.Base(src), "/")
	}
	if err := c.Sh.FS.Renombrar(c.Sh.Cred, r.Raiz+"/"+src, r.Raiz+"/"+dst); err != nil {
		return fatal(c, "renaming '%s' failed: %v", src, err)
	}
	delete(idx, src)
	idx[dst] = e
	return b2c(r.guardarIndice(idx) == nil)
}

// --- commit ---

func fechaEnv(c *shell.Ctx, nombre string) time.Time {
	v := c.Sh.Var(nombre)
	if v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
		if s, ok := strings.CutPrefix(strings.Fields(v + " ")[0], "@"); ok {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return time.Unix(n, 0).UTC()
			}
		}
	}
	return c.Sh.Sis.Ahora()
}

func (r *Repo) identidad() (autor, committer string, err error) {
	c := r.c
	nombre := firstNo(c.Sh.Var("GIT_AUTHOR_NAME"), r.valor("user.name"))
	email := firstNo(c.Sh.Var("GIT_AUTHOR_EMAIL"), r.valor("user.email"))
	cn := firstNo(c.Sh.Var("GIT_COMMITTER_NAME"), nombre)
	ce := firstNo(c.Sh.Var("GIT_COMMITTER_EMAIL"), email)
	if nombre == "" || email == "" {
		return "", "", fmt.Errorf(`Author identity unknown

*** Please tell me who you are.

Run

  git config --global user.email "you@example.com"
  git config --global user.name "Your Name"

to set your account's default identity.
Omit --global to set the identity only in this repository.
`)
	}
	return firma(nombre, email, fechaEnv(c, "GIT_AUTHOR_DATE")), firma(cn, ce, fechaEnv(c, "GIT_COMMITTER_DATE")), nil
}

func firstNo(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func gCommit(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	var msgs []string
	todo, vacio, enmendar, silencio := false, false, false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "-m" || a == "--message") && i+1 < len(args):
			msgs = append(msgs, args[i+1])
			i++
		case strings.HasPrefix(a, "-m") && len(a) > 2:
			msgs = append(msgs, a[2:])
		case strings.HasPrefix(a, "--message="):
			msgs = append(msgs, strings.TrimPrefix(a, "--message="))
		case a == "-a" || a == "--all":
			todo = true
		case a == "-am" && i+1 < len(args):
			todo = true
			msgs = append(msgs, args[i+1])
			i++
		case a == "--allow-empty":
			vacio = true
		case a == "--amend":
			enmendar = true
		case a == "-q" || a == "--quiet":
			silencio = true
		case a == "--no-edit":
		default:
			fmt.Fprintf(c.Err, "error: [emulador] opción no soportada: %s\n", a)
			return 129
		}
	}
	idx := r.indice()
	if cf := conflictos(idx); len(cf) > 0 {
		fmt.Fprintln(c.Err, "error: Committing is not possible because you have unmerged files.\nhint: Fix them up in the work tree, and then use 'git add/rm <file>'\nhint: as appropriate to mark resolution and make a commit.\nfatal: Exiting because of an unresolved conflict.")
		return 128
	}
	if todo {
		wt, _ := r.trabajo()
		for k := range idx {
			if w, ok := wt[k]; ok {
				data, _ := c.Sh.FS.Leer(c.Sh.Cred, r.Raiz+"/"+k)
				_, _ = r.guardar("blob", data)
				idx[k] = w
			} else {
				delete(idx, k)
			}
		}
	}
	rama, head := r.Head()
	if len(msgs) == 0 {
		if merge := r.ref("MERGE_MSG"); merge != "" {
			msgs = []string{merge}
		} else if enmendar && head != "" {
			hc, _ := r.leerCommit(head)
			msgs = []string{strings.TrimSuffix(hc.Mensaje, "\n")}
		} else {
			fmt.Fprintln(c.Err, "Aborting commit due to empty commit message.\n[emulador] usa git commit -m \"mensaje\" (el editor no se abre).")
			return 1
		}
	}
	autor, committer, err := r.identidad()
	if err != nil {
		fmt.Fprint(c.Err, err.Error())
		return fatal(c, "unable to auto-detect email address (got '%s@%s.(none)')", c.Sh.Usuario, c.Sh.Sis.Hostname)
	}
	arbol, err := r.arbolDe(idx)
	if err != nil {
		return fatal(c, "%v", err)
	}
	var padres []string
	if head != "" {
		padres = []string{head}
	}
	if enmendar && head != "" {
		hc, _ := r.leerCommit(head)
		padres = hc.Padres
	}
	if mh := r.ref("MERGE_HEAD"); mh != "" {
		padres = append(padres, mh)
	}
	if head != "" && !vacio && !enmendar && len(padres) == 1 {
		hc, _ := r.leerCommit(head)
		if hc.Arbol == arbol {
			r.imprimirEstado(c, false)
			return 1
		}
	}
	if head == "" && len(idx) == 0 && !vacio {
		fmt.Fprintf(c.Out, "On branch %s\n\nInitial commit\n\nnothing to commit (create/copy files and use \"git add\" to track)\n", rama)
		return 1
	}
	msg := strings.Join(msgs, "\n\n")
	if !strings.HasSuffix(msg, "\n") {
		msg += "\n"
	}
	sha, err := r.guardarCommit(arbol, padres, autor, committer, msg)
	if err != nil {
		return fatal(c, "%v", err)
	}
	if rama != "" {
		_ = r.setRef("refs/heads/"+rama, sha)
	} else {
		_ = r.escribir(r.g("HEAD"), []byte(sha+"\n"))
	}
	if err := r.guardarIndice(idx); err != nil {
		return fatal(c, "%v", err)
	}
	_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("MERGE_HEAD"), false)
	_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("MERGE_MSG"), false)
	raiz := ""
	if head == "" {
		raiz = " (root-commit)"
	}
	etiqueta := rama
	if etiqueta == "" {
		etiqueta = "detached HEAD"
	}
	primera, _, _ := strings.Cut(msg, "\n")
	if !silencio {
		fmt.Fprintf(c.Out, "[%s%s %s] %s\n", etiqueta, raiz, sha[:7], primera)
	}
	return 0
}

// --- status ---

type estado struct {
	preparados  map[string]string // A, M, D
	modificados map[string]string // M, D
	sinSeguir   []string
	ignorados   []string
	conflictos  map[string]bool
}

func (r *Repo) calcularEstado() (*estado, error) {
	_, head := r.Head()
	hp, err := r.planoDe(head)
	if err != nil {
		return nil, err
	}
	idx := r.indice()
	normales := soloNormales(idx)
	wt, err := r.trabajo()
	if err != nil {
		return nil, err
	}
	e := &estado{preparados: map[string]string{}, modificados: map[string]string{}, conflictos: conflictos(idx)}
	for p, x := range normales {
		h, ok := hp[p]
		switch {
		case !ok:
			e.preparados[p] = "A"
		case h.SHA != x.SHA || h.Modo != x.Modo:
			e.preparados[p] = "M"
		}
	}
	for p := range hp {
		if _, ok := normales[p]; !ok && !e.conflictos[p] {
			e.preparados[p] = "D"
		}
	}
	for p, x := range normales {
		w, ok := wt[p]
		switch {
		case !ok:
			e.modificados[p] = "D"
		case w.SHA != x.SHA || w.Modo != x.Modo:
			e.modificados[p] = "M"
		}
	}
	reglas := r.reglas()
	for p := range wt {
		if _, ok := normales[p]; ok || e.conflictos[p] {
			continue
		}
		if ignorado(reglas, p) {
			e.ignorados = append(e.ignorados, p)
		} else {
			e.sinSeguir = append(e.sinSeguir, p)
		}
	}
	sort.Strings(e.sinSeguir)
	sort.Strings(e.ignorados)
	return e, nil
}

func ordenadas(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func gStatus(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if code := trabajoReq(c, r); code != 0 {
		return code
	}
	porcelana, corto, ignorados := false, false, false
	for _, a := range args {
		switch {
		case a == "--porcelain" || a == "--porcelain=v1":
			porcelana = true
		case a == "-s" || a == "--short":
			corto = true
		case a == "--ignored":
			ignorados = true
		case strings.HasPrefix(a, "--untracked-files") || a == "-uall" || a == "-b":
		default:
			fmt.Fprintf(c.Err, "error: [emulador] opción no soportada: %s\n", a)
			return 129
		}
	}
	if porcelana || corto {
		e, err := r.calcularEstado()
		if err != nil {
			return fatal(c, "%v", err)
		}
		todas := map[string]bool{}
		for p := range e.preparados {
			todas[p] = true
		}
		for p := range e.modificados {
			todas[p] = true
		}
		for p := range e.conflictos {
			todas[p] = true
		}
		lista := make([]string, 0, len(todas))
		for p := range todas {
			lista = append(lista, p)
		}
		sort.Strings(lista)
		for _, p := range lista {
			if e.conflictos[p] {
				fmt.Fprintf(c.Out, "UU %s\n", p)
				continue
			}
			x, y := e.preparados[p], e.modificados[p]
			if x == "" {
				x = " "
			}
			if y == "" {
				y = " "
			}
			fmt.Fprintf(c.Out, "%s%s %s\n", x, y, p)
		}
		for _, p := range e.sinSeguir {
			fmt.Fprintf(c.Out, "?? %s\n", p)
		}
		if ignorados {
			for _, p := range e.ignorados {
				fmt.Fprintf(c.Out, "!! %s\n", p)
			}
		}
		return 0
	}
	r.imprimirEstado(c, true)
	return 0
}

func (r *Repo) imprimirEstado(c *shell.Ctx, completo bool) {
	rama, head := r.Head()
	if rama != "" {
		fmt.Fprintf(c.Out, "On branch %s\n", rama)
	} else {
		fmt.Fprintf(c.Out, "HEAD detached at %s\n", head[:min(7, len(head))])
	}
	if r.ref("MERGE_HEAD") != "" {
		fmt.Fprintln(c.Out, "You have unmerged paths.\n  (fix conflicts and run \"git commit\")\n  (use \"git merge --abort\" to abort the merge)")
	}
	if head == "" {
		fmt.Fprintln(c.Out, "\nNo commits yet")
	}
	e, err := r.calcularEstado()
	if err != nil {
		return
	}
	nombres := map[string]string{"A": "new file:   ", "M": "modified:   ", "D": "deleted:    "}
	if len(e.preparados) > 0 {
		fmt.Fprintln(c.Out, "\nChanges to be committed:\n  (use \"git restore --staged <file>...\" to unstage)")
		for _, p := range ordenadas(e.preparados) {
			fmt.Fprintf(c.Out, "\t%s%s\n", nombres[e.preparados[p]], p)
		}
	}
	if len(e.conflictos) > 0 {
		fmt.Fprintln(c.Out, "\nUnmerged paths:\n  (use \"git add <file>...\" to mark resolution)")
		var cs []string
		for p := range e.conflictos {
			cs = append(cs, p)
		}
		sort.Strings(cs)
		for _, p := range cs {
			fmt.Fprintf(c.Out, "\tboth modified:   %s\n", p)
		}
	}
	if len(e.modificados) > 0 {
		fmt.Fprintln(c.Out, "\nChanges not staged for commit:\n  (use \"git add <file>...\" to update what will be committed)\n  (use \"git restore <file>...\" to discard changes in working directory)")
		for _, p := range ordenadas(e.modificados) {
			fmt.Fprintf(c.Out, "\t%s%s\n", nombres[e.modificados[p]], p)
		}
	}
	if len(e.sinSeguir) > 0 {
		fmt.Fprintln(c.Out, "\nUntracked files:\n  (use \"git add <file>...\" to include in what will be committed)")
		for _, p := range e.sinSeguir {
			fmt.Fprintf(c.Out, "\t%s\n", p)
		}
	}
	if len(e.preparados)+len(e.modificados)+len(e.sinSeguir)+len(e.conflictos) == 0 {
		if head == "" {
			fmt.Fprintln(c.Out, "\nnothing to commit (create/copy files and use \"git add\" to track)")
		} else {
			fmt.Fprintln(c.Out, "nothing to commit, working tree clean")
		}
	} else if len(e.preparados) == 0 && completo {
		fmt.Fprintln(c.Out, "\nno changes added to commit (use \"git add\" and/or \"git commit -a\")")
	}
}

// --- log / show / diff ---

func gLog(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	oneline, formato, max, rev := false, "", 1<<30, "HEAD"
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--oneline":
			oneline = true
		case strings.HasPrefix(a, "--format=") || strings.HasPrefix(a, "--pretty=format:") || strings.HasPrefix(a, "--pretty=tformat:"):
			formato = a[strings.Index(a, "=")+1:]
			formato = strings.TrimPrefix(strings.TrimPrefix(formato, "format:"), "tformat:")
		case a == "-n" && i+1 < len(args):
			max, _ = strconv.Atoi(args[i+1])
			i++
		case strings.HasPrefix(a, "-n") && len(a) > 2:
			max, _ = strconv.Atoi(a[2:])
		case strings.HasPrefix(a, "--max-count="):
			max, _ = strconv.Atoi(strings.TrimPrefix(a, "--max-count="))
		case len(a) > 1 && a[0] == '-' && a[1] >= '0' && a[1] <= '9':
			max, _ = strconv.Atoi(a[1:])
		case a == "--graph" || a == "--decorate" || a == "--all" || a == "--no-decorate" || a == "-z":
		case !strings.HasPrefix(a, "-"):
			rev = a
		default:
			fmt.Fprintf(c.Err, "error: [emulador] opción no soportada: %s\n", a)
			return 129
		}
	}
	rama, head := r.Head()
	sha := head
	if rev != "HEAD" {
		var err error
		if sha, err = r.resolver(rev); err != nil {
			return fatal(c, "%v", err)
		}
	}
	if sha == "" {
		return fatal(c, "your current branch '%s' does not have any commits yet", rama)
	}
	for _, cm := range r.historial(sha, max) {
		primera, _, _ := strings.Cut(cm.Mensaje, "\n")
		switch {
		case formato != "":
			fmt.Fprintln(c.Out, formatear(formato, cm))
		case oneline:
			fmt.Fprintf(c.Out, "%s %s\n", cm.SHA[:7], primera)
		default:
			fmt.Fprintf(c.Out, "commit %s\n", cm.SHA)
			if len(cm.Padres) > 1 {
				fmt.Fprintf(c.Out, "Merge: %s %s\n", cm.Padres[0][:7], cm.Padres[1][:7])
			}
			nombre, cuando := partirFirma(cm.Autor)
			fmt.Fprintf(c.Out, "Author: %s\nDate:   %s\n\n", nombre, cuando.Format("Mon Jan 2 15:04:05 2006 -0700"))
			for _, l := range strings.Split(strings.TrimSuffix(cm.Mensaje, "\n"), "\n") {
				fmt.Fprintf(c.Out, "    %s\n", l)
			}
			fmt.Fprintln(c.Out)
		}
	}
	return 0
}

func partirFirma(f string) (string, time.Time) {
	campos := strings.Fields(f)
	if len(campos) < 3 {
		return f, time.Time{}
	}
	n, _ := strconv.ParseInt(campos[len(campos)-2], 10, 64)
	return strings.Join(campos[:len(campos)-2], " "), time.Unix(n, 0).UTC()
}

// formatear implementa %H %h %T %t %P %p %s %an %ae %n %x09 %x00.
func formatear(f string, cm *Commit) string {
	nombre, _ := partirFirma(cm.Autor)
	an, ae, _ := strings.Cut(nombre, " <")
	ae = strings.TrimSuffix(ae, ">")
	primera, _, _ := strings.Cut(cm.Mensaje, "\n")
	var cortos []string
	for _, p := range cm.Padres {
		cortos = append(cortos, p[:7])
	}
	r := strings.NewReplacer("%H", cm.SHA, "%h", cm.SHA[:7], "%T", cm.Arbol, "%t", cm.Arbol[:7],
		"%P", strings.Join(cm.Padres, " "), "%p", strings.Join(cortos, " "), "%s", primera,
		"%an", an, "%ae", ae, "%n", "\n", "%x09", "\t", "%x00", "\x00", "%%", "%")
	return r.Replace(f)
}

func gShow(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	rev := "HEAD"
	if len(args) > 0 {
		rev = args[0]
	}
	if objetivo, ruta, ok := strings.Cut(rev, ":"); ok {
		sha, err := r.resolver(firstNo(objetivo, "HEAD"))
		if err != nil {
			return fatal(c, "%v", err)
		}
		p, err := r.planoDe(sha)
		if err != nil {
			return fatal(c, "%v", err)
		}
		e, ok := p[ruta]
		if !ok {
			return fatal(c, "path '%s' does not exist in '%s'", ruta, objetivo)
		}
		_, data, _ := r.objeto(e.SHA)
		c.Out.Write(data)
		return 0
	}
	sha, err := r.resolver(rev)
	if err != nil {
		return fatal(c, "%v", err)
	}
	cm, err := r.leerCommit(sha)
	if err != nil {
		return fatal(c, "%v", err)
	}
	nombre, cuando := partirFirma(cm.Autor)
	fmt.Fprintf(c.Out, "commit %s\nAuthor: %s\nDate:   %s\n\n", cm.SHA, nombre, cuando.Format("Mon Jan 2 15:04:05 2006 -0700"))
	for _, l := range strings.Split(strings.TrimSuffix(cm.Mensaje, "\n"), "\n") {
		fmt.Fprintf(c.Out, "    %s\n", l)
	}
	fmt.Fprintln(c.Out)
	antes := ""
	if len(cm.Padres) > 0 {
		antes = cm.Padres[0]
	}
	a, _ := r.planoDe(antes)
	b, _ := r.planoDe(sha)
	r.diffPlanos(c.Out, a, b, "")
	return 0
}

func (r *Repo) contenido(sha string) []string {
	if sha == "" {
		return nil
	}
	_, data, _ := r.objeto(sha)
	return lineasDe(string(data))
}

func lineasDe(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func (r *Repo) diffPlanos(w io.Writer, a, b Plano, filtro string) {
	todas := map[string]bool{}
	for p := range a {
		todas[p] = true
	}
	for p := range b {
		todas[p] = true
	}
	var lista []string
	for p := range todas {
		if dentro(p, filtro) && a[p].SHA != b[p].SHA {
			lista = append(lista, p)
		}
	}
	sort.Strings(lista)
	for _, p := range lista {
		x, y := a[p], b[p]
		fmt.Fprintf(w, "diff --git a/%s b/%s\n", p, p)
		desde, hasta := "a/"+p, "b/"+p
		switch {
		case x.SHA == "":
			fmt.Fprintf(w, "new file mode %s\nindex 0000000..%s\n", y.Modo, y.SHA[:7])
			desde = "/dev/null"
		case y.SHA == "":
			fmt.Fprintf(w, "deleted file mode %s\nindex %s..0000000\n", x.Modo, x.SHA[:7])
			hasta = "/dev/null"
		default:
			fmt.Fprintf(w, "index %s..%s %s\n", x.SHA[:7], y.SHA[:7], y.Modo)
		}
		fmt.Fprintf(w, "--- %s\n+++ %s\n", desde, hasta)
		la, lb := r.contenido(x.SHA), r.contenido(y.SHA)
		fmt.Fprintf(w, "@@ -%s +%s @@\n", rango(len(la)), rango(len(lb)))
		for _, l := range shell.Diff(la, lb) {
			fmt.Fprintln(w, l)
		}
	}
}

func rango(n int) string {
	switch n {
	case 0:
		return "0,0"
	case 1:
		return "1"
	}
	return "1," + strconv.Itoa(n)
}

func gDiff(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	preparado, filtro := false, ""
	var revs []string
	for _, a := range args {
		switch {
		case a == "--cached" || a == "--staged":
			preparado = true
		case a == "--":
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(c.Err, "error: [emulador] opción no soportada: %s\n", a)
			return 129
		default:
			if sha, err := r.resolver(a); err == nil {
				revs = append(revs, sha)
			} else {
				filtro, _ = r.relativa(dir, a)
			}
		}
	}
	idx := soloNormales(r.indice())
	switch {
	case len(revs) == 2:
		a, _ := r.planoDe(revs[0])
		b, _ := r.planoDe(revs[1])
		r.diffPlanos(c.Out, a, b, filtro)
	case len(revs) == 1:
		a, _ := r.planoDe(revs[0])
		wt, _ := r.trabajo()
		r.guardarBlobs(wt)
		r.diffPlanos(c.Out, a, soloSeguidos(wt, idx), filtro)
	case preparado:
		_, head := r.Head()
		a, _ := r.planoDe(head)
		r.diffPlanos(c.Out, a, idx, filtro)
	default:
		wt, _ := r.trabajo()
		r.guardarBlobs(wt)
		r.diffPlanos(c.Out, idx, soloSeguidos(wt, idx), filtro)
	}
	return 0
}

func soloSeguidos(wt, idx Plano) Plano {
	out := Plano{}
	for p, e := range wt {
		if _, ok := idx[p]; ok {
			out[p] = e
		}
	}
	return out
}

// guardarBlobs guarda los blobs del árbol de trabajo (para poder mostrarlos en diff).
func (r *Repo) guardarBlobs(wt Plano) {
	for p := range wt {
		data, _ := r.fs().Leer(r.cred(), r.Raiz+"/"+p)
		_, _ = r.guardar("blob", data)
	}
}
