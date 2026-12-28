package shell

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// Repositorio simulado de paquetes (P-010). Solo se modelan los paquetes que usan las misiones;
// las versiones reales dependen del espejo de Debian, así que el emulador no muestra ninguna.
var repoSimulado = map[string]struct {
	desc     string
	comandos []string
}{
	"tree":    {"displays an indented directory tree, in color", []string{"tree"}},
	"nano":    {"small, friendly text editor inspired by Pico", []string{"nano"}},
	"htop":    {"interactive processes viewer", nil},
	"jq":      {"lightweight and flexible command-line JSON processor", nil},
	"curl":    {"command line tool for transferring data with URL syntax", nil},
	"git":     {"fast, scalable, distributed revision control system", nil},
	"less":    {"pager program similar to more", nil},
	"cowsay":  {"configurable talking cow", nil},
	"sl":      {"Correct you if you type `sl' by mistake", nil},
	"tmux":    {"terminal multiplexer", nil},
	"python3": {"interactive high-level object-oriented language (default python3 version)", nil},
}

// paquetesIniciales son los que trae la imagen del taller (images/taller/Dockerfile) y modela el emulador.
var paquetesIniciales = []string{"nano", "jq", "curl", "git", "less"}

// comandoDePaquete indica qué órdenes dependen de que su paquete esté instalado.
var comandoDePaquete = map[string]string{"tree": "tree", "nano": "nano", "vi": "nano", "vim": "nano"}

func (s *Sistema) iniciarPaquetes() {
	s.instalados = map[string]bool{}
	for _, p := range paquetesIniciales {
		s.instalados[p] = true
	}
}

// Disponible indica si una orden Go está instalada (las que dependen de un paquete).
func (s *Sistema) Disponible(nombre string) bool {
	if p, ok := comandoDePaquete[nombre]; ok {
		return s.instalados[p]
	}
	return true
}

// Paquetes registra apt, apt-get, dpkg y tree.
func Paquetes(m map[string]Comando) {
	m["apt"] = cApt
	m["apt-get"] = cApt
	m["dpkg"] = cDpkg
	m["tree"] = cTree
}

func cApt(c *Ctx) int {
	o, ok := conOpciones(c, "", map[string]rune{"yes": 'y', "assume-yes": 'y', "installed": 0, "quiet": 'q'}, "yq")
	if !ok {
		return 100
	}
	if len(o.pos) == 0 {
		fmt.Fprintln(c.Out, "apt [emulado]\nUsage: apt [options] command\n\nMost used commands:\n  list - list packages based on package names\n  search - search in package descriptions\n  show - show package details\n  install - install packages\n  remove - remove packages\n  update - update list of available packages")
		return 0
	}
	sis := c.Sh.Sis
	sub, pkgs := o.pos[0], o.pos[1:]
	root := c.Sh.Cred.UID == 0
	sinRoot := func() int {
		fmt.Fprintln(c.Err, "E: Could not open lock file /var/lib/dpkg/lock-frontend - open (13: Permission denied)")
		fmt.Fprintln(c.Err, "E: Unable to acquire the dpkg frontend lock (/var/lib/dpkg/lock-frontend), are you root?")
		return 100
	}
	switch sub {
	case "update":
		if !root {
			fmt.Fprintln(c.Err, "E: Could not open lock file /var/lib/apt/lists/lock - open (13: Permission denied)")
			return 100
		}
		fmt.Fprintln(c.Out, "[emulador] Se descargan los índices de deb.debian.org (trixie, trixie-updates, trixie-security)")
		fmt.Fprintln(c.Out, "Reading package lists... Done")
		sis.listas = true
		return 0
	case "install", "reinstall":
		if !root {
			return sinRoot()
		}
		if len(pkgs) == 0 {
			fmt.Fprintln(c.Out, "0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.")
			return 0
		}
		fmt.Fprintln(c.Out, "Reading package lists... Done\nBuilding dependency tree... Done")
		var nuevos []string
		for _, p := range pkgs {
			if _, existe := repoSimulado[p]; !existe || !sis.listas {
				fmt.Fprintf(c.Err, "E: Unable to locate package %s\n", p)
				return 100
			}
			if sis.instalados[p] {
				fmt.Fprintf(c.Out, "%s is already the newest version.\n", p)
				continue
			}
			nuevos = append(nuevos, p)
		}
		if len(nuevos) > 0 {
			fmt.Fprintf(c.Out, "The following NEW packages will be installed:\n  %s\n", strings.Join(nuevos, " "))
		}
		fmt.Fprintf(c.Out, "0 upgraded, %d newly installed, 0 to remove and 0 not upgraded.\n", len(nuevos))
		for _, p := range nuevos {
			fmt.Fprintf(c.Out, "Setting up %s ... [emulador]\n", p)
			sis.instalados[p] = true
		}
		return 0
	case "remove", "purge":
		if !root {
			return sinRoot()
		}
		fmt.Fprintln(c.Out, "Reading package lists... Done\nBuilding dependency tree... Done")
		var quitar []string
		for _, p := range pkgs {
			if !sis.instalados[p] {
				fmt.Fprintf(c.Out, "Package '%s' is not installed, so not removed\n", p)
				continue
			}
			quitar = append(quitar, p)
		}
		if len(quitar) > 0 {
			fmt.Fprintf(c.Out, "The following packages will be REMOVED:\n  %s\n", strings.Join(quitar, " "))
		}
		fmt.Fprintf(c.Out, "0 upgraded, 0 newly installed, %d to remove and 0 not upgraded.\n", len(quitar))
		for _, p := range quitar {
			fmt.Fprintf(c.Out, "Removing %s ... [emulador]\n", p)
			delete(sis.instalados, p)
		}
		return 0
	case "list":
		fmt.Fprintln(c.Out, "Listing... Done")
		var ns []string
		for p := range repoSimulado {
			if o.larga("installed") && !sis.instalados[p] {
				continue
			}
			if len(pkgs) > 0 && !coincide(pkgs[0], p) {
				continue
			}
			ns = append(ns, p)
		}
		sort.Strings(ns)
		for _, p := range ns {
			marca := ""
			if sis.instalados[p] {
				marca = " [installed]"
			}
			fmt.Fprintf(c.Out, "%s/trixie [emulado] amd64%s\n", p, marca)
		}
		return 0
	case "search":
		if len(pkgs) == 0 {
			fmt.Fprintln(c.Err, "E: You must give at least one search pattern")
			return 100
		}
		var ns []string
		for p, d := range repoSimulado {
			if strings.Contains(p, pkgs[0]) || strings.Contains(d.desc, pkgs[0]) {
				ns = append(ns, p)
			}
		}
		sort.Strings(ns)
		for _, p := range ns {
			fmt.Fprintf(c.Out, "%s/trixie [emulado] amd64\n  %s\n\n", p, repoSimulado[p].desc)
		}
		return 0
	case "show":
		for _, p := range pkgs {
			d, ok := repoSimulado[p]
			if !ok {
				fmt.Fprintf(c.Err, "E: No packages found\n")
				return 100
			}
			fmt.Fprintf(c.Out, "Package: %s\nVersion: [emulado]\nDescription: %s\n\n", p, d.desc)
		}
		return 0
	case "upgrade", "full-upgrade", "autoremove":
		if !root {
			return sinRoot()
		}
		fmt.Fprintln(c.Out, "0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.")
		return 0
	}
	fmt.Fprintf(c.Err, "E: Invalid operation %s\n", sub)
	return 100
}

func cDpkg(c *Ctx) int {
	if len(c.Args) >= 2 && c.Args[1] == "-l" {
		var ns []string
		for p := range c.Sh.Sis.instalados {
			ns = append(ns, p)
		}
		sort.Strings(ns)
		fmt.Fprintln(c.Out, "Desired=Unknown/Install/Remove/Purge/Hold\n||/ Name   Version     Description")
		for _, p := range ns {
			if len(c.Args) > 2 && !coincide(c.Args[2], p) {
				continue
			}
			fmt.Fprintf(c.Out, "ii  %-6s [emulado]  %s\n", p, repoSimulado[p].desc)
		}
		return 0
	}
	c.Errf("[emulador] solo se emula dpkg -l")
	return 2
}

func cTree(c *Ctx) int {
	raiz := "."
	for _, a := range c.Args[1:] {
		if !strings.HasPrefix(a, "-") {
			raiz = a
		}
	}
	base := c.Abs(raiz)
	i, err := c.Sh.FS.Stat(c.Sh.Cred, base)
	if err != nil || !i.Dir {
		fmt.Fprintf(c.Out, "%s  [error opening dir]\n\n0 directories, 0 files\n", raiz)
		return 2
	}
	fmt.Fprintln(c.Out, raiz)
	dirs, files := 0, 0
	var rec func(p, pref string, prof int)
	rec = func(p, pref string, prof int) {
		if prof > 32 {
			return
		}
		l, err := c.Sh.FS.Listar(c.Sh.Cred, p)
		if err != nil {
			return
		}
		var vis []vfs.Info
		for _, x := range l {
			if !strings.HasPrefix(x.Nombre, ".") {
				vis = append(vis, x)
			}
		}
		for k, x := range vis {
			rama, sig := "├── ", "│   "
			if k == len(vis)-1 {
				rama, sig = "└── ", "    "
			}
			fmt.Fprintln(c.Out, pref+rama+x.Nombre)
			if x.Dir {
				dirs++
				rec(p+"/"+x.Nombre, pref+sig, prof+1)
			} else {
				files++
			}
		}
	}
	rec(base, "", 0)
	fd, ff := "directories", "files"
	if dirs == 1 {
		fd = "directory"
	}
	if files == 1 {
		ff = "file"
	}
	fmt.Fprintf(c.Out, "\n%d %s, %d %s\n", dirs, fd, files, ff)
	return 0
}
