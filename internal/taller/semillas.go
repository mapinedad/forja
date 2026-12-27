package taller

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// RepoSemilla describe de forma declarativa un repositorio Git inicial del escenario. Forja lo
// construye con una lista fija de órdenes git (argv constante; mensajes y nombres van como
// argumentos separados), en el taller real y en el emulado por igual.
type RepoSemilla struct {
	Ruta    string          `yaml:"ruta" json:"ruta"`
	Remoto  string          `yaml:"remoto,omitempty" json:"remoto,omitempty"`
	Commits []CommitSemilla `yaml:"commits" json:"commits"`
	Rama    string          `yaml:"rama,omitempty" json:"rama,omitempty"`
}

// CommitSemilla es un commit del repositorio semilla.
type CommitSemilla struct {
	Mensaje string `yaml:"mensaje" json:"mensaje"`
	// Rama en la que se hace el commit (se crea si no existe, a partir de Desde o de la actual).
	Rama  string `yaml:"rama,omitempty" json:"rama,omitempty"`
	Desde string `yaml:"desde,omitempty" json:"desde,omitempty"`
	// Archivos que se escriben (ruta relativa → contenido completo).
	Archivos map[string]string `yaml:"archivos,omitempty" json:"archivos,omitempty"`
	Borrar   []string          `yaml:"borrar,omitempty" json:"borrar,omitempty"`
	// SoloRemoto: el commit lo sube «un compañero»: queda en el remoto y el repositorio local
	// vuelve atrás (como si aún no se hubiera hecho pull).
	SoloRemoto bool `yaml:"solo_remoto,omitempty" json:"solo_remoto,omitempty"`
}

// Paso es una acción de siembra: escribir archivos o ejecutar una orden fija como forja.
type Paso struct {
	Archivos map[string]string // ruta absoluta → contenido (propietario forja, 0644)
	Argv     []string
	Env      []string
}

// Autor fijo de los commits semilla: con fechas fijas, los hashes son reproducibles.
const (
	AutorSemilla = "Forja"
	EmailSemilla = "forja@forja.invalid"
)

var (
	reRamaSemilla = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,39}$`)
	inicioSemilla = time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
)

// ValidarRepo comprueba una semilla (contenido no confiable).
func ValidarRepo(r RepoSemilla, rutaValida func(string) bool) []string {
	var errs []string
	if !rutaValida(r.Ruta) || !strings.HasPrefix(r.Ruta, "/home/forja/") {
		errs = append(errs, fmt.Sprintf("repositorio %q: la ruta debe estar dentro de /home/forja", r.Ruta))
	}
	if r.Remoto != "" && (!rutaValida(r.Remoto) || !strings.HasPrefix(r.Remoto, "/home/forja/") || strings.HasPrefix(r.Remoto+"/", r.Ruta+"/")) {
		errs = append(errs, fmt.Sprintf("repositorio %q: remoto %q inválido (dentro de /home/forja y fuera del repositorio)", r.Ruta, r.Remoto))
	}
	if len(r.Commits) == 0 || len(r.Commits) > 20 {
		errs = append(errs, fmt.Sprintf("repositorio %q: entre 1 y 20 commits", r.Ruta))
	}
	if r.Rama != "" && !reRamaSemilla.MatchString(r.Rama) {
		errs = append(errs, fmt.Sprintf("repositorio %q: rama %q inválida", r.Ruta, r.Rama))
	}
	for i, c := range r.Commits {
		if strings.TrimSpace(c.Mensaje) == "" || len(c.Mensaje) > 200 || strings.ContainsAny(c.Mensaje, "\n\x00") {
			errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: mensaje vacío, largo o con saltos de línea", r.Ruta, i))
		}
		if c.Desde != "" && (!reRamaSemilla.MatchString(c.Desde) || c.Rama == "") {
			errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: desde %q inválido (exige rama)", r.Ruta, i, c.Desde))
		}
		if c.Rama != "" && !reRamaSemilla.MatchString(c.Rama) {
			errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: rama %q inválida", r.Ruta, i, c.Rama))
		}
		if c.SoloRemoto && r.Remoto == "" {
			errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: solo_remoto exige remoto", r.Ruta, i))
		}
		for p := range c.Archivos {
			if !relativaValida(p) {
				errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: ruta %q inválida", r.Ruta, i, p))
			}
		}
		for _, p := range c.Borrar {
			if !relativaValida(p) {
				errs = append(errs, fmt.Sprintf("repositorio %q, commit %d: ruta %q inválida", r.Ruta, i, p))
			}
		}
	}
	return errs
}

func relativaValida(p string) bool {
	return p != "" && !strings.HasPrefix(p, "/") && path.Clean(p) == p && !strings.HasPrefix(p, "..") &&
		p != ".git" && !strings.HasPrefix(p, ".git/") && !strings.ContainsAny(p, "\x00\n")
}

// Pasos traduce la semilla a la secuencia de acciones que ejecutan el modo real y el emulado.
func Pasos(r RepoSemilla) []Paso {
	git := func(args ...string) []string { return append([]string{"git", "-C", r.Ruta}, args...) }
	var pasos []Paso
	pasos = append(pasos, Paso{Argv: []string{"git", "init", "-q", "-b", "main", r.Ruta}})
	actual := "main"
	existen := map[string]bool{"main": true}
	var orden []string
	orden = append(orden, "main")
	n := 0
	commit := func(c CommitSemilla) {
		archivos := map[string]string{}
		for p, v := range c.Archivos {
			archivos[r.Ruta+"/"+p] = v
		}
		if len(archivos) > 0 {
			pasos = append(pasos, Paso{Archivos: archivos})
		}
		borrar := append([]string(nil), c.Borrar...)
		sort.Strings(borrar)
		for _, p := range borrar {
			pasos = append(pasos, Paso{Argv: git("rm", "-q", "--", p)})
		}
		pasos = append(pasos, Paso{Argv: git("add", "-A")})
		f := inicioSemilla.Add(time.Duration(n) * time.Hour).Format(time.RFC3339)
		n++
		pasos = append(pasos, Paso{Argv: git("commit", "-q", "-m", c.Mensaje), Env: []string{
			"GIT_AUTHOR_NAME=" + AutorSemilla, "GIT_AUTHOR_EMAIL=" + EmailSemilla, "GIT_AUTHOR_DATE=" + f,
			"GIT_COMMITTER_NAME=" + AutorSemilla, "GIT_COMMITTER_EMAIL=" + EmailSemilla, "GIT_COMMITTER_DATE=" + f,
		}})
	}
	cambiar := func(rama, desde string) {
		if rama == "" || rama == actual {
			return
		}
		if existen[rama] {
			pasos = append(pasos, Paso{Argv: git("switch", "-q", rama)})
		} else {
			argv := git("switch", "-q", "-c", rama)
			if desde != "" {
				argv = append(argv, desde)
			}
			pasos = append(pasos, Paso{Argv: argv})
			existen[rama] = true
			orden = append(orden, rama)
		}
		actual = rama
	}
	var remotos []CommitSemilla
	for _, c := range r.Commits {
		if c.SoloRemoto {
			remotos = append(remotos, c)
			continue
		}
		cambiar(c.Rama, c.Desde)
		commit(c)
	}
	if r.Remoto != "" {
		pasos = append(pasos, Paso{Argv: []string{"git", "init", "-q", "--bare", "-b", "main", r.Remoto}})
		pasos = append(pasos, Paso{Argv: git("remote", "add", "origin", r.Remoto)})
		for _, rama := range orden {
			pasos = append(pasos, Paso{Argv: git("push", "-q", "-u", "origin", rama)})
		}
		for _, c := range remotos {
			cambiar(c.Rama, c.Desde)
			commit(c)
			pasos = append(pasos, Paso{Argv: git("push", "-q", "origin", actual)})
			pasos = append(pasos, Paso{Argv: git("reset", "-q", "--hard", "HEAD~1")})
		}
	}
	final := r.Rama
	if final == "" {
		final = "main"
	}
	cambiar(final, "")
	return pasos
}
