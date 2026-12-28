// Package mission carga y valida misiones. Las misiones son contenido NO confiable
// (modelo de amenazas T3, T4, T5): decodificación estricta, límites de tamaño y reglas cerradas.
package mission

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mapinedad/forja/internal/check"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/taller"
	"github.com/mapinedad/forja/internal/yamlseguro"
)

const APIVersion = "forja/v1alpha1"

// Modos válidos.
const (
	ModoEmulado    = "emulado"
	ModoCodespaces = "codespaces"
	ModoLocal      = "local"
)

// Sondas permitidas (lista cerrada; ver internal/probe).
const (
	SondaDockerContenedor = "docker.contenedor"
	SondaKubeObjeto       = "kube.objeto"
)

var (
	reID         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	reDNS1123    = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)
	reContName   = regexp.MustCompile(`^forja-[a-z0-9]([-a-z0-9]{0,40}[a-z0-9])?$`)
	reConcepto   = regexp.MustCompile(`^[A-Z]-[0-9]{3}$`)
	reDigest     = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	reUsuario    = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	reOrden      = regexp.MustCompile(`^[A-Za-z0-9._+-]{1,64}$`)
	reModo       = regexp.MustCompile(`^0?[0-7]{3,4}$`)
	sondasTaller = map[string]bool{taller.SondaArchivo: true, taller.SondaUsuario: true, taller.SondaGrupo: true, taller.SondaProcesos: true, taller.SondaEntorno: true, taller.SondaGit: true, taller.SondaPuertos: true, taller.SondaResolucion: true,
		taller.SondaCertificado: true, taller.SondaRed: true, taller.SondaCortafuegos: true}
	soloReales  = map[string]bool{taller.SondaCertificado: true, taller.SondaRed: true, taller.SondaCortafuegos: true}
	capacidades = map[string]bool{"NET_ADMIN": true}
	reHost      = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)
	reImageRef  = regexp.MustCompile(`^[a-z0-9]+([._/-][a-z0-9]+)*(:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?$`)
	rutas       = map[string]bool{"prereq": true, "docker": true, "kubernetes": true, "helm": true, "iac": true, "ansible": true, "cicd": true, "obs": true, "seguridad": true, "proyectos": true}
	modos       = map[string]bool{ModoEmulado: true, ModoCodespaces: true, ModoLocal: true}
	tiposKube   = map[string]bool{"deployment": true, "namespace": true, "pod": true, "service": true, "replicaset": true}
	herramienta = map[string]bool{"docker": true, "kind": true, "kubectl": true}
	seccionesMD = []string{"Caso real", "Concepto", "Reto", "Solución explicada", "Errores comunes"}
)

// Mision es el contenido declarativo de una misión.
type Mision struct {
	APIVersion    string       `yaml:"apiVersion" json:"apiVersion"`
	Kind          string       `yaml:"kind" json:"kind"`
	ID            string       `yaml:"id" json:"id"`
	Ruta          string       `yaml:"ruta" json:"ruta"`
	Nivel         int          `yaml:"nivel" json:"nivel"`
	Titulo        string       `yaml:"titulo" json:"titulo"`
	Resumen       string       `yaml:"resumen" json:"resumen"`
	Conceptos     []string     `yaml:"conceptos" json:"conceptos"`
	Prerequisitos []string     `yaml:"prerequisitos" json:"prerequisitos"`
	Modos         []string     `yaml:"modos" json:"modos"`
	XP            int          `yaml:"xp" json:"xp"`
	DuracionMin   int          `yaml:"duracion_min" json:"duracion_min"`
	Requisitos    Requisitos   `yaml:"requisitos" json:"requisitos"`
	Imagenes      []Imagen     `yaml:"imagenes" json:"imagenes"`
	Escenario     Escenario    `yaml:"escenario" json:"escenario"`
	Validacion    []Validacion `yaml:"validacion" json:"validacion"`
	Pistas        []string     `yaml:"pistas" json:"pistas"`
	Pruebas       Pruebas      `yaml:"pruebas" json:"pruebas"`

	// Contenido cargado de es.md (no viene del YAML).
	Secciones map[string]string `yaml:"-" json:"secciones"`
	compiled  [][]*check.Compilada
}

type Requisitos struct {
	CPU          int      `yaml:"cpu" json:"cpu"`
	RAMMB        int      `yaml:"ram_mb" json:"ram_mb"`
	DiscoMB      int      `yaml:"disco_mb" json:"disco_mb"`
	Herramientas []string `yaml:"herramientas" json:"herramientas"`
	Cluster      bool     `yaml:"cluster" json:"cluster"`
	// Taller indica que la misión se juega en el taller (contenedor Linux propio de Forja).
	Taller bool `yaml:"taller,omitempty" json:"taller,omitempty"`
	// Capacidades extra del contenedor del taller (lista cerrada: NET_ADMIN, que solo afecta a la
	// red propia del contenedor).
	Capacidades []string `yaml:"capacidades,omitempty" json:"capacidades,omitempty"`
}

type Imagen struct {
	Ref    string `yaml:"ref" json:"ref"`
	Digest string `yaml:"digest" json:"digest"`
}

type Escenario struct {
	Namespace string  `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	PSA       string  `yaml:"psa,omitempty" json:"psa,omitempty"`
	Limpiar   Limpiar `yaml:"limpiar" json:"limpiar"`
	// Servicios auxiliares de la red de Forja (catálogo cerrado: internal/taller/red.go).
	Servicios []string `yaml:"servicios,omitempty" json:"servicios,omitempty"`
	// Repositorios Git iniciales (declarativos; se construyen antes de sembrar los archivos).
	Repositorios []taller.RepoSemilla `yaml:"repositorios,omitempty" json:"repositorios,omitempty"`
	// Archivos que se siembran en el taller al empezar (datos, nunca órdenes).
	Archivos []ArchivoSemilla `yaml:"archivos,omitempty" json:"archivos,omitempty"`
}

// ArchivoSemilla es un archivo o directorio inicial del taller.
type ArchivoSemilla struct {
	Ruta        string `yaml:"ruta" json:"ruta"`
	Contenido   string `yaml:"contenido,omitempty" json:"contenido,omitempty"`
	Modo        string `yaml:"modo,omitempty" json:"modo,omitempty"`
	Propietario string `yaml:"propietario,omitempty" json:"propietario,omitempty"`
	Dir         bool   `yaml:"dir,omitempty" json:"dir,omitempty"`
}

type Limpiar struct {
	Contenedores []string `yaml:"contenedores,omitempty" json:"contenedores,omitempty"`
}

// Validacion aplica afirmaciones al resultado de una sonda.
type Validacion struct {
	Sonda     string             `yaml:"sonda" json:"sonda"`
	Nombre    string             `yaml:"nombre" json:"nombre"`
	Tipo      string             `yaml:"tipo,omitempty" json:"tipo,omitempty"`
	Namespace string             `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	Ruta      string             `yaml:"ruta,omitempty" json:"ruta,omitempty"`
	Formato   string             `yaml:"formato,omitempty" json:"formato,omitempty"`
	Afirmar   []check.Afirmacion `yaml:"afirmar" json:"afirmar"`
}

type Pruebas struct {
	Correcta   string `yaml:"correcta" json:"correcta"`
	Incorrecta string `yaml:"incorrecta" json:"incorrecta"`
}

// Compiladas devuelve las afirmaciones compiladas de la validación i.
func (m *Mision) Compiladas(i int) []*check.Compilada { return m.compiled[i] }

// TieneModo indica si la misión soporta el modo.
func (m *Mision) TieneModo(modo string) bool {
	for _, x := range m.Modos {
		if x == modo {
			return true
		}
	}
	return false
}

// Parse decodifica y valida un mision.yaml y su es.md.
func Parse(yamlData, mdData []byte) (*Mision, error) {
	if len(yamlData) > limits.MaxMision {
		return nil, fmt.Errorf("mision.yaml supera %d bytes", limits.MaxMision)
	}
	if len(mdData) > limits.MaxMarkdown {
		return nil, fmt.Errorf("es.md supera %d bytes", limits.MaxMarkdown)
	}
	// Primero se analiza la estructura (árbol de nodos, sin resolver campos) y se aplican límites.
	// Decodificar directamente un YAML adversario dentro de 64 KiB (p. ej. miles de claves) puede
	// agotar la memoria en go-yaml: encontrado con fuzzing en la fase 1 (TestParseAdversarial).
	if err := rejectTags(yamlData); err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(yamlData))
	dec.KnownFields(true)
	var m Mision
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("mision.yaml: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("mision.yaml: debe contener un único documento")
	}
	secs, err := ParseSecciones(string(mdData))
	if err != nil {
		return nil, err
	}
	m.Secciones = secs
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("misión %q: %w", m.ID, err)
	}
	if _, err := m.modulo(); err != nil {
		return nil, fmt.Errorf("misión %q: %w", m.ID, err)
	}
	return &m, nil
}

// rejectTags aplica los límites estructurales a mision.yaml antes de decodificarlo.
func rejectTags(data []byte) error {
	if err := yamlseguro.Validar(data, yamlseguro.Limites{Nodos: 4000, Profundidad: 24, Claves: 64, Documentos: 1}); err != nil {
		return fmt.Errorf("mision.yaml: %w", err)
	}
	return nil
}

func (m *Mision) validate() error {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if m.APIVersion != APIVersion {
		add("apiVersion debe ser %q", APIVersion)
	}
	if m.Kind != "Mision" {
		add("kind debe ser \"Mision\"")
	}
	if len(m.ID) > 64 || !reID.MatchString(m.ID) {
		add("id inválido")
	}
	if !rutas[m.Ruta] {
		add("ruta desconocida %q", m.Ruta)
	}
	if m.Nivel < 0 || m.Nivel > 4 {
		add("nivel fuera de 0..4")
	}
	if strings.TrimSpace(m.Titulo) == "" || len(m.Titulo) > 120 {
		add("titulo vacío o demasiado largo")
	}
	if strings.TrimSpace(m.Resumen) == "" || len(m.Resumen) > 300 {
		add("resumen vacío o demasiado largo")
	}
	if len(m.Conceptos) == 0 {
		add("debe enseñar al menos un concepto")
	}
	for _, c := range m.Conceptos {
		if !reConcepto.MatchString(c) {
			add("concepto inválido %q", c)
		}
	}
	for _, p := range m.Prerequisitos {
		if !reID.MatchString(p) {
			add("prerequisito inválido %q", p)
		}
	}
	if len(m.Modos) == 0 {
		add("debe declarar al menos un modo")
	}
	for _, x := range m.Modos {
		if !modos[x] {
			add("modo desconocido %q", x)
		}
	}
	if m.XP <= 0 || m.XP > 1000 {
		add("xp fuera de 1..1000")
	}
	if m.DuracionMin <= 0 || m.DuracionMin > 240 {
		add("duracion_min fuera de 1..240")
	}
	r := m.Requisitos
	if r.CPU <= 0 || r.CPU > 8 || r.RAMMB <= 0 || r.RAMMB > 8192 || r.DiscoMB <= 0 || r.DiscoMB > 40960 {
		add("requisitos de cpu/ram_mb/disco_mb fuera de rango")
	}
	for _, h := range r.Herramientas {
		if !herramienta[h] {
			add("herramienta no soportada %q", h)
		}
	}
	for _, im := range m.Imagenes {
		if !reImageRef.MatchString(im.Ref) || strings.Contains(im.Ref, "@") {
			add("imagen inválida %q (usa ref sin digest y el digest aparte)", im.Ref)
		}
		if !reDigest.MatchString(im.Digest) {
			add("la imagen %q debe fijarse con digest sha256", im.Ref)
		}
	}
	e := m.Escenario
	if e.Namespace != "" {
		if !strings.HasPrefix(e.Namespace, "forja-") || !reDNS1123.MatchString(e.Namespace) {
			add("escenario.namespace debe empezar por forja- y ser DNS-1123")
		}
		if e.PSA != "baseline" && e.PSA != "restricted" {
			add("escenario.psa debe ser baseline o restricted")
		}
		if !r.Cluster {
			add("un escenario con namespace exige requisitos.cluster: true")
		}
	} else if e.PSA != "" {
		add("escenario.psa sin namespace")
	}
	for _, c := range e.Limpiar.Contenedores {
		if !reContName.MatchString(c) {
			add("contenedor a limpiar %q debe empezar por forja-", c)
		}
	}
	if len(e.Archivos) > 50 {
		add("escenario.archivos: máximo 50")
	}
	total := 0
	for i, a := range e.Archivos {
		total += len(a.Contenido)
		if !rutaTallerValida(a.Ruta) {
			add("escenario.archivos[%d]: ruta %q inválida (absoluta, limpia y fuera de /proc, /sys y /dev)", i, a.Ruta)
		}
		if a.Modo != "" && !reModo.MatchString(a.Modo) {
			add("escenario.archivos[%d]: modo %q inválido (octal, p. ej. 0644)", i, a.Modo)
		}
		if a.Propietario != "" && a.Propietario != "forja" && a.Propietario != "root" {
			add("escenario.archivos[%d]: propietario debe ser forja o root", i)
		}
		if a.Dir && a.Contenido != "" {
			add("escenario.archivos[%d]: un directorio no lleva contenido", i)
		}
	}
	if total > 64<<10 {
		add("escenario.archivos: el contenido total supera 64 KiB")
	}
	if len(e.Archivos) > 0 && !r.Taller {
		add("escenario.archivos exige requisitos.taller: true")
	}
	for _, sv := range e.Servicios {
		def, ok := taller.Servicios[sv]
		if !ok {
			add("escenario.servicios: servicio desconocido %q", sv)
			continue
		}
		if !r.Taller {
			add("escenario.servicios exige requisitos.taller: true")
		}
		ref, dig, _ := strings.Cut(def.Imagen, "@")
		fijada := false
		for _, im := range m.Imagenes {
			fijada = fijada || (im.Ref == ref && im.Digest == dig)
		}
		if !fijada {
			add("escenario.servicios: la misión debe declarar la imagen %s con su digest en imagenes", ref)
		}
	}
	if len(e.Repositorios) > 5 {
		add("escenario.repositorios: máximo 5")
	}
	for _, rs := range e.Repositorios {
		for _, x := range taller.ValidarRepo(rs, rutaTallerValida) {
			add("escenario.%s", x)
		}
		for _, c := range rs.Commits {
			for _, v := range c.Archivos {
				total += len(v)
			}
		}
	}
	if total > 64<<10 {
		add("escenario: el contenido total de archivos y repositorios supera 64 KiB")
	}
	if len(e.Repositorios) > 0 && !r.Taller {
		add("escenario.repositorios exige requisitos.taller: true")
	}
	for _, cap := range r.Capacidades {
		if !capacidades[cap] || !r.Taller {
			add("requisitos.capacidades: %q no permitida (solo NET_ADMIN y en misiones del taller)", cap)
		}
	}
	if len(r.Capacidades) > 0 && m.TieneModo(ModoEmulado) {
		add("requisitos.capacidades solo tiene sentido en modo real")
	}
	if r.Taller && !contains(r.Herramientas, "docker") {
		add("una misión del taller exige requisitos.herramientas: [docker] (el taller real es un contenedor)")
	}
	if len(m.Validacion) == 0 {
		add("debe tener al menos una validación")
	}
	m.compiled = make([][]*check.Compilada, len(m.Validacion))
	for i, v := range m.Validacion {
		switch v.Sonda {
		case SondaDockerContenedor:
			if !reContName.MatchString(v.Nombre) {
				add("validación %d: el contenedor debe llamarse forja-*", i)
			}
			if !contains(e.Limpiar.Contenedores, v.Nombre) {
				add("validación %d: el contenedor %q debe figurar en escenario.limpiar", i, v.Nombre)
			}
		case SondaKubeObjeto:
			if !tiposKube[v.Tipo] {
				add("validación %d: tipo de objeto no soportado %q", i, v.Tipo)
			}
			if !reDNS1123.MatchString(v.Nombre) {
				add("validación %d: nombre no DNS-1123", i)
			}
			if v.Tipo != "namespace" && v.Namespace != e.Namespace {
				add("validación %d: el namespace debe ser el del escenario", i)
			}
			if !r.Cluster {
				add("validación %d: kube.objeto exige requisitos.cluster: true", i)
			}
		case taller.SondaArchivo, taller.SondaUsuario, taller.SondaGrupo, taller.SondaProcesos, taller.SondaEntorno, taller.SondaGit, taller.SondaPuertos, taller.SondaResolucion,
			taller.SondaCertificado, taller.SondaRed, taller.SondaCortafuegos:
			if soloReales[v.Sonda] && m.TieneModo(ModoEmulado) {
				add("validación %d: %s solo existe en modo real (quita el modo emulado)", i, v.Sonda)
			}
			if !r.Taller {
				add("validación %d: %s exige requisitos.taller: true", i, v.Sonda)
			}
			switch v.Sonda {
			case taller.SondaArchivo:
				if !rutaTallerValida(v.Ruta) {
					add("validación %d: ruta %q inválida", i, v.Ruta)
				}
				if v.Formato != "" && v.Formato != "yaml" && v.Formato != "json" {
					add("validación %d: formato debe ser yaml o json", i)
				}
			case taller.SondaCertificado:
				if !rutaTallerValida(v.Ruta) || !strings.HasSuffix(v.Ruta, ".crt") {
					add("validación %d: el certificado debe ser una ruta .crt (la clave, la misma con .key)", i)
				}
			case taller.SondaResolucion:
				if !reHost.MatchString(v.Nombre) {
					add("validación %d: nombre de host inválido %q", i, v.Nombre)
				}
			case taller.SondaGit:
				if !rutaTallerValida(v.Ruta) {
					add("validación %d: ruta %q inválida", i, v.Ruta)
				}
			case taller.SondaUsuario, taller.SondaGrupo:
				if !reUsuario.MatchString(v.Nombre) {
					add("validación %d: nombre de usuario o grupo inválido %q", i, v.Nombre)
				}
			case taller.SondaEntorno:
				if v.Nombre != "" && !reOrden.MatchString(v.Nombre) {
					add("validación %d: nombre de orden inválido %q", i, v.Nombre)
				}
			}
			if (v.Sonda != taller.SondaArchivo && v.Formato != "") || (v.Sonda != taller.SondaArchivo && v.Sonda != taller.SondaGit && v.Sonda != taller.SondaCertificado && v.Ruta != "") {
				add("validación %d: ruta solo vale para %s y %s, y formato solo para %s", i, taller.SondaArchivo, taller.SondaGit, taller.SondaArchivo)
			}
		default:
			add("validación %d: sonda desconocida %q", i, v.Sonda)
		}
		if len(v.Afirmar) == 0 || len(v.Afirmar) > 32 {
			add("validación %d: entre 1 y 32 afirmaciones", i)
		}
		for _, a := range v.Afirmar {
			c, err := check.Compile(a)
			if err != nil {
				add("validación %d: %v", i, err)
				continue
			}
			m.compiled[i] = append(m.compiled[i], c)
		}
	}
	if len(m.Pistas) != 3 {
		add("debe tener exactamente 3 pistas graduadas")
	}
	for _, p := range []string{m.Pruebas.Correcta, m.Pruebas.Incorrecta} {
		if p == "" || path.Clean(p) != p || !strings.HasPrefix(p, "solucion/") || !strings.HasSuffix(p, ".sh") {
			add("pruebas: ruta inválida %q (solucion/*.sh)", p)
		}
	}
	for _, s := range seccionesMD {
		if strings.TrimSpace(m.Secciones[s]) == "" {
			add("es.md: falta la sección %q", s)
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// ParseSecciones divide el Markdown por encabezados de nivel 2 (`## Título`).
func ParseSecciones(md string) (map[string]string, error) {
	if strings.Contains(md, "\x00") {
		return nil, fmt.Errorf("es.md contiene bytes nulos")
	}
	out := map[string]string{}
	cur := ""
	var b strings.Builder
	flush := func() {
		if cur != "" {
			out[cur] = strings.TrimSpace(b.String())
		}
		b.Reset()
	}
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			cur = strings.TrimSpace(line[3:])
			if _, dup := out[cur]; dup {
				return nil, fmt.Errorf("es.md: sección duplicada %q", cur)
			}
			continue
		}
		if cur != "" {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	flush()
	return out, nil
}

// Catalogo es el conjunto de misiones cargadas.
type Catalogo struct {
	porID map[string]*Mision
	orden []*Mision
}

// LoadFS carga todas las misiones de fsys con la estructura <ruta>/<id>/{mision.yaml,es.md}.
func LoadFS(fsys fs.FS) (*Catalogo, error) {
	files, err := fs.Glob(fsys, "*/*/mision.yaml")
	if err != nil {
		return nil, err
	}
	c := &Catalogo{porID: map[string]*Mision{}}
	for _, f := range files {
		dir := path.Dir(f)
		y, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		md, err := fs.ReadFile(fsys, path.Join(dir, "es.md"))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		m, err := Parse(y, md)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		if path.Base(dir) != m.ID || path.Dir(dir) != m.Ruta {
			return nil, fmt.Errorf("%s: el directorio debe ser %s/%s", dir, m.Ruta, m.ID)
		}
		if _, dup := c.porID[m.ID]; dup {
			return nil, fmt.Errorf("misión duplicada %q", m.ID)
		}
		c.porID[m.ID] = m
		c.orden = append(c.orden, m)
	}
	if err := c.verificarPolitica(fsys); err != nil {
		return nil, err
	}
	sort.Slice(c.orden, func(i, j int) bool {
		if c.orden[i].Nivel != c.orden[j].Nivel {
			return c.orden[i].Nivel < c.orden[j].Nivel
		}
		return c.orden[i].ID < c.orden[j].ID
	})
	return c, nil
}

// Get devuelve una misión por id.
func (c *Catalogo) Get(id string) (*Mision, bool) {
	m, ok := c.porID[id]
	return m, ok
}

// Todas devuelve las misiones en orden (nivel, id).
func (c *Catalogo) Todas() []*Mision { return c.orden }

// verificarPolitica exige que toda imagen de misión esté en policy/imagenes.yaml con el mismo digest.
func (c *Catalogo) verificarPolitica(fsys fs.FS) error {
	data, err := fs.ReadFile(fsys, "policy/imagenes.yaml")
	if err != nil {
		return fmt.Errorf("falta policy/imagenes.yaml: %w", err)
	}
	var pol struct {
		Imagenes []struct {
			Ref      string `yaml:"ref"`
			Digest   string `yaml:"digest"`
			Licencia string `yaml:"licencia"`
		} `yaml:"imagenes"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&pol); err != nil {
		return fmt.Errorf("policy/imagenes.yaml: %w", err)
	}
	permitidas := map[string]string{}
	for _, im := range pol.Imagenes {
		if !reDigest.MatchString(im.Digest) {
			return fmt.Errorf("policy/imagenes.yaml: digest inválido para %s", im.Ref)
		}
		permitidas[im.Ref] = im.Digest
	}
	for _, m := range c.orden {
		for _, im := range m.Imagenes {
			d, ok := permitidas[im.Ref]
			if !ok {
				return fmt.Errorf("misión %s: imagen %s fuera de la lista permitida", m.ID, im.Ref)
			}
			if d != im.Digest {
				return fmt.Errorf("misión %s: el digest de %s no coincide con la política", m.ID, im.Ref)
			}
		}
	}
	return nil
}

// rutaTallerValida exige una ruta absoluta y limpia, fuera de los pseudo-sistemas de archivos.
func rutaTallerValida(p string) bool {
	if p == "" || len(p) > 256 || !strings.HasPrefix(p, "/") || path.Clean(p) != p || strings.ContainsAny(p, "\x00\n") {
		return false
	}
	for _, x := range []string{"/proc", "/sys", "/dev"} {
		if p == x || strings.HasPrefix(p, x+"/") {
			return false
		}
	}
	return true
}

// Clave identifica la validación en nombres de archivo (golden): el nombre o la ruta.
func (v Validacion) Clave() string {
	switch {
	case v.Nombre != "":
		return v.Nombre
	case v.Ruta != "":
		return strings.ReplaceAll(strings.TrimPrefix(v.Ruta, "/"), "/", "_")
	}
	return "todo"
}

// SondaTaller indica si la sonda se resuelve en el taller.
func SondaTaller(s string) bool { return sondasTaller[s] }
