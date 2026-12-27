// Package docker emula un subconjunto de la CLI de Docker sobre estado en memoria.
// No ejecuta nada real. Lo que emula y lo que no está en docs/EMULADOR.md.
package docker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/sim"
	"github.com/mapinedad/forja/internal/limits"
)

// LabelMision es la etiqueta de propiedad que pone Forja en lo que crea.
const LabelMision = "io.github.mapinedad.forja.mision"

// Imagen es una imagen conocida por el registro emulado.
type Imagen struct {
	Repo         string
	Tag          string
	Digest       string
	Entrypoint   []string
	Cmd          []string
	ExposedPorts []string
	Env          []string
	StopSignal   string
	Logs         []string
	// Servidores son los comandos que dejan el contenedor en ejecución (p. ej. nginx).
	// Con otro comando el contenedor termina, como en Docker real.
	Servidores []string
	// ErrorExec es el prefijo con que el ENTRYPOINT informa de que no pudo ejecutar el comando
	// (salida real capturada en test/golden/docker-comandos).
	ErrorExec string
	local     bool
}

// Ref devuelve repo:tag.
func (i *Imagen) Ref() string { return i.Repo + ":" + i.Tag }

type binding struct {
	HostIP   string
	HostPort string
	Port     int
	Proto    string
}

// Contenedor emulado.
type Contenedor struct {
	ID         string
	Nombre     string
	ImagenRef  string
	img        *Imagen
	Creado     time.Time
	Iniciado   time.Time
	Finalizado time.Time
	Estado     string // created, running, exited
	ExitCode   int
	Puertos    []binding
	Env        []string
	Cmd        []string
	AutoRemove bool
	Labels     map[string]string
	salida     []string // lo que escribió el proceso principal (docker logs)
}

// terminar decide qué pasa al arrancar con el comando efectivo: si el contenedor sigue en
// ejecución o, si termina, con qué código y qué escribe. Casos comparados con la salida real
// en test/golden/docker-comandos; el resto se documenta en docs/EMULADOR.md.
func (c *Contenedor) terminar() (sigue bool, code int, salida []string) {
	cmd := c.cmd()
	if len(cmd) == 0 {
		return true, 0, c.img.Logs
	}
	for _, s := range c.img.Servidores {
		if cmd[0] == s {
			return true, 0, c.img.Logs
		}
	}
	switch cmd[0] {
	case "echo":
		return false, 0, []string{strings.Join(cmd[1:], " ")}
	case "sh", "ash", "true":
		// Sin terminal (-it), el shell no tiene nada que leer y termina.
		return false, 0, nil
	}
	if len(cmd[0]) >= 2 && cmd[0][0] == '-' && !strings.ContainsRune("-acl", rune(cmd[0][1])) {
		// `exec "$@"` del ENTRYPOINT recibe una opción: suele ser una opción de docker run
		// escrita después de la imagen.
		return false, 2, []string{c.img.ErrorExec + "illegal option -" + string(cmd[0][1])}
	}
	return false, 127, []string{c.img.ErrorExec + cmd[0] + ": not found"}
}

// Docker es el daemon emulado.
type Docker struct {
	clock    *sim.Clock
	rng      *sim.RNG
	registro map[string]*Imagen // repo:tag -> imagen descargable
	conts    []*Contenedor
}

// New crea un daemon vacío.
func New(c *sim.Clock, r *sim.RNG) *Docker {
	return &Docker{clock: c, rng: r, registro: map[string]*Imagen{}}
}

// Registrar añade una imagen al registro emulado (descargable con pull/run).
func (d *Docker) Registrar(img *Imagen) { d.registro[img.Ref()] = img }

// Resultado de un comando.
type Resultado struct {
	Out  string
	Code int
}

func ok(s string) Resultado { return Resultado{Out: s} }
func fallo(code int, f string, a ...any) Resultado {
	return Resultado{Out: fmt.Sprintf(f, a...) + "\n", Code: code}
}

// Exec ejecuta `docker ARGS...`.
func (d *Docker) Exec(args []string) Resultado {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		return ok(ayuda)
	}
	cmd, rest := args[0], args[1:]
	// Alias de los comandos de gestión: docker container ls, docker image ls...
	if cmd == "container" && len(rest) > 0 {
		switch rest[0] {
		case "ls", "list":
			return d.ps(rest[1:])
		case "run", "create", "start", "stop", "rm", "logs", "inspect":
			cmd, rest = rest[0], rest[1:]
		default:
			return fallo(1, "docker container %s: no implementado en el emulador", rest[0])
		}
	} else if cmd == "image" && len(rest) > 0 {
		switch rest[0] {
		case "ls", "list":
			return d.images(rest[1:])
		case "pull":
			cmd, rest = "pull", rest[1:]
		default:
			return fallo(1, "docker image %s: no implementado en el emulador", rest[0])
		}
	}
	switch cmd {
	case "run":
		return d.run(rest, true)
	case "create":
		return d.run(rest, false)
	case "start":
		return d.startStop(rest, true)
	case "stop":
		return d.startStop(rest, false)
	case "rm":
		return d.rm(rest)
	case "ps":
		return d.ps(rest)
	case "logs":
		return d.logs(rest)
	case "inspect":
		return d.inspect(rest)
	case "images":
		return d.images(rest)
	case "pull":
		return d.pull(rest)
	case "version":
		return ok("Client: Forja (emulador de Docker)\nServer: Forja (emulador de Docker)\n")
	}
	return fallo(1, "docker: '%s' no es un comando del emulador.\nComandos disponibles: run, create, start, stop, rm, ps, logs, inspect, images, pull.", cmd)
}

const ayuda = `Uso:  docker COMANDO

Comandos que implementa el emulador de Forja (subconjunto de la CLI real):
  run       Crea y arranca un contenedor   (-d, --name, -p, -e, --rm)
  create    Crea un contenedor sin arrancarlo
  start     Arranca contenedores detenidos
  stop      Detiene contenedores en ejecución
  rm        Elimina contenedores (-f fuerza)
  ps        Lista contenedores (-a todos, -q solo IDs)
  logs      Muestra la salida de un contenedor
  inspect   Muestra la configuración y el estado en JSON
  images    Lista imágenes locales
  pull      Descarga una imagen del registro emulado
`

var runFlags = []sim.FlagSpec{
	{Names: []string{"-d", "--detach"}},
	{Names: []string{"--name"}, Value: true},
	{Names: []string{"-p", "--publish"}, Value: true},
	{Names: []string{"-e", "--env"}, Value: true},
	{Names: []string{"--rm"}},
	{Names: []string{"-i", "--interactive"}},
	{Names: []string{"-t", "--tty"}},
	{Names: []string{"-l", "--label"}, Value: true},
}

func (d *Docker) resolverImagen(ref string) (*Imagen, string, bool) {
	r := ref
	r = strings.TrimPrefix(r, "docker.io/")
	r = strings.TrimPrefix(r, "library/")
	repo, digest, hasDigest := strings.Cut(r, "@")
	if !strings.Contains(repo, ":") && !hasDigest {
		repo += ":latest"
	}
	for _, img := range d.registro {
		if hasDigest {
			name := repo
			if i := strings.LastIndex(name, ":"); i > 0 && !strings.Contains(name[i:], "/") {
				name = name[:i]
			}
			if img.Repo == name && img.Digest == digest {
				return img, ref, true
			}
			continue
		}
		if img.Ref() == repo {
			return img, ref, true
		}
	}
	return nil, ref, false
}

func (d *Docker) asegurarImagen(ref string) (*Imagen, string, Resultado) {
	img, _, found := d.resolverImagen(ref)
	if !found {
		name := strings.Split(strings.Split(ref, "@")[0], ":")[0]
		return nil, "", fallo(125, "Unable to find image '%s' locally\ndocker: Error response from daemon: pull access denied for %s, repository does not exist or may require 'docker login'.\n[emulador] Solo existen las imágenes de las misiones (p. ej. nginx:1.30-alpine). Revisa el nombre y la etiqueta.", ref, name)
	}
	if img.local {
		return img, "", Resultado{}
	}
	img.local = true
	return img, fmt.Sprintf("Unable to find image '%s' locally\n%s: Pulling from library/%s\nDigest: %s\nStatus: Downloaded newer image for %s\n", ref, img.Tag, img.Repo, img.Digest, img.Ref()), Resultado{}
}

func parsePuerto(spec string) (binding, error) {
	b := binding{Proto: "tcp"}
	s := spec
	if p, proto, ok := strings.Cut(s, "/"); ok {
		if proto != "tcp" && proto != "udp" {
			return b, fmt.Errorf("protocolo inválido %q", proto)
		}
		s, b.Proto = p, proto
	}
	parts := strings.Split(s, ":")
	var host, cont string
	switch len(parts) {
	case 1:
		cont = parts[0]
	case 2:
		host, cont = parts[0], parts[1]
	case 3:
		b.HostIP, host, cont = parts[0], parts[1], parts[2]
	default:
		return b, fmt.Errorf("especificación de puerto inválida %q", spec)
	}
	c, err := strconv.Atoi(cont)
	if err != nil || c < 1 || c > 65535 {
		return b, fmt.Errorf("puerto de contenedor inválido %q", cont)
	}
	b.Port = c
	if host != "" {
		h, err := strconv.Atoi(host)
		if err != nil || h < 1 || h > 65535 {
			return b, fmt.Errorf("puerto de host inválido %q", host)
		}
	}
	b.HostPort = host
	return b, nil
}

func (d *Docker) run(args []string, arrancar bool) Resultado {
	f, err := sim.Parse(args, runFlags, true)
	if err != nil {
		return fallo(125, "docker: %v", err)
	}
	if len(f.Args) == 0 {
		return fallo(125, "docker: \"docker run\" requires at least 1 argument.\nUso: docker run [OPCIONES] IMAGEN [COMANDO] [ARG...]")
	}
	if len(d.conts) >= limits.MaxContenedores {
		return fallo(125, "docker: [emulador] límite de %d contenedores alcanzado; elimina algunos con docker rm", limits.MaxContenedores)
	}
	nombre := f.Get("--name", "")
	if nombre != "" {
		if c := d.buscar(nombre); c != nil {
			return fallo(125, "docker: Error response from daemon: Conflict. The container name \"/%s\" is already in use by container \"%s\". You have to remove (or rename) that container to be able to reuse that name.", nombre, c.ID)
		}
		if !nombreValido(nombre) {
			return fallo(125, "docker: Error response from daemon: Invalid container name (%s), only [a-zA-Z0-9][a-zA-Z0-9_.-] are allowed.", nombre)
		}
	} else {
		nombre = "forja_" + d.rng.Kube(6)
	}
	var puertos []binding
	for _, p := range f.All("--publish") {
		b, err := parsePuerto(p)
		if err != nil {
			return fallo(125, "docker: %v", err)
		}
		puertos = append(puertos, b)
	}
	env := append([]string{}, f.All("--env")...)
	labels := map[string]string{}
	for _, l := range f.All("--label") {
		k, v, _ := strings.Cut(l, "=")
		labels[k] = v
	}
	img, salidaPull, res := d.asegurarImagen(f.Args[0])
	if img == nil {
		return res
	}
	c := &Contenedor{
		ID: d.rng.Hex(64), Nombre: nombre, ImagenRef: f.Args[0], img: img,
		Creado: d.clock.Now(), Estado: "created", Puertos: puertos, Env: env,
		Cmd: f.Args[1:], AutoRemove: f.Bool("--rm"), Labels: labels,
	}
	if !arrancar {
		d.conts = append(d.conts, c)
		return ok(salidaPull + c.ID + "\n")
	}
	if r := d.arrancar(c); r.Code != 0 {
		// Docker crea el contenedor aunque falle el arranque.
		d.conts = append(d.conts, c)
		return Resultado{Out: salidaPull + r.Out, Code: r.Code}
	}
	d.conts = append(d.conts, c)
	if f.Bool("--detach") {
		return ok(salidaPull + c.ID + "\n")
	}
	if c.Estado == "exited" {
		// Primer plano con un comando que termina: docker run muestra su salida y
		// devuelve su código de salida.
		out := salidaPull
		for _, l := range c.salida {
			out += l + "\n"
		}
		code := c.ExitCode
		if c.AutoRemove {
			d.quitar(c)
		}
		return Resultado{Out: out, Code: code}
	}
	// Primer plano: el emulador no puede bloquear la terminal. Simula Ctrl+C.
	var b strings.Builder
	b.WriteString(salidaPull)
	for _, l := range img.Logs {
		b.WriteString(l + "\n")
	}
	b.WriteString("^C\n[emulador] Sin -d el contenedor corre en primer plano y ocupa la terminal. Se simuló Ctrl+C: el contenedor se detuvo.\n")
	c.Estado, c.ExitCode, c.Finalizado = "exited", 0, d.clock.Now()
	if c.AutoRemove {
		d.quitar(c)
	}
	return ok(b.String())
}

func nombreValido(n string) bool {
	if n == "" || len(n) > 128 {
		return false
	}
	for i, r := range n {
		alnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if i == 0 && !alnum {
			return false
		}
		if !alnum && r != '_' && r != '.' && r != '-' {
			return false
		}
	}
	return true
}

func (d *Docker) arrancar(c *Contenedor) Resultado {
	for i := range c.Puertos {
		p := &c.Puertos[i]
		hp := p.HostPort
		if hp == "" {
			hp = strconv.Itoa(32768 + len(d.conts) + i)
		}
		for _, o := range d.conts {
			if o == c || o.Estado != "running" {
				continue
			}
			for _, op := range o.Puertos {
				if op.HostPort == hp && op.Proto == p.Proto {
					return fallo(125, "docker: Error response from daemon: driver failed programming external connectivity on endpoint %s (%s): Bind for 0.0.0.0:%s failed: port is already allocated.", c.Nombre, c.ID[:12], hp)
				}
			}
		}
	}
	c.Estado, c.ExitCode = "running", 0
	c.Iniciado = d.clock.Now()
	c.Finalizado = time.Time{}
	sigue, code, salida := c.terminar()
	c.salida = salida
	if !sigue {
		c.Estado, c.ExitCode, c.Finalizado = "exited", code, d.clock.Now()
	}
	return Resultado{}
}

func (d *Docker) buscar(ref string) *Contenedor {
	ref = strings.TrimPrefix(ref, "/")
	for _, c := range d.conts {
		if c.Nombre == ref || c.ID == ref || (len(ref) >= 4 && strings.HasPrefix(c.ID, ref)) {
			return c
		}
	}
	return nil
}

func (d *Docker) quitar(c *Contenedor) {
	for i, o := range d.conts {
		if o == c {
			d.conts = append(d.conts[:i], d.conts[i+1:]...)
			return
		}
	}
}

func (d *Docker) startStop(args []string, start bool) Resultado {
	f, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-t", "--time"}, Value: true}}, false)
	if err != nil {
		return fallo(1, "docker: %v", err)
	}
	if len(f.Args) == 0 {
		return fallo(1, "docker: requires at least 1 argument.")
	}
	var b strings.Builder
	code := 0
	for _, ref := range f.Args {
		c := d.buscar(ref)
		if c == nil {
			b.WriteString(fmt.Sprintf("Error response from daemon: No such container: %s\n", ref))
			code = 1
			continue
		}
		if start {
			if c.Estado != "running" {
				if r := d.arrancar(c); r.Code != 0 {
					b.WriteString(r.Out)
					code = 1
					continue
				}
			}
		} else if c.Estado == "running" {
			c.Estado, c.Finalizado = "exited", d.clock.Now()
			c.ExitCode = 0
			if c.AutoRemove {
				d.quitar(c)
			}
		}
		b.WriteString(ref + "\n")
	}
	return Resultado{Out: b.String(), Code: code}
}

func (d *Docker) rm(args []string) Resultado {
	f, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-f", "--force"}}, {Names: []string{"-v", "--volumes"}}}, false)
	if err != nil {
		return fallo(1, "docker: %v", err)
	}
	if len(f.Args) == 0 {
		return fallo(1, "docker: \"docker rm\" requires at least 1 argument.")
	}
	var b strings.Builder
	code := 0
	for _, ref := range f.Args {
		c := d.buscar(ref)
		if c == nil {
			b.WriteString(fmt.Sprintf("Error response from daemon: No such container: %s\n", ref))
			code = 1
			continue
		}
		if c.Estado == "running" && !f.Bool("--force") {
			b.WriteString(fmt.Sprintf("Error response from daemon: cannot remove container \"/%s\": container is running: stop the container before removing or force remove\n", c.Nombre))
			code = 1
			continue
		}
		d.quitar(c)
		b.WriteString(ref + "\n")
	}
	return Resultado{Out: b.String(), Code: code}
}

func (d *Docker) ps(args []string) Resultado {
	f, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-a", "--all"}}, {Names: []string{"-q", "--quiet"}}}, false)
	if err != nil {
		return fallo(1, "docker: %v", err)
	}
	now := d.clock.Now()
	filas := [][]string{{"CONTAINER ID", "IMAGE", "COMMAND", "CREATED", "STATUS", "PORTS", "NAMES"}}
	var ids []string
	for i := len(d.conts) - 1; i >= 0; i-- {
		c := d.conts[i]
		if c.Estado != "running" && !f.Bool("--all") {
			continue
		}
		ids = append(ids, c.ID[:12])
		estado := ""
		switch c.Estado {
		case "running":
			estado = "Up " + sim.Humano(now.Sub(c.Iniciado))
		case "exited":
			estado = fmt.Sprintf("Exited (%d) %s ago", c.ExitCode, sim.Humano(now.Sub(c.Finalizado)))
		default:
			estado = "Created"
		}
		filas = append(filas, []string{c.ID[:12], c.ImagenRef, comando(c), sim.Humano(now.Sub(c.Creado)) + " ago", estado, puertosTexto(c), c.Nombre})
	}
	if f.Bool("--quiet") {
		if len(ids) == 0 {
			return ok("")
		}
		return ok(strings.Join(ids, "\n") + "\n")
	}
	return ok(sim.Tabla(filas))
}

func comando(c *Contenedor) string {
	parts := append(append([]string{}, c.img.Entrypoint...), c.cmd()...)
	s := "\"" + strings.Join(parts, " ")
	if len(s) > 20 {
		s = s[:20] + "…"
	}
	return s + "\""
}

func (c *Contenedor) cmd() []string {
	if len(c.Cmd) > 0 {
		return c.Cmd
	}
	return c.img.Cmd
}

func puertosTexto(c *Contenedor) string {
	if c.Estado != "running" {
		return ""
	}
	var ps []string
	for _, p := range c.Puertos {
		ps = append(ps, fmt.Sprintf("0.0.0.0:%s->%d/%s, [::]:%s->%d/%s", p.HostPort, p.Port, p.Proto, p.HostPort, p.Port, p.Proto))
	}
	return strings.Join(ps, ", ")
}

func (d *Docker) logs(args []string) Resultado {
	f, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-f", "--follow"}}, {Names: []string{"--tail", "-n"}, Value: true}}, false)
	if err != nil {
		return fallo(1, "docker: %v", err)
	}
	if len(f.Args) != 1 {
		return fallo(1, "docker: \"docker logs\" requires exactly 1 argument.")
	}
	c := d.buscar(f.Args[0])
	if c == nil {
		return fallo(1, "Error response from daemon: No such container: %s", f.Args[0])
	}
	if c.Iniciado.IsZero() {
		return ok("")
	}
	out := ""
	for _, l := range c.salida {
		out += l + "\n"
	}
	if f.Bool("--follow") {
		out += "[emulador] --follow no se emula: se muestra la salida acumulada.\n"
	}
	return ok(out)
}

func (d *Docker) images(args []string) Resultado {
	if _, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-a", "--all"}}}, false); err != nil {
		return fallo(1, "docker: %v", err)
	}
	filas := [][]string{{"REPOSITORY", "TAG", "IMAGE ID", "CREATED", "SIZE"}}
	refs := make([]string, 0)
	for r, img := range d.registro {
		if img.local {
			refs = append(refs, r)
		}
	}
	sort.Strings(refs)
	for _, r := range refs {
		img := d.registro[r]
		filas = append(filas, []string{img.Repo, img.Tag, strings.TrimPrefix(img.Digest, "sha256:")[:12], "—", "—"})
	}
	return ok(sim.Tabla(filas))
}

func (d *Docker) pull(args []string) Resultado {
	if len(args) != 1 {
		return fallo(1, "docker: \"docker pull\" requires exactly 1 argument.")
	}
	img, _, found := d.resolverImagen(args[0])
	if !found {
		return fallo(1, "Error response from daemon: pull access denied for %s, repository does not exist or may require 'docker login'", args[0])
	}
	img.local = true
	return ok(fmt.Sprintf("%s: Pulling from library/%s\nDigest: %s\nStatus: Downloaded newer image for %s\ndocker.io/library/%s\n", img.Tag, img.Repo, img.Digest, img.Ref(), img.Ref()))
}

func (d *Docker) inspect(args []string) Resultado {
	f, err := sim.Parse(args, []sim.FlagSpec{{Names: []string{"-f", "--format"}, Value: true}}, false)
	if err != nil {
		return fallo(1, "docker: %v", err)
	}
	if f.Has("-f") {
		return fallo(1, "docker inspect: [emulador] --format no se emula; usa la salida JSON completa")
	}
	if len(f.Args) == 0 {
		return fallo(1, "docker: \"docker inspect\" requires at least 1 argument.")
	}
	var docs []any
	var errs strings.Builder
	for _, ref := range f.Args {
		c := d.buscar(ref)
		if c == nil {
			errs.WriteString(fmt.Sprintf("Error: No such object: %s\n", ref))
			continue
		}
		docs = append(docs, c.inspect())
	}
	if docs == nil {
		docs = []any{}
	}
	b, _ := json.MarshalIndent(docs, "", "    ")
	code := 0
	if errs.Len() > 0 {
		code = 1
	}
	return Resultado{Out: string(b) + "\n" + errs.String(), Code: code}
}

func rfc(t time.Time) string {
	if t.IsZero() {
		return "0001-01-01T00:00:00Z"
	}
	return t.UTC().Format(time.RFC3339Nano)
}

// inspect devuelve el documento de `docker inspect` (subconjunto documentado).
func (c *Contenedor) inspect() map[string]any {
	pb := map[string]any{}
	exposed := map[string]any{}
	for _, p := range c.img.ExposedPorts {
		exposed[p] = map[string]any{}
	}
	ports := map[string]any{}
	for _, p := range c.Puertos {
		k := fmt.Sprintf("%d/%s", p.Port, p.Proto)
		exposed[k] = map[string]any{}
		lst, _ := pb[k].([]any)
		pb[k] = append(lst, map[string]any{"HostIp": p.HostIP, "HostPort": p.HostPort})
		if c.Estado == "running" {
			pl, _ := ports[k].([]any)
			ip := p.HostIP
			if ip == "" {
				pl = append(pl, map[string]any{"HostIp": "0.0.0.0", "HostPort": p.HostPort}, map[string]any{"HostIp": "::", "HostPort": p.HostPort})
			} else {
				pl = append(pl, map[string]any{"HostIp": ip, "HostPort": p.HostPort})
			}
			ports[k] = pl
		}
	}
	labels := map[string]any{}
	for k, v := range c.Labels {
		labels[k] = v
	}
	env := append(append([]string{}, c.img.Env...), c.Env...)
	status := c.Estado
	return map[string]any{
		"Id":      c.ID,
		"Created": rfc(c.Creado),
		"Path":    first(append(append([]string{}, c.img.Entrypoint...), c.cmd()...)),
		"Args":    toAny(rest(append(append([]string{}, c.img.Entrypoint...), c.cmd()...))),
		"State": map[string]any{
			"Status": status, "Running": status == "running", "Paused": false, "Restarting": false,
			"OOMKilled": false, "Dead": false, "ExitCode": c.ExitCode, "Error": "",
			"StartedAt": rfc(c.Iniciado), "FinishedAt": rfc(c.Finalizado),
		},
		"Image":        c.img.Digest,
		"Name":         "/" + c.Nombre,
		"RestartCount": 0,
		"HostConfig": map[string]any{
			"PortBindings":  pb,
			"RestartPolicy": map[string]any{"Name": "no", "MaximumRetryCount": 0},
			"AutoRemove":    c.AutoRemove,
		},
		"Config": map[string]any{
			"Hostname":     c.ID[:12],
			"ExposedPorts": exposed,
			"Env":          toAny(env),
			"Cmd":          toAny(c.cmd()),
			"Image":        c.ImagenRef,
			"Entrypoint":   toAny(c.img.Entrypoint),
			"Labels":       labels,
			"StopSignal":   c.img.StopSignal,
		},
		"NetworkSettings": map[string]any{"Ports": ports},
	}
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func rest(s []string) []string {
	if len(s) <= 1 {
		return []string{}
	}
	return s[1:]
}

func toAny(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// InspectNombre devuelve el documento de inspect como lo decodificaría json.Unmarshal, o nil.
func (d *Docker) InspectNombre(nombre string) any {
	c := d.buscar(nombre)
	if c == nil || c.Nombre != strings.TrimPrefix(nombre, "/") {
		return nil
	}
	b, _ := json.Marshal(c.inspect())
	var v any
	_ = json.Unmarshal(b, &v)
	return v
}

// Eliminar borra un contenedor por nombre (usado por reset del escenario). Devuelve si existía.
func (d *Docker) Eliminar(nombre string) bool {
	c := d.buscar(nombre)
	if c == nil || c.Nombre != nombre {
		return false
	}
	d.quitar(c)
	return true
}
