package git

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Los remotos del emulador son rutas locales (repositorios desnudos en el propio taller), igual
// que en las misiones reales: no hay red.

func gRemote(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	cf := r.config()
	if len(args) == 0 || args[0] == "-v" {
		var ns []string
		for k := range cf.valores {
			if strings.HasPrefix(k, "remote.") && strings.HasSuffix(k, ".url") {
				ns = append(ns, strings.TrimSuffix(strings.TrimPrefix(k, "remote."), ".url"))
			}
		}
		sort.Strings(ns)
		for _, n := range ns {
			if len(args) > 0 {
				u := cf.get("remote." + n + ".url")
				fmt.Fprintf(c.Out, "%s\t%s (fetch)\n%s\t%s (push)\n", n, u, n, u)
			} else {
				fmt.Fprintln(c.Out, n)
			}
		}
		return 0
	}
	switch args[0] {
	case "add":
		if len(args) != 3 {
			fmt.Fprintln(c.Err, "usage: git remote add <name> <url>")
			return 129
		}
		if cf.get("remote."+args[1]+".url") != "" {
			fmt.Fprintf(c.Err, "error: remote %s already exists.\n", args[1])
			return 3
		}
		cf.set("remote."+args[1]+".url", args[2])
		cf.set("remote."+args[1]+".fetch", "+refs/heads/*:refs/remotes/"+args[1]+"/*")
		return b2c(r.guardarConfig(cf) == nil)
	case "remove", "rm":
		if len(args) != 2 || cf.get("remote."+args[1]+".url") == "" {
			fmt.Fprintf(c.Err, "error: No such remote: '%s'\n", strings.Join(args[1:], " "))
			return 2
		}
		for k := range cf.valores {
			if strings.HasPrefix(k, "remote."+args[1]+".") {
				delete(cf.valores, k)
			}
		}
		_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("refs/remotes/"+args[1]), true)
		return b2c(r.guardarConfig(cf) == nil)
	case "get-url":
		if len(args) == 2 && cf.get("remote."+args[1]+".url") != "" {
			fmt.Fprintln(c.Out, cf.get("remote."+args[1]+".url"))
			return 0
		}
		fmt.Fprintf(c.Err, "error: No such remote '%s'\n", strings.Join(args[1:], " "))
		return 2
	}
	fmt.Fprintf(c.Err, "error: [emulador] subcomando no soportado: %s\n", args[0])
	return 129
}

// abrirRemoto abre el repositorio al que apunta la URL de un remoto (ruta local).
func (r *Repo) abrirRemoto(nombre string) (*Repo, string, error) {
	u := r.config().get("remote." + nombre + ".url")
	if u == "" {
		return nil, "", fmt.Errorf("'%s' does not appear to be a git repository\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.", nombre)
	}
	base := r.Raiz
	if r.Bare {
		base = r.GitDir
	}
	if strings.Contains(u, "://") || strings.Contains(u, "@") {
		return nil, u, fmt.Errorf("[emulador] solo se emulan remotos locales (una ruta en el taller), no %s", u)
	}
	ruta := vfs.Abs(base, strings.TrimPrefix(u, "file://"))
	rem, err := abrir(r.c, ruta)
	if err != nil || (rem.GitDir != ruta && rem.Raiz != ruta) {
		return nil, u, fmt.Errorf("'%s' does not appear to be a git repository\nfatal: Could not read from remote repository.", u)
	}
	return rem, u, nil
}

// copiarObjetos copia de src a dst los objetos que falten (no hay packfiles en el emulador).
func copiarObjetos(src, dst *Repo) error {
	base := src.g("objects")
	return src.fs().Recorrer(src.cred(), base, func(p string, i vfs.Info) error {
		if i.Dir {
			return nil
		}
		rel := strings.TrimPrefix(p, base+"/")
		destino := dst.g("objects/" + rel)
		if _, err := dst.fs().Stat(dst.cred(), destino); err == nil {
			return nil
		}
		data, err := src.fs().Leer(src.cred(), p)
		if err != nil {
			return err
		}
		return dst.escribir(destino, data)
	})
}

func gPush(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	upstream, forzar := false, false
	var pos []string
	for _, a := range args {
		switch a {
		case "-u", "--set-upstream":
			upstream = true
		case "-f", "--force":
			forzar = true
		case "-q":
		default:
			pos = append(pos, a)
		}
	}
	rama, head := r.Head()
	remoto, destino := "", ""
	switch len(pos) {
	case 0:
		remoto = r.config().get("branch." + rama + ".remote")
		destino = strings.TrimPrefix(r.config().get("branch."+rama+".merge"), "refs/heads/")
		if remoto == "" {
			return fatal(c, "The current branch %s has no upstream branch.\nTo push the current branch and set the remote as upstream, use\n\n    git push --set-upstream origin %s\n", rama, rama)
		}
	case 1:
		remoto, destino = pos[0], rama
	default:
		remoto, destino = pos[0], pos[1]
	}
	origen := destino
	if a, b, ok := strings.Cut(destino, ":"); ok {
		origen, destino = a, b
	}
	sha := head
	if origen != rama {
		var err error
		if sha, err = r.resolver(origen); err != nil {
			return fatal(c, "src refspec %s does not match any", origen)
		}
	}
	if sha == "" {
		fmt.Fprintf(c.Err, "error: src refspec %s does not match any\nerror: failed to push some refs to '%s'\n", origen, remoto)
		return 1
	}
	rem, url, err := r.abrirRemoto(remoto)
	if err != nil {
		return fatal(c, "%v", err)
	}
	actual := rem.ref("refs/heads/" + destino)
	if actual == sha {
		fmt.Fprintln(c.Err, "Everything up-to-date")
		return 0
	}
	if err := copiarObjetos(r, rem); err != nil {
		return fatal(c, "%v", err)
	}
	if actual != "" && !forzar && !r.ancestros(sha)[actual] {
		fmt.Fprintf(c.Err, "To %s\n ! [rejected]        %s -> %s (fetch first)\nerror: failed to push some refs to '%s'\nhint: Updates were rejected because the remote contains work that you do not\nhint: have locally. This is usually caused by another repository pushing to\nhint: the same ref. If you want to integrate the remote changes, use\nhint: 'git pull' before pushing again.\n", url, origen, destino, url)
		return 1
	}
	if err := rem.setRef("refs/heads/"+destino, sha); err != nil {
		return fatal(c, "%v", err)
	}
	_ = r.setRef("refs/remotes/"+remoto+"/"+destino, sha)
	if actual == "" {
		fmt.Fprintf(c.Err, "To %s\n * [new branch]      %s -> %s\n", url, origen, destino)
	} else {
		fmt.Fprintf(c.Err, "To %s\n   %s..%s  %s -> %s\n", url, actual[:7], sha[:7], origen, destino)
	}
	if upstream {
		cf := r.config()
		cf.set("branch."+rama+".remote", remoto)
		cf.set("branch."+rama+".merge", "refs/heads/"+destino)
		_ = r.guardarConfig(cf)
		fmt.Fprintf(c.Out, "branch '%s' set up to track '%s/%s'.\n", rama, remoto, destino)
	}
	return 0
}

func (r *Repo) fetch(c *shell.Ctx, remoto string) (int, bool) {
	rem, url, err := r.abrirRemoto(remoto)
	if err != nil {
		return fatal(c, "%v", err), false
	}
	if err := copiarObjetos(rem, r); err != nil {
		return fatal(c, "%v", err), false
	}
	primero := true
	ramas := rem.refs("refs/heads")
	var ns []string
	for n := range ramas {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	for _, n := range ns {
		sha := ramas[n]
		viejo := r.ref("refs/remotes/" + remoto + "/" + n)
		if viejo == sha {
			continue
		}
		if primero {
			fmt.Fprintf(c.Err, "From %s\n", url)
			primero = false
		}
		if viejo == "" {
			fmt.Fprintf(c.Err, " * [new branch]      %s -> %s/%s\n", n, remoto, n)
		} else {
			fmt.Fprintf(c.Err, "   %s..%s  %s -> %s/%s\n", viejo[:7], sha[:7], n, remoto, n)
		}
		_ = r.setRef("refs/remotes/"+remoto+"/"+n, sha)
	}
	return 0, true
}

func gFetch(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	remoto := "origin"
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			remoto = a
		}
	}
	code, _ = r.fetch(c, remoto)
	return code
}

func gPull(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	rebase, noRebase := false, false
	var pos []string
	for _, a := range args {
		switch a {
		case "--rebase", "-r":
			rebase = true
		case "--no-rebase", "--ff":
			noRebase = true
		case "--ff-only", "-q":
		default:
			pos = append(pos, a)
		}
	}
	rama, head := r.Head()
	cf := r.config()
	remoto := firstNo(cf.get("branch."+rama+".remote"), "")
	destino := strings.TrimPrefix(cf.get("branch."+rama+".merge"), "refs/heads/")
	if len(pos) >= 1 {
		remoto = pos[0]
	}
	if len(pos) >= 2 {
		destino = pos[1]
	}
	if remoto == "" || destino == "" {
		fmt.Fprintf(c.Err, "There is no tracking information for the current branch.\nPlease specify which branch you want to merge with.\n\n    git pull <remote> <branch>\n\nIf you wish to set tracking information for this branch you can do so with:\n\n    git branch --set-upstream-to=origin/<branch> %s\n\n", rama)
		return 1
	}
	if code, ok := r.fetch(c, remoto); !ok {
		return code
	}
	suyo := r.ref("refs/remotes/" + remoto + "/" + destino)
	if suyo == "" {
		return fatal(c, "couldn't find remote ref %s", destino)
	}
	if head != "" && !r.ancestros(suyo)[head] && !r.ancestros(head)[suyo] && !rebase && !noRebase && r.valor("pull.rebase") == "" {
		fmt.Fprintln(c.Err, `hint: You have divergent branches and need to specify how to reconcile them.
hint: You can do so by running one of the following commands sometime before
hint: your next pull:
hint:
hint:   git config pull.rebase false  # merge
hint:   git config pull.rebase true   # rebase
hint:   git config pull.ff only       # fast-forward only
fatal: Need to specify how to reconcile divergent branches.`)
		return 128
	}
	if rebase || r.valor("pull.rebase") == "true" {
		return gRebase(c, dir, []string{remoto + "/" + destino})
	}
	return gMerge(c, dir, []string{remoto + "/" + destino})
}

func gClone(c *shell.Ctx, dir string, args []string) int {
	var pos []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return fatal(c, "You must specify a repository to clone.")
	}
	src := vfs.Abs(dir, strings.TrimPrefix(pos[0], "file://"))
	rem, err := abrir(c, src)
	if err != nil || (rem.GitDir != src && rem.Raiz != src) {
		return fatal(c, "repository '%s' does not exist", pos[0])
	}
	nombre := strings.TrimSuffix(path.Base(src), ".git")
	if len(pos) > 1 {
		nombre = pos[1]
	}
	destino := vfs.Abs(dir, nombre)
	if l, err := c.Sh.FS.Listar(c.Sh.Cred, destino); err == nil && len(l) > 0 {
		return fatal(c, "destination path '%s' already exists and is not an empty directory.", nombre)
	}
	fmt.Fprintf(c.Err, "Cloning into '%s'...\n", nombre)
	if code := gInit(c, dir, []string{"-q", nombre}); code != 0 {
		return code
	}
	r := &Repo{c: c, Raiz: destino, GitDir: destino + "/.git"}
	cf := r.config()
	cf.set("remote.origin.url", src)
	cf.set("remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	_ = r.guardarConfig(cf)
	if code, ok := r.fetch(&shell.Ctx{Sh: c.Sh, Args: c.Args, In: c.In, Out: c.Out, Err: discard{}}, "origin"); !ok {
		return code
	}
	ramaRem, shaRem := rem.Head()
	if shaRem == "" {
		fmt.Fprintln(c.Err, "warning: You appear to have cloned an empty repository.")
		return 0
	}
	_ = r.setRef("refs/heads/"+ramaRem, shaRem)
	_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+ramaRem+"\n"))
	cf = r.config()
	cf.set("branch."+ramaRem+".remote", "origin")
	cf.set("branch."+ramaRem+".merge", "refs/heads/"+ramaRem)
	_ = r.guardarConfig(cf)
	p, _ := r.planoDe(shaRem)
	if err := r.aplicarArbol(Plano{}, p); err != nil {
		return fatal(c, "%v", err)
	}
	fmt.Fprintln(c.Err, "done.")
	return 0
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
