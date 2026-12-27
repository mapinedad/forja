package taller

import (
	"context"
	"path"
	"strings"
)

// SondaGit observa un repositorio Git del taller (como el jugador forja: Git rechaza los
// repositorios de otro usuario por seguridad, «dubious ownership»).
const SondaGit = "taller.git"

func gitDoc(ctx context.Context, ej Ejecutor, ruta string) (any, error) {
	run := func(args ...string) (string, int, error) {
		out, code, err := ej.Run(ctx, "forja", append([]string{"git", "-C", ruta}, args...)...)
		return string(out), code, err
	}
	bare, code, err := run("rev-parse", "--is-bare-repository")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	doc := map[string]any{"bare": strings.TrimSpace(bare) == "true"}
	rama, code, err := run("symbolic-ref", "-q", "--short", "HEAD")
	if err != nil {
		return nil, err
	}
	if code == 0 {
		doc["rama"] = strings.TrimSpace(rama)
	} else {
		doc["rama"] = ""
	}
	refs, _, err := run("for-each-ref", "--format=%(refname)%09%(objectname)%09%(tree)")
	if err != nil {
		return nil, err
	}
	ramas, remotas, etiquetas := map[string]any{}, map[string]any{}, map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(refs), "\n") {
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			continue
		}
		v := map[string]any{"commit": f[1], "arbol": f[2]}
		switch {
		case strings.HasPrefix(f[0], "refs/heads/"):
			ramas[strings.TrimPrefix(f[0], "refs/heads/")] = v
		case strings.HasPrefix(f[0], "refs/remotes/"):
			if !strings.HasSuffix(f[0], "/HEAD") {
				remotas[strings.TrimPrefix(f[0], "refs/remotes/")] = v
			}
		case strings.HasPrefix(f[0], "refs/tags/"):
			etiquetas[strings.TrimPrefix(f[0], "refs/tags/")] = v
		}
	}
	doc["ramas"], doc["remotas"], doc["etiquetas"] = ramas, remotas, etiquetas
	commits, mensajes := []any{}, []any{}
	if log, code, err := run("log", "--format=%H%x09%T%x09%P%x09%s", "-n", "50"); err != nil {
		return nil, err
	} else if code == 0 {
		for _, l := range strings.Split(strings.TrimSpace(log), "\n") {
			f := strings.SplitN(l, "\t", 4)
			if len(f) != 4 {
				continue
			}
			padres := 0
			if f[2] != "" {
				padres = len(strings.Fields(f[2]))
			}
			commits = append(commits, map[string]any{"commit": f[0], "arbol": f[1], "padres": float64(padres), "mensaje": f[3]})
			mensajes = append(mensajes, f[3])
		}
	}
	doc["commits"], doc["mensajes"], doc["num_commits"] = commits, mensajes, float64(len(commits))
	remotos := map[string]any{}
	if rv, _, err := run("remote", "-v"); err != nil {
		return nil, err
	} else {
		for _, l := range strings.Split(strings.TrimSpace(rv), "\n") {
			f := strings.Fields(l)
			if len(f) == 3 && f[2] == "(fetch)" {
				remotos[f[0]] = f[1]
			}
		}
	}
	doc["remotos"] = remotos
	if doc["bare"] == true {
		return doc, nil
	}
	seguidos := map[string]any{}
	if ls, _, err := run("ls-files", "-s"); err != nil {
		return nil, err
	} else {
		for _, l := range strings.Split(strings.TrimSpace(ls), "\n") {
			meta, p, ok := strings.Cut(l, "\t")
			f := strings.Fields(meta)
			if ok && len(f) == 3 && f[2] == "0" {
				seguidos[p] = f[1]
			}
		}
	}
	doc["seguidos"] = seguidos
	st, _, err := run("status", "--porcelain=v1", "--ignored", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	prep, mod, sin, ign, conf := map[string]any{}, map[string]any{}, map[string]any{}, map[string]any{}, map[string]any{}
	for _, l := range strings.Split(st, "\n") {
		if len(l) < 4 {
			continue
		}
		x, y, p := l[0], l[1], l[3:]
		switch {
		case x == '?' && y == '?':
			sin[p] = true
		case x == '!' && y == '!':
			ign[p] = true
		case x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D'):
			conf[p] = true
		default:
			if x != ' ' {
				prep[p] = string(x)
			}
			if y != ' ' {
				mod[p] = string(y)
			}
		}
	}
	doc["estado"] = map[string]any{"limpio": len(prep)+len(mod)+len(sin)+len(conf) == 0, "preparados": prep, "modificados": mod,
		"sin_seguimiento": sin, "ignorados": ign, "conflictos": conf}
	op := ""
	if _, code, err := run("rev-parse", "-q", "--verify", "MERGE_HEAD"); err != nil {
		return nil, err
	} else if code == 0 {
		op = "fusion"
	}
	if gp, code, err := run("rev-parse", "--git-path", "rebase-merge"); err == nil && code == 0 {
		p := strings.TrimSpace(gp)
		if !strings.HasPrefix(p, "/") {
			p = path.Join(ruta, p)
		}
		if out, code, _ := ej.Run(ctx, "forja", "stat", "-c", "%F", "--", p); code == 0 && strings.TrimSpace(string(out)) == "directory" {
			op = "rebase"
		}
	}
	doc["operacion"] = op
	return doc, nil
}
