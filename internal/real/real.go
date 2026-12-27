package real

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/mapinedad/forja/internal/emu/docker"
	"github.com/mapinedad/forja/internal/emu/kube"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
	"github.com/mapinedad/forja/internal/taller"
)

// Clúster y versiones fijadas (verificadas el 2026-12-23/24; ver docs/ARQUITECTURA.md §10).
const (
	ClusterName = "forja"
	Contexto    = "kind-" + ClusterName
	NodoImagen  = "kindest/node:v1.37.0@sha256:a1ed56cfb0e7b93589bdf97c8cd566405a265939e3620fc4f5de89adff580ae5"
	nodoNombre  = ClusterName + "-control-plane"
	labelKind   = "io.x-k8s.kind.cluster"
)

var reDNS = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

// Entorno agrupa rutas y el ejecutor.
type Entorno struct {
	R        Runner
	StateDir string // $XDG_STATE_HOME/forja
	Ahora    func() time.Time
}

// NuevoEntorno resuelve los directorios XDG sin tocar nada del usuario fuera de ellos.
func NuevoEntorno() (*Entorno, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		base = filepath.Join(home, ".local", "state")
	}
	return &Entorno{R: ExecRunner{}, StateDir: filepath.Join(base, "forja"), Ahora: time.Now}, nil
}

// Kubeconfig es el kubeconfig propio de Forja. Nunca se usa ~/.kube/config.
func (e *Entorno) Kubeconfig() string { return filepath.Join(e.StateDir, "kubeconfig") }

func (e *Entorno) sesionPath() string { return filepath.Join(e.StateDir, "sesion.json") }

// Sesion registra cuándo empezó cada misión, para demostrar la propiedad de lo creado después.
type Sesion struct {
	Inicio map[string]time.Time `json:"inicio"`
	Activa string               `json:"activa,omitempty"`
}

func (e *Entorno) LeerSesion() Sesion {
	s := Sesion{Inicio: map[string]time.Time{}}
	b, err := os.ReadFile(e.sesionPath())
	if err == nil {
		_ = json.Unmarshal(b, &s)
		if s.Inicio == nil {
			s.Inicio = map[string]time.Time{}
		}
	}
	return s
}

// GuardarSesion persiste la sesión.
func (e *Entorno) GuardarSesion(s Sesion) error { return e.guardarSesion(s) }

func (e *Entorno) guardarSesion(s Sesion) error {
	if err := os.MkdirAll(e.StateDir, 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(e.sesionPath(), b, 0o600)
}

func (e *Entorno) kubectl(ctx context.Context, args ...string) ([]byte, string, int, error) {
	full := append([]string{"--kubeconfig", e.Kubeconfig(), "--context", Contexto}, args...)
	return e.R.Run(ctx, "kubectl", full...)
}

// --- Identidad del clúster (modelo de amenazas T7) ---

type kubeconfigDoc struct {
	CurrentContext string `yaml:"current-context"`
	Clusters       []struct {
		Name    string `yaml:"name"`
		Cluster struct {
			Server string `yaml:"server"`
		} `yaml:"cluster"`
	} `yaml:"clusters"`
	Contexts []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
		} `yaml:"context"`
	} `yaml:"contexts"`
}

// VerificarIdentidad aborta si el kubeconfig o el nodo no son los del clúster de Forja.
func (e *Entorno) VerificarIdentidad(ctx context.Context) error {
	b, err := os.ReadFile(e.Kubeconfig())
	if err != nil {
		return fmt.Errorf("no existe el kubeconfig de Forja (%s): ejecuta `forja start` en una misión de Kubernetes", e.Kubeconfig())
	}
	var kc kubeconfigDoc
	if err := yaml.Unmarshal(b, &kc); err != nil {
		return fmt.Errorf("kubeconfig de Forja ilegible: %w", err)
	}
	clusterDe := ""
	for _, c := range kc.Contexts {
		if c.Name == Contexto {
			clusterDe = c.Context.Cluster
		}
	}
	if clusterDe == "" {
		return fmt.Errorf("el kubeconfig de Forja no tiene el contexto %s; abortando por seguridad", Contexto)
	}
	server := ""
	for _, c := range kc.Clusters {
		if c.Name == clusterDe {
			server = c.Cluster.Server
		}
	}
	if !strings.HasPrefix(server, "https://127.0.0.1:") && !strings.HasPrefix(server, "https://localhost:") && !strings.HasPrefix(server, "https://[::1]:") {
		return fmt.Errorf("el servidor del contexto %s (%q) no es local; abortando por seguridad", Contexto, server)
	}
	out, _, code, err := e.R.Run(ctx, "docker", "container", "inspect", "--format", "{{json .Config.Labels}}", nodoNombre)
	if err != nil || code != 0 {
		return fmt.Errorf("no existe el nodo %s del clúster de Forja; ejecuta `forja start` de nuevo", nodoNombre)
	}
	var labels map[string]string
	if err := json.Unmarshal(out, &labels); err != nil || labels[labelKind] != ClusterName {
		return fmt.Errorf("el contenedor %s no pertenece al clúster kind %q; abortando por seguridad", nodoNombre, ClusterName)
	}
	return nil
}

// --- Sondas (lista cerrada, solo lectura) ---

// Prober implementa probe.Prober contra Docker y el clúster kind de Forja.
type Prober struct{ E *Entorno }

func (p Prober) Probe(ctx context.Context, s probe.Spec) (any, error) {
	switch s.Sonda {
	case mission.SondaDockerContenedor:
		if !strings.HasPrefix(s.Nombre, "forja-") {
			return nil, errors.New("sonda: nombre de contenedor no permitido")
		}
		out, stderr, code, err := p.E.R.Run(ctx, "docker", "container", "inspect", s.Nombre)
		if err != nil {
			return nil, err
		}
		if code != 0 {
			if strings.Contains(stderr, "No such container") || strings.Contains(stderr, "No such object") {
				return nil, nil
			}
			return nil, fmt.Errorf("docker container inspect: %s", strings.TrimSpace(stderr))
		}
		var arr []any
		if err := json.Unmarshal(out, &arr); err != nil || len(arr) != 1 {
			return nil, fmt.Errorf("docker container inspect: salida inesperada")
		}
		return arr[0], nil
	case mission.SondaKubeObjeto:
		if !reDNS.MatchString(s.Nombre) || !strings.HasPrefix(s.Namespace, "forja-") || !reDNS.MatchString(s.Namespace) {
			return nil, errors.New("sonda: nombre o namespace no permitidos")
		}
		tipos := map[string]bool{"deployment": true, "replicaset": true, "pod": true, "service": true, "namespace": true}
		if !tipos[s.Tipo] {
			return nil, errors.New("sonda: tipo no permitido")
		}
		if err := p.E.VerificarIdentidad(ctx); err != nil {
			return nil, err
		}
		args := []string{"get", s.Tipo, s.Nombre, "-o", "json"}
		if s.Tipo != "namespace" {
			args = append(args, "-n", s.Namespace)
		}
		out, stderr, code, err := p.E.kubectl(ctx, args...)
		if err != nil {
			return nil, err
		}
		if code != 0 {
			if strings.Contains(stderr, "NotFound") || strings.Contains(stderr, "not found") {
				return nil, nil
			}
			return nil, fmt.Errorf("kubectl get: %s", strings.TrimSpace(stderr))
		}
		var v any
		if err := json.Unmarshal(out, &v); err != nil {
			return nil, fmt.Errorf("kubectl get: JSON inválido")
		}
		return v, nil
	}
	if mission.SondaTaller(s.Sonda) {
		return taller.Sondear(ctx, EjecutorTaller{p.E}, taller.Spec{Sonda: s.Sonda, Ruta: s.Ruta, Formato: s.Formato, Nombre: s.Nombre})
	}
	return nil, fmt.Errorf("sonda desconocida %q", s.Sonda)
}

// --- Escenario ---

// Requisitos comprueba herramientas en el PATH.
func Requisitos(m *mission.Mision) error {
	var faltan []string
	for _, h := range m.Requisitos.Herramientas {
		if !Disponible(h) {
			faltan = append(faltan, h)
		}
	}
	if len(faltan) > 0 {
		return fmt.Errorf("faltan herramientas: %s (ejecuta `forja doctor`)", strings.Join(faltan, ", "))
	}
	return nil
}

type infoContenedor struct {
	Created time.Time         `json:"Created"`
	Labels  map[string]string `json:"Labels"`
}

func (e *Entorno) infoContenedor(ctx context.Context, nombre string) (*infoContenedor, error) {
	out, stderr, code, err := e.R.Run(ctx, "docker", "container", "inspect", "--format", "{{json .Created}} {{json .Config.Labels}}", nombre)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		if strings.Contains(stderr, "No such") {
			return nil, nil
		}
		return nil, fmt.Errorf("docker: %s", strings.TrimSpace(stderr))
	}
	created, labels, _ := strings.Cut(string(out), " ")
	var ic infoContenedor
	if err := json.Unmarshal([]byte(created), &ic.Created); err != nil {
		return nil, fmt.Errorf("docker: fecha de creación ilegible")
	}
	_ = json.Unmarshal([]byte(labels), &ic.Labels)
	return &ic, nil
}

// esNuestro: etiqueta de Forja, o creado después de que empezó la misión (modelo de amenazas T6).
func esNuestro(ic *infoContenedor, inicio time.Time, ok bool) bool {
	if ic.Labels[docker.LabelMision] != "" {
		return true
	}
	return ok && !ic.Created.Before(inicio)
}

// Iniciar prepara el escenario real. Devuelve mensajes para el jugador.
func (e *Entorno) Iniciar(ctx context.Context, m *mission.Mision, log func(string)) error {
	if !m.TieneModo(mission.ModoLocal) && !m.TieneModo(mission.ModoCodespaces) {
		return fmt.Errorf("la misión %s no tiene modo real", m.ID)
	}
	if err := Requisitos(m); err != nil {
		return err
	}
	ses := e.LeerSesion()
	inicio, tenia := ses.Inicio[m.ID]
	for _, c := range m.Escenario.Limpiar.Contenedores {
		ic, err := e.infoContenedor(ctx, c)
		if err != nil {
			return err
		}
		if ic != nil && !esNuestro(ic, inicio, tenia) {
			return fmt.Errorf("ya existe un contenedor %q que Forja no creó. Por seguridad no se toca: si es tuyo y quieres jugar, elimínalo tú con `docker rm -f %s`", c, c)
		}
	}
	if m.Requisitos.Cluster {
		if err := e.asegurarCluster(ctx, log); err != nil {
			return err
		}
		if ns := m.Escenario.Namespace; ns != "" {
			_, _, code, err := e.kubectl(ctx, "get", "namespace", ns, "-o", "name")
			if err != nil {
				return err
			}
			if code != 0 {
				if _, se, c, err := e.kubectl(ctx, "create", "namespace", ns); err != nil || c != 0 {
					return fmt.Errorf("no se pudo crear el namespace %s: %s %v", ns, se, err)
				}
			}
			if _, se, c, err := e.kubectl(ctx, "label", "namespace", ns, "--overwrite",
				"pod-security.kubernetes.io/enforce="+m.Escenario.PSA, kube.LabelMision+"="+m.ID); err != nil || c != 0 {
				return fmt.Errorf("no se pudo etiquetar el namespace %s: %s %v", ns, se, err)
			}
			log(fmt.Sprintf("Namespace %s listo (Pod Security: %s).", ns, m.Escenario.PSA))
		}
	}
	if m.Requisitos.Taller {
		if err := e.prepararTaller(ctx, m, log); err != nil {
			return err
		}
	}
	if !tenia {
		ses.Inicio[m.ID] = e.Ahora().UTC().Add(-2 * time.Second)
	}
	ses.Activa = m.ID
	return e.guardarSesion(ses)
}

func (e *Entorno) clusterExiste(ctx context.Context) (bool, error) {
	out, se, code, err := e.R.Run(ctx, "kind", "get", "clusters")
	if err != nil {
		return false, err
	}
	if code != 0 {
		return false, fmt.Errorf("kind get clusters: %s", strings.TrimSpace(se))
	}
	for _, l := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(l) == ClusterName {
			return true, nil
		}
	}
	return false, nil
}

func (e *Entorno) asegurarCluster(ctx context.Context, log func(string)) error {
	if err := os.MkdirAll(e.StateDir, 0o700); err != nil {
		return err
	}
	existe, err := e.clusterExiste(ctx)
	if err != nil {
		return err
	}
	if !existe {
		log("Creando el clúster kind \"forja\" (Kubernetes v1.37.0). La primera vez tarda unos minutos...")
		long := ExecRunner{Timeout: 10 * time.Minute}
		_, se, code, err := long.Run(ctx, "kind", "create", "cluster", "--name", ClusterName, "--image", NodoImagen, "--kubeconfig", e.Kubeconfig(), "--wait", "180s")
		if err != nil || code != 0 {
			return fmt.Errorf("kind create cluster falló: %s %v", strings.TrimSpace(se), err)
		}
	} else if _, err := os.Stat(e.Kubeconfig()); err != nil {
		_, se, code, err := e.R.Run(ctx, "kind", "export", "kubeconfig", "--name", ClusterName, "--kubeconfig", e.Kubeconfig())
		if err != nil || code != 0 {
			return fmt.Errorf("kind export kubeconfig falló: %s %v", strings.TrimSpace(se), err)
		}
	}
	_ = os.Chmod(e.Kubeconfig(), 0o600)
	return e.VerificarIdentidad(ctx)
}

// Objeto describe algo que `clean` borraría.
type Objeto struct {
	Tipo, Nombre, Motivo string
}

// Plan calcula qué se borraría, sin borrar nada.
func (e *Entorno) Plan(ctx context.Context, ms []*mission.Mision, todo bool) ([]Objeto, error) {
	ses := e.LeerSesion()
	var plan []Objeto
	for _, m := range ms {
		inicio, tenia := ses.Inicio[m.ID]
		for _, c := range m.Escenario.Limpiar.Contenedores {
			ic, err := e.infoContenedor(ctx, c)
			if err != nil {
				return nil, err
			}
			if ic == nil {
				continue
			}
			if esNuestro(ic, inicio, tenia) {
				plan = append(plan, Objeto{"contenedor", c, "creado durante la misión " + m.ID})
			}
		}
		if ns := m.Escenario.Namespace; ns != "" && !todo {
			if e.VerificarIdentidad(ctx) == nil {
				out, _, code, _ := e.kubectl(ctx, "get", "namespace", ns, "-o", "jsonpath={.metadata.labels."+strings.ReplaceAll(kube.LabelMision, ".", `\.`)+"}")
				if code == 0 && strings.TrimSpace(string(out)) == m.ID {
					plan = append(plan, Objeto{"namespace", ns, "namespace de la misión " + m.ID + " en el clúster forja"})
				}
			}
		}
	}
	usaTaller := todo
	for _, m := range ms {
		usaTaller = usaTaller || m.Requisitos.Taller
	}
	if usaTaller {
		if existe, nuestro, _ := e.tallerNuestro(ctx); existe && nuestro {
			plan = append(plan, Objeto{"taller", taller.Contenedor, "contenedor del taller de Forja"})
		}
		for _, sv := range taller.Servicios {
			if ic, _ := e.infoContenedor(ctx, sv.Contenedor); ic != nil && ic.Labels[docker.LabelMision] != "" {
				plan = append(plan, Objeto{"taller", sv.Contenedor, "servicio auxiliar del taller"})
			}
		}
	}
	if todo {
		if ok, _ := e.clusterExiste(ctx); ok {
			plan = append(plan, Objeto{"cluster-kind", ClusterName, "clúster kind propio de Forja"})
		}
		if out, _, code, _ := e.R.Run(ctx, "docker", "network", "inspect", "--format", "{{index .Labels \""+docker.LabelMision+"\"}}", TallerRed); code == 0 && strings.TrimSpace(string(out)) != "" {
			plan = append(plan, Objeto{"red", TallerRed, "red Docker de Forja"})
		}
		if out, _, code, _ := e.R.Run(ctx, "docker", "image", "inspect", "--format", "{{index .Config.Labels \""+docker.LabelMision+"\"}}", ImagenTaller()); code == 0 && strings.TrimSpace(string(out)) == valorLabelImagen {
			plan = append(plan, Objeto{"imagen", ImagenTaller(), "imagen local del taller (se reconstruye al volver a jugar)"})
		}
	}
	// Orden de borrado: primero lo que usa la red y el clúster, después la red y la imagen.
	orden := map[string]int{"contenedor": 0, "taller": 1, "namespace": 2, "cluster-kind": 3, "red": 4, "imagen": 5}
	sort.SliceStable(plan, func(i, j int) bool { return orden[plan[i].Tipo] < orden[plan[j].Tipo] })
	return plan, nil
}

// Ejecutar borra lo planificado. Revalida la propiedad justo antes de borrar.
func (e *Entorno) Ejecutar(ctx context.Context, plan []Objeto, ms []*mission.Mision) error {
	ses := e.LeerSesion()
	for _, o := range plan {
		switch o.Tipo {
		case "contenedor":
			ok := false
			for _, m := range ms {
				inicio, tenia := ses.Inicio[m.ID]
				ic, err := e.infoContenedor(ctx, o.Nombre)
				if err == nil && ic != nil && esNuestro(ic, inicio, tenia) {
					ok = true
				}
			}
			if !ok {
				continue
			}
			if _, se, code, err := e.R.Run(ctx, "docker", "rm", "-f", o.Nombre); err != nil || code != 0 {
				return fmt.Errorf("docker rm %s: %s %v", o.Nombre, se, err)
			}
		case "namespace":
			if err := e.VerificarIdentidad(ctx); err != nil {
				return err
			}
			if _, se, code, err := e.kubectl(ctx, "delete", "namespace", o.Nombre, "--wait=true", "--timeout=120s"); err != nil || code != 0 {
				return fmt.Errorf("kubectl delete namespace %s: %s %v", o.Nombre, se, err)
			}
		case "taller":
			if ic, err := e.infoContenedor(ctx, o.Nombre); err != nil || ic == nil || ic.Labels[docker.LabelMision] == "" {
				continue
			}
			if _, se, code, err := e.R.Run(ctx, "docker", "rm", "-f", o.Nombre); err != nil || code != 0 {
				return fmt.Errorf("docker rm %s: %s %v", o.Nombre, se, err)
			}
		case "red":
			if _, se, code, err := e.R.Run(ctx, "docker", "network", "rm", o.Nombre); err != nil || code != 0 {
				return fmt.Errorf("docker network rm %s: %s %v", o.Nombre, se, err)
			}
		case "imagen":
			if _, se, code, err := e.R.Run(ctx, "docker", "image", "rm", o.Nombre); err != nil || code != 0 {
				return fmt.Errorf("docker image rm %s: %s %v", o.Nombre, se, err)
			}
		case "cluster-kind":
			if _, se, code, err := e.R.Run(ctx, "kind", "delete", "cluster", "--name", ClusterName, "--kubeconfig", e.Kubeconfig()); err != nil || code != 0 {
				return fmt.Errorf("kind delete cluster: %s %v", se, err)
			}
			_ = os.Remove(e.Kubeconfig())
		}
	}
	for _, m := range ms {
		delete(ses.Inicio, m.ID)
	}
	return e.guardarSesion(ses)
}
