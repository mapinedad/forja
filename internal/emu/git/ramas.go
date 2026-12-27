package git

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

var nombreRama = func(s string) bool {
	if s == "" || strings.HasPrefix(s, "-") || strings.Contains(s, "..") || strings.ContainsAny(s, " ~^:?*[\\") || strings.HasSuffix(s, "/") || strings.HasSuffix(s, ".lock") {
		return false
	}
	return true
}

func gBranch(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	borrar, forzar, todas, fusionadas := false, false, false, false
	var pos []string
	for _, a := range args {
		switch a {
		case "-d", "--delete":
			borrar = true
		case "-D":
			borrar, forzar = true, true
		case "-a", "--all":
			todas = true
		case "--merged":
			fusionadas = true
		case "-v", "--list":
		default:
			pos = append(pos, a)
		}
	}
	rama, head := r.Head()
	switch {
	case borrar:
		code := 0
		for _, b := range pos {
			sha := r.ref("refs/heads/" + b)
			if sha == "" {
				fmt.Fprintf(c.Err, "error: branch '%s' not found\n", b)
				code = 1
				continue
			}
			if b == rama {
				fmt.Fprintf(c.Err, "error: cannot delete branch '%s' used by worktree at '%s'\n", b, r.Raiz)
				code = 1
				continue
			}
			if !forzar && !r.ancestros(head)[sha] {
				fmt.Fprintf(c.Err, "error: the branch '%s' is not fully merged\nhint: If you are sure you want to delete it, run 'git branch -D %s'\n", b, b)
				code = 1
				continue
			}
			_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("refs/heads/"+b), false)
			fmt.Fprintf(c.Out, "Deleted branch %s (was %s).\n", b, sha[:7])
		}
		return code
	case len(pos) >= 1 && !fusionadas:
		nueva := pos[0]
		if !nombreRama(nueva) {
			return fatal(c, "'%s' is not a valid branch name", nueva)
		}
		if r.ref("refs/heads/"+nueva) != "" {
			return fatal(c, "a branch named '%s' already exists", nueva)
		}
		desde := head
		if len(pos) > 1 {
			var err error
			if desde, err = r.resolver(pos[1]); err != nil {
				return fatal(c, "not a valid object name: '%s'", pos[1])
			}
		}
		if desde == "" {
			return fatal(c, "not a valid object name: '%s'", firstNo(rama, "HEAD"))
		}
		return b2c(r.setRef("refs/heads/"+nueva, desde) == nil)
	}
	heads := r.refs("refs/heads")
	nombres := make([]string, 0, len(heads))
	anc := r.ancestros(head)
	for n, sha := range heads {
		if fusionadas && !anc[sha] {
			continue
		}
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	for _, n := range nombres {
		marca := "  "
		if n == rama {
			marca = "* "
		}
		fmt.Fprintln(c.Out, marca+n)
	}
	if todas {
		rem := r.refs("refs/remotes")
		rs := make([]string, 0, len(rem))
		for n := range rem {
			rs = append(rs, n)
		}
		sort.Strings(rs)
		for _, n := range rs {
			fmt.Fprintln(c.Out, "  remotes/"+n)
		}
	}
	return 0
}

// cambiarA pasa el árbol de trabajo al commit destino, conservando los cambios locales que no
// choquen (como git switch) y negándose si se perdería trabajo.
func (r *Repo) cambiarA(c *shell.Ctx, destino string) bool {
	_, head := r.Head()
	desde, _ := r.planoDe(head)
	hasta, _ := r.planoDe(destino)
	idx := soloNormales(r.indice())
	wt, _ := r.trabajo()
	var choques []string
	for p, x := range idx {
		w, enWT := wt[p]
		sucio := !enWT || w.SHA != x.SHA || desde[p].SHA != x.SHA
		if sucio && desde[p].SHA != hasta[p].SHA {
			choques = append(choques, p)
		}
	}
	reglas := r.reglas()
	for p := range wt {
		if _, seguido := idx[p]; !seguido {
			if _, viene := hasta[p]; viene && !ignorado(reglas, p) {
				choques = append(choques, p)
			}
		}
	}
	if len(choques) > 0 {
		sort.Strings(choques)
		fmt.Fprintln(c.Err, "error: Your local changes to the following files would be overwritten by checkout:")
		for _, p := range choques {
			fmt.Fprintf(c.Err, "\t%s\n", p)
		}
		fmt.Fprintln(c.Err, "Please commit your changes or stash them before you switch branches.\nAborting")
		return false
	}
	// Solo se tocan las rutas que cambian entre commits; los cambios locales se conservan.
	cambian := Plano{}
	nuevoIdx := Plano{}
	for p, e := range idx {
		nuevoIdx[p] = e
	}
	for p := range desde {
		if _, ok := hasta[p]; !ok {
			cambian[p] = desde[p]
			delete(nuevoIdx, p)
		}
	}
	destinoTocar := Plano{}
	for p, e := range hasta {
		if desde[p].SHA != e.SHA {
			destinoTocar[p] = e
			nuevoIdx[p] = e
		}
	}
	for p := range cambian {
		_ = c.Sh.FS.Borrar(c.Sh.Cred, r.Raiz+"/"+p, false)
		r.limpiarDirs(dirDe(p))
	}
	for p, e := range destinoTocar {
		_, data, _ := r.objeto(e.SHA)
		_ = r.escribir(r.Raiz+"/"+p, data)
	}
	_ = r.guardarIndice(nuevoIdx)
	return true
}

func dirDe(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return "."
}

func gSwitch(c *shell.Ctx, dir string, args []string) int {
	crear := false
	var pos []string
	for _, a := range args {
		switch a {
		case "-c", "--create":
			crear = true
		case "-q", "--quiet":
			c = &shell.Ctx{Sh: c.Sh, Args: c.Args, In: c.In, Out: c.Out, Err: discard{}}
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return fatal(c, "missing branch or commit argument")
	}
	return cambiarRama(c, dir, pos[0], crear, pos[1:])
}

func cambiarRama(c *shell.Ctx, dir, rama string, crear bool, desdeArg []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	actual, head := r.Head()
	if crear {
		if r.ref("refs/heads/"+rama) != "" {
			return fatal(c, "a branch named '%s' already exists", rama)
		}
		if !nombreRama(rama) {
			return fatal(c, "'%s' is not a valid branch name", rama)
		}
		desde := head
		if len(desdeArg) > 0 {
			var err error
			if desde, err = r.resolver(desdeArg[0]); err != nil {
				return fatal(c, "invalid reference: %s", desdeArg[0])
			}
		}
		if desde != head && !r.cambiarA(c, desde) {
			return 1
		}
		if desde != "" {
			_ = r.setRef("refs/heads/"+rama, desde)
		}
		_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+rama+"\n"))
		fmt.Fprintf(c.Err, "Switched to a new branch '%s'\n", rama)
		return 0
	}
	sha := r.ref("refs/heads/" + rama)
	if sha == "" {
		// git switch crea la rama local si existe una remota con ese nombre (DWIM).
		if rem := r.ref("refs/remotes/origin/" + rama); rem != "" {
			if !r.cambiarA(c, rem) {
				return 1
			}
			_ = r.setRef("refs/heads/"+rama, rem)
			cf := r.config()
			cf.set("branch."+rama+".remote", "origin")
			cf.set("branch."+rama+".merge", "refs/heads/"+rama)
			_ = r.guardarConfig(cf)
			_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+rama+"\n"))
			fmt.Fprintf(c.Out, "branch '%s' set up to track 'origin/%s'.\n", rama, rama)
			fmt.Fprintf(c.Err, "Switched to a new branch '%s'\n", rama)
			return 0
		}
		return fatal(c, "invalid reference: %s", rama)
	}
	if rama == actual {
		fmt.Fprintf(c.Err, "Already on '%s'\n", rama)
		return 0
	}
	if !r.cambiarA(c, sha) {
		return 1
	}
	_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+rama+"\n"))
	fmt.Fprintf(c.Err, "Switched to branch '%s'\n", rama)
	return 0
}

func gCheckout(c *shell.Ctx, dir string, args []string) int {
	if len(args) >= 2 && args[0] == "-b" {
		return cambiarRama(c, dir, args[1], true, args[2:])
	}
	if len(args) >= 1 && args[0] == "--" || len(args) >= 2 && args[len(args)-2] == "--" {
		var rutas []string
		for i, a := range args {
			if a == "--" {
				rutas = args[i+1:]
				break
			}
		}
		return restaurar(c, dir, rutas, false, true)
	}
	if len(args) != 1 {
		return fatal(c, "[emulador] usa git checkout RAMA, git checkout -b RAMA o git checkout -- ARCHIVO")
	}
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if r.ref("refs/heads/"+args[0]) != "" || r.ref("refs/remotes/origin/"+args[0]) != "" {
		return cambiarRama(c, dir, args[0], false, nil)
	}
	return restaurar(c, dir, args, false, true)
}

func gRestore(c *shell.Ctx, dir string, args []string) int {
	preparado := false
	var rutas []string
	for _, a := range args {
		switch a {
		case "--staged", "-S":
			preparado = true
		case "--worktree", "-W":
		default:
			rutas = append(rutas, a)
		}
	}
	if len(rutas) == 0 {
		return fatal(c, "you must specify path(s) to restore")
	}
	return restaurar(c, dir, rutas, preparado, !preparado)
}

// restaurar copia del HEAD al índice (staged) o del índice al árbol de trabajo.
func restaurar(c *shell.Ctx, dir string, rutas []string, aIndice, aTrabajo bool) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	_, head := r.Head()
	hp, _ := r.planoDe(head)
	idx := r.indice()
	for _, p := range rutas {
		rel, _ := r.relativa(dir, p)
		hallado := false
		if aIndice {
			for k := range idx {
				if dentro(k, rel) {
					hallado = true
					if e, ok := hp[k]; ok {
						idx[k] = e
					} else {
						delete(idx, k)
					}
				}
			}
			for k, e := range hp {
				if dentro(k, rel) {
					hallado = true
					idx[k] = e
				}
			}
		}
		if aTrabajo {
			for k, e := range idx {
				if dentro(k, rel) && e.Stage == 0 {
					hallado = true
					_, data, _ := r.objeto(e.SHA)
					_ = r.escribir(r.Raiz+"/"+k, data)
				}
			}
		}
		if !hallado {
			fmt.Fprintf(c.Err, "error: pathspec '%s' did not match any file(s) known to git\n", p)
			return 1
		}
	}
	return b2c(r.guardarIndice(idx) == nil)
}

func gReset(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	modo, rev := "mixed", "HEAD"
	var rutas []string
	for _, a := range args {
		switch a {
		case "--soft", "--mixed", "--hard":
			modo = strings.TrimPrefix(a, "--")
		case "-q", "--":
		default:
			if _, err := r.resolver(a); err == nil && len(rutas) == 0 {
				rev = a
			} else {
				rutas = append(rutas, a)
			}
		}
	}
	if len(rutas) > 0 {
		return restaurar(c, dir, rutas, true, false)
	}
	sha, err := r.resolver(rev)
	if err != nil {
		return fatal(c, "%v", err)
	}
	rama, head := r.Head()
	_ = r.setRef("ORIG_HEAD", head)
	if rama != "" {
		_ = r.setRef("refs/heads/"+rama, sha)
	} else {
		_ = r.escribir(r.g("HEAD"), []byte(sha+"\n"))
	}
	p, _ := r.planoDe(sha)
	switch modo {
	case "mixed":
		_ = r.guardarIndice(p)
	case "hard":
		wt, _ := r.trabajo()
		seguido := soloSeguidos(wt, r.indice())
		_ = r.aplicarArbol(seguido, p)
		for _, f := range []string{"MERGE_HEAD", "MERGE_MSG"} {
			_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g(f), false)
		}
		cm, _ := r.leerCommit(sha)
		primera, _, _ := strings.Cut(cm.Mensaje, "\n")
		fmt.Fprintf(c.Out, "HEAD is now at %s %s\n", sha[:7], primera)
	}
	return 0
}

// --- merge ---

// fusion3 combina tres versiones de un archivo. Si ambos lados cambian, intenta una fusión por
// líneas cuando los cambios no se solapan; si se solapan, marca el conflicto como Git.
func fusion3(base, nuestra, suya []string, etiquetaSuya string) ([]string, bool) {
	// Prefijo y sufijo comunes a las tres versiones.
	pre := 0
	for pre < len(nuestra) && pre < len(suya) && pre < len(base) && nuestra[pre] == suya[pre] && nuestra[pre] == base[pre] {
		pre++
	}
	suf := 0
	for suf < len(nuestra)-pre && suf < len(suya)-pre && suf < len(base)-pre &&
		nuestra[len(nuestra)-1-suf] == suya[len(suya)-1-suf] && nuestra[len(nuestra)-1-suf] == base[len(base)-1-suf] {
		suf++
	}
	bm := base[pre : len(base)-suf]
	nm := nuestra[pre : len(nuestra)-suf]
	sm := suya[pre : len(suya)-suf]
	igual := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	var medio []string
	conflicto := false
	switch {
	case igual(nm, sm), igual(sm, bm):
		medio = nm
	case igual(nm, bm):
		medio = sm
	default:
		conflicto = true
		medio = append(medio, "<<<<<<< HEAD")
		medio = append(medio, nm...)
		medio = append(medio, "=======")
		medio = append(medio, sm...)
		medio = append(medio, ">>>>>>> "+etiquetaSuya)
	}
	out := append(append(append([]string(nil), nuestra[:pre]...), medio...), nuestra[len(nuestra)-suf:]...)
	return out, conflicto
}

func unir(ls []string) []byte {
	if len(ls) == 0 {
		return nil
	}
	return []byte(strings.Join(ls, "\n") + "\n")
}

// fusionar realiza una fusión de tres vías entre HEAD y otro commit. Devuelve el índice resultante,
// las rutas en conflicto y si hubo algún error.
func (r *Repo) fusionar(c *shell.Ctx, otro, etiqueta string) (Plano, []string, error) {
	_, head := r.Head()
	base := r.base(head, otro)
	bp, _ := r.planoDe(base)
	np, _ := r.planoDe(head)
	sp, _ := r.planoDe(otro)
	rutas := map[string]bool{}
	for _, p := range []Plano{bp, np, sp} {
		for k := range p {
			rutas[k] = true
		}
	}
	res := Plano{}
	var conflictosL []string
	for p := range rutas {
		b, n, s := bp[p], np[p], sp[p]
		switch {
		case n.SHA == s.SHA:
			if n.SHA != "" {
				res[p] = n
			}
		case n.SHA == b.SHA:
			if s.SHA != "" {
				res[p] = s
			}
		case s.SHA == b.SHA:
			if n.SHA != "" {
				res[p] = n
			}
		case n.SHA == "" || s.SHA == "":
			// modificado en un lado y borrado en el otro: se conserva el modificado como conflicto
			conflictosL = append(conflictosL, p)
			viva := n
			if viva.SHA == "" {
				viva = s
			}
			res[p+"\x002"] = EntradaIndice{Modo: viva.Modo, SHA: viva.SHA, Stage: 2}
		default:
			lineas, conf := fusion3(r.contenido(b.SHA), r.contenido(n.SHA), r.contenido(s.SHA), etiqueta)
			sha, err := r.guardar("blob", unir(lineas))
			if err != nil {
				return nil, nil, err
			}
			if conf {
				conflictosL = append(conflictosL, p)
				if b.SHA != "" {
					res[p+"\x001"] = EntradaIndice{Modo: b.Modo, SHA: b.SHA, Stage: 1}
				}
				res[p+"\x002"] = EntradaIndice{Modo: n.Modo, SHA: n.SHA, Stage: 2}
				res[p+"\x003"] = EntradaIndice{Modo: s.Modo, SHA: s.SHA, Stage: 3}
				_ = r.escribir(r.Raiz+"/"+p, unir(lineas))
			} else {
				res[p] = EntradaIndice{Modo: n.Modo, SHA: sha}
			}
		}
	}
	sort.Strings(conflictosL)
	return res, conflictosL, nil
}

func gMerge(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if code := trabajoReq(c, r); code != 0 {
		return code
	}
	noFF, abortar := false, false
	if contiene(args, "-q") {
		c = &shell.Ctx{Sh: c.Sh, Args: c.Args, In: c.In, Out: discard{}, Err: c.Err}
	}
	var msg string
	var pos []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--no-ff":
			noFF = true
		case a == "--abort":
			abortar = true
		case a == "-m" && i+1 < len(args):
			msg = args[i+1]
			i++
		case a == "--ff" || a == "--no-edit" || a == "-q":
		default:
			pos = append(pos, a)
		}
	}
	if abortar {
		if r.ref("MERGE_HEAD") == "" {
			return fatal(c, "There is no merge to abort (MERGE_HEAD missing).")
		}
		_, head := r.Head()
		p, _ := r.planoDe(head)
		wt, _ := r.trabajo()
		_ = r.aplicarArbol(soloSeguidos(wt, r.indice()), p)
		_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("MERGE_HEAD"), false)
		_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("MERGE_MSG"), false)
		return 0
	}
	if len(pos) != 1 {
		return fatal(c, "[emulador] uso: git merge RAMA [--no-ff] [-m MENSAJE]")
	}
	if r.ref("MERGE_HEAD") != "" {
		return fatal(c, "You have not concluded your merge (MERGE_HEAD exists).\nPlease, commit your changes before you merge.")
	}
	otro, err := r.resolver(pos[0])
	if err != nil {
		return fatal(c, "%s - not something we can merge", pos[0])
	}
	rama, head := r.Head()
	switch {
	case head == otro || r.ancestros(head)[otro]:
		fmt.Fprintln(c.Out, "Already up to date.")
		return 0
	case head == "" || (r.ancestros(otro)[head] && !noFF):
		if !r.cambiarA(c, otro) {
			return 1
		}
		_ = r.setRef("refs/heads/"+rama, otro)
		fmt.Fprintf(c.Out, "Updating %s..%s\nFast-forward\n", corto(head), otro[:7])
		return 0
	}
	res, conf, err := r.fusionar(c, otro, pos[0])
	if err != nil {
		return fatal(c, "%v", err)
	}
	if msg == "" {
		msg = fmt.Sprintf("Merge branch '%s'", pos[0])
		if rama != "" && rama != "main" && rama != "master" {
			msg += " into " + rama
		}
	}
	np, _ := r.planoDe(head)
	normales := soloNormales(res)
	wt, _ := r.trabajo()
	_ = wt
	// Escribe los archivos fusionados (los conflictivos ya llevan marcas).
	for p, e := range normales {
		if np[p].SHA != e.SHA {
			_, data, _ := r.objeto(e.SHA)
			_ = r.escribir(r.Raiz+"/"+p, data)
		}
	}
	for p := range np {
		if _, ok := normales[p]; !ok && !contiene(conf, p) {
			_ = c.Sh.FS.Borrar(c.Sh.Cred, r.Raiz+"/"+p, false)
		}
	}
	_ = r.guardarIndice(res)
	if len(conf) > 0 {
		_ = r.setRef("MERGE_HEAD", otro)
		_ = r.escribir(r.g("MERGE_MSG"), []byte(msg+"\n"))
		for _, p := range conf {
			fmt.Fprintf(c.Out, "Auto-merging %s\nCONFLICT (content): Merge conflict in %s\n", p, p)
		}
		fmt.Fprintln(c.Out, "Automatic merge failed; fix conflicts and then commit the result.")
		return 1
	}
	autor, committer, err := r.identidad()
	if err != nil {
		fmt.Fprint(c.Err, err.Error())
		return 128
	}
	arbol, _ := r.arbolDe(res)
	sha, err := r.guardarCommit(arbol, []string{head, otro}, autor, committer, msg+"\n")
	if err != nil {
		return fatal(c, "%v", err)
	}
	_ = r.setRef("refs/heads/"+rama, sha)
	fmt.Fprintln(c.Out, "Merge made by the 'ort' strategy.")
	return 0
}

func contiene(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func corto(s string) string {
	if len(s) >= 7 {
		return s[:7]
	}
	return "0000000"
}

// --- rebase (lineal, sobre la rama indicada) ---

type estadoRebase struct {
	Onto       string
	Rama       string
	Original   string
	Pendientes []string
}

func (r *Repo) leerRebase() *estadoRebase {
	data, err := r.leer(r.g("rebase-merge/forja-estado"))
	if err != nil {
		return nil
	}
	ls := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(ls) < 3 {
		return nil
	}
	e := &estadoRebase{Onto: ls[0], Rama: ls[1], Original: ls[2]}
	if len(ls) > 3 && ls[3] != "" {
		e.Pendientes = strings.Fields(ls[3])
	}
	return e
}

func (r *Repo) guardarRebase(e *estadoRebase) error {
	return r.escribir(r.g("rebase-merge/forja-estado"), []byte(fmt.Sprintf("%s\n%s\n%s\n%s\n", e.Onto, e.Rama, e.Original, strings.Join(e.Pendientes, " "))))
}

func gRebase(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if len(args) == 1 && (args[0] == "--continue" || args[0] == "--abort") {
		e := r.leerRebase()
		if e == nil {
			return fatal(c, "No rebase in progress?")
		}
		if args[0] == "--abort" {
			p, _ := r.planoDe(e.Original)
			wt, _ := r.trabajo()
			_ = r.aplicarArbol(soloSeguidos(wt, r.indice()), p)
			_ = r.setRef("refs/heads/"+e.Rama, e.Original)
			_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+e.Rama+"\n"))
			_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("rebase-merge"), true)
			return 0
		}
		if cf := conflictos(r.indice()); len(cf) > 0 {
			fmt.Fprintln(c.Err, "error: you need to resolve your current index first")
			return 1
		}
		// Se confirma el commit en curso con el mensaje original.
		actual := e.Pendientes[0]
		cm, _ := r.leerCommit(actual)
		_, head := r.Head()
		arbol, _ := r.arbolDe(r.indice())
		_, committer, err := r.identidad()
		if err != nil {
			fmt.Fprint(c.Err, err.Error())
			return 128
		}
		hc, _ := r.leerCommit(head)
		if hc == nil || hc.Arbol != arbol {
			nuevo, _ := r.guardarCommit(arbol, []string{head}, cm.Autor, committer, cm.Mensaje)
			_ = r.escribir(r.g("HEAD"), []byte(nuevo+"\n"))
		}
		e.Pendientes = e.Pendientes[1:]
		return r.continuarRebase(c, e)
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return fatal(c, "[emulador] uso: git rebase RAMA | --continue | --abort")
	}
	if r.leerRebase() != nil {
		return fatal(c, "It seems that there is already a rebase-merge directory.")
	}
	onto, err := r.resolver(args[0])
	if err != nil {
		return fatal(c, "invalid upstream '%s'", args[0])
	}
	rama, head := r.Head()
	if e, _ := r.calcularEstado(); e != nil && (len(e.preparados)+len(e.modificados) > 0) {
		fmt.Fprintln(c.Err, "error: cannot rebase: You have unstaged changes.\nerror: Please commit or stash them.")
		return 1
	}
	base := r.base(head, onto)
	if r.ancestros(onto)[head] && base == head {
		// HEAD es ancestro de onto: avance rápido.
		if !r.cambiarA(c, onto) {
			return 1
		}
		_ = r.setRef("refs/heads/"+rama, onto)
		fmt.Fprintf(c.Out, "Successfully rebased and updated refs/heads/%s.\n", rama)
		return 0
	}
	if r.ancestros(head)[onto] {
		fmt.Fprintf(c.Out, "Current branch %s is up to date.\n", rama)
		return 0
	}
	// Commits propios (de base a HEAD, del más antiguo al más reciente).
	var propios []string
	anc := r.ancestros(onto)
	for _, cm := range r.historial(head, 1<<20) {
		if !anc[cm.SHA] {
			propios = append([]string{cm.SHA}, propios...)
		}
	}
	e := &estadoRebase{Onto: onto, Rama: rama, Original: head, Pendientes: propios}
	if !r.cambiarA(c, onto) {
		return 1
	}
	_ = r.escribir(r.g("HEAD"), []byte(onto+"\n"))
	return r.continuarRebase(c, e)
}

func (r *Repo) continuarRebase(c *shell.Ctx, e *estadoRebase) int {
	_, committer, err := r.identidad()
	if err != nil {
		fmt.Fprint(c.Err, err.Error())
		return 128
	}
	for len(e.Pendientes) > 0 {
		sha := e.Pendientes[0]
		cm, _ := r.leerCommit(sha)
		_, head := r.Head()
		// Aplicar cm sobre HEAD: fusión de tres vías con base = padre de cm.
		padre := ""
		if len(cm.Padres) > 0 {
			padre = cm.Padres[0]
		}
		bp, _ := r.planoDe(padre)
		np, _ := r.planoDe(head)
		sp, _ := r.planoDe(sha)
		res := Plano{}
		var conf []string
		rutas := map[string]bool{}
		for _, p := range []Plano{bp, np, sp} {
			for k := range p {
				rutas[k] = true
			}
		}
		primera, _, _ := strings.Cut(cm.Mensaje, "\n")
		for p := range rutas {
			b, n, s := bp[p], np[p], sp[p]
			switch {
			case n.SHA == s.SHA || s.SHA == b.SHA:
				if n.SHA != "" {
					res[p] = n
				}
			case n.SHA == b.SHA:
				if s.SHA != "" {
					res[p] = s
				}
			default:
				lineas, cf := fusion3(r.contenido(b.SHA), r.contenido(n.SHA), r.contenido(s.SHA), sha[:7]+" ("+primera+")")
				blob, _ := r.guardar("blob", unir(lineas))
				if cf {
					conf = append(conf, p)
					res[p+"\x002"] = EntradaIndice{Modo: n.Modo, SHA: n.SHA, Stage: 2}
					res[p+"\x003"] = EntradaIndice{Modo: s.Modo, SHA: s.SHA, Stage: 3}
					_ = r.escribir(r.Raiz+"/"+p, unir(lineas))
				} else {
					res[p] = EntradaIndice{Modo: n.Modo, SHA: blob}
				}
			}
		}
		normales := soloNormales(res)
		for p, x := range normales {
			if np[p].SHA != x.SHA {
				_, data, _ := r.objeto(x.SHA)
				_ = r.escribir(r.Raiz+"/"+p, data)
			}
		}
		for p := range np {
			if _, ok := res[p]; !ok && !contiene(conf, p) {
				_ = c.Sh.FS.Borrar(c.Sh.Cred, r.Raiz+"/"+p, false)
			}
		}
		_ = r.guardarIndice(res)
		if len(conf) > 0 {
			_ = r.guardarRebase(e)
			for _, p := range conf {
				fmt.Fprintf(c.Out, "Auto-merging %s\nCONFLICT (content): Merge conflict in %s\n", p, p)
			}
			fmt.Fprintf(c.Err, "error: could not apply %s... %s\nhint: Resolve all conflicts manually, mark them as resolved with\nhint: \"git add/rm <conflicted_files>\", then run \"git rebase --continue\".\nhint: To abort and get back to the state before \"git rebase\", run \"git rebase --abort\".\n", sha[:7], primera)
			return 1
		}
		arbol, _ := r.arbolDe(res)
		nuevo, _ := r.guardarCommit(arbol, []string{head}, cm.Autor, committer, cm.Mensaje)
		_ = r.escribir(r.g("HEAD"), []byte(nuevo+"\n"))
		e.Pendientes = e.Pendientes[1:]
	}
	_, head := r.Head()
	_ = r.setRef("refs/heads/"+e.Rama, head)
	_ = r.escribir(r.g("HEAD"), []byte("ref: refs/heads/"+e.Rama+"\n"))
	_ = c.Sh.FS.Borrar(c.Sh.Cred, r.g("rebase-merge"), true)
	fmt.Fprintf(c.Out, "Successfully rebased and updated refs/heads/%s.\n", e.Rama)
	return 0
}

// --- tag / check-ignore ---

func gTag(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	if len(args) == 0 {
		ts := r.refs("refs/tags")
		var ns []string
		for n := range ts {
			ns = append(ns, n)
		}
		sort.Strings(ns)
		for _, n := range ns {
			fmt.Fprintln(c.Out, n)
		}
		return 0
	}
	_, head := r.Head()
	if r.ref("refs/tags/"+args[0]) != "" {
		return fatal(c, "tag '%s' already exists", args[0])
	}
	return b2c(r.setRef("refs/tags/"+args[0], head) == nil)
}

func gCheckIgnore(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	reglas := r.reglas()
	alguno := false
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		rel, _ := r.relativa(dir, a)
		if ignorado(reglas, rel) {
			fmt.Fprintln(c.Out, a)
			alguno = true
		}
	}
	if !alguno {
		return 1
	}
	return 0
}

// --- fontanería que usan las sondas ---

func gRevParse(c *shell.Ctx, dir string, args []string) int {
	r, err := abrir(c, dir)
	if err != nil {
		return fatal(c, "%v", err)
	}
	code := 0
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--is-bare-repository":
			fmt.Fprintln(c.Out, r.Bare)
		case "--show-toplevel":
			if r.Bare {
				return fatal(c, "this operation must be run in a work tree")
			}
			fmt.Fprintln(c.Out, r.Raiz)
		case "--git-dir":
			fmt.Fprintln(c.Out, r.GitDir)
		case "--abbrev-ref":
		case "-q", "--quiet", "--verify":
		case "--git-path":
			if i+1 < len(args) {
				fmt.Fprintln(c.Out, r.GitDir+"/"+args[i+1])
				i++
			}
		default:
			sha, err := r.resolver(a)
			if err != nil {
				code = 128
				if !contiene(args, "-q") && !contiene(args, "--quiet") {
					fmt.Fprintf(c.Err, "fatal: %v\n", err)
				}
				continue
			}
			if contiene(args, "--abbrev-ref") && a == "HEAD" {
				rama, _ := r.Head()
				fmt.Fprintln(c.Out, firstNo(rama, "HEAD"))
				continue
			}
			fmt.Fprintln(c.Out, sha)
		}
	}
	return code
}

func gSymbolicRef(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	h := r.ref("HEAD")
	ref, ok := strings.CutPrefix(h, "ref: ")
	if !ok {
		if !contiene(args, "-q") {
			return fatal(c, "ref HEAD is not a symbolic ref")
		}
		return 1
	}
	if contiene(args, "--short") {
		ref = strings.TrimPrefix(ref, "refs/heads/")
	}
	fmt.Fprintln(c.Out, ref)
	return 0
}

func gForEachRef(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	formato := "%(objectname) commit\t%(refname)"
	var prefijos []string
	for _, a := range args {
		if f, ok := strings.CutPrefix(a, "--format="); ok {
			formato = f
		} else if !strings.HasPrefix(a, "-") {
			prefijos = append(prefijos, strings.TrimSuffix(a, "/"))
		}
	}
	if len(prefijos) == 0 {
		prefijos = []string{"refs"}
	}
	todas := map[string]string{}
	for _, base := range []string{"refs/heads", "refs/remotes", "refs/tags"} {
		for n, sha := range r.refs(base) {
			todas[base+"/"+n] = sha
		}
	}
	var nombres []string
	for n := range todas {
		for _, p := range prefijos {
			if n == p || strings.HasPrefix(n, p+"/") {
				nombres = append(nombres, n)
				break
			}
		}
	}
	sort.Strings(nombres)
	for _, n := range nombres {
		sha := todas[n]
		arbol := ""
		if cm, err := r.leerCommit(sha); err == nil {
			arbol = cm.Arbol
		}
		rep := strings.NewReplacer("%(refname)", n, "%(refname:short)", corta(n), "%(objectname)", sha, "%(tree)", arbol, "%09", "\t")
		fmt.Fprintln(c.Out, rep.Replace(formato))
	}
	return 0
}

func corta(ref string) string {
	for _, p := range []string{"refs/heads/", "refs/tags/", "refs/remotes/"} {
		if s, ok := strings.CutPrefix(ref, p); ok {
			return s
		}
	}
	return ref
}

func gLsFiles(c *shell.Ctx, dir string, args []string) int {
	r, code := repo(c, dir)
	if code != 0 {
		return code
	}
	etapas := contiene(args, "-s") || contiene(args, "--stage")
	idx := r.indice()
	claves := make([]string, 0, len(idx))
	for k := range idx {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		e := idx[k]
		ruta, _, _ := strings.Cut(k, "\x00")
		if etapas {
			fmt.Fprintf(c.Out, "%s %s %d\t%s\n", e.Modo, e.SHA, e.Stage, ruta)
		} else if e.Stage <= 2 {
			if e.Stage == 0 || e.Stage == 2 {
				fmt.Fprintln(c.Out, ruta)
			}
		}
	}
	return 0
}

var _ = vfs.Home
