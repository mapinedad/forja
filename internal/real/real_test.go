package real

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
	"github.com/mapinedad/forja/missions"
)

// fakeRunner responde según el comando y registra lo ejecutado.
type fakeRunner struct {
	resp map[string]resp
	log  []string
}

type resp struct {
	out, err string
	code     int
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, string, int, error) {
	k := name + " " + strings.Join(args, " ")
	f.log = append(f.log, k)
	for pref, r := range f.resp {
		if strings.HasPrefix(k, pref) {
			return []byte(r.out), r.err, r.code, nil
		}
	}
	return nil, "no stub: " + k, 1, nil
}

const kubeconfigBueno = `apiVersion: v1
clusters:
- cluster: {server: "https://127.0.0.1:41234"}
  name: kind-forja
contexts:
- context: {cluster: kind-forja, user: kind-forja}
  name: kind-forja
current-context: kind-forja
`

func entorno(t *testing.T, f *fakeRunner, kc string) *Entorno {
	dir := t.TempDir()
	if kc != "" {
		if err := os.WriteFile(filepath.Join(dir, "kubeconfig"), []byte(kc), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &Entorno{R: f, StateDir: dir, Ahora: func() time.Time { return time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC) }}
}

func TestIdentidad(t *testing.T) {
	nodo := resp{out: `{"io.x-k8s.kind.cluster":"forja","io.x-k8s.kind.role":"control-plane"}`}
	f := &fakeRunner{resp: map[string]resp{"docker container inspect --format {{json .Config.Labels}} forja-control-plane": nodo}}
	if err := entorno(t, f, kubeconfigBueno).VerificarIdentidad(context.Background()); err != nil {
		t.Fatal(err)
	}
	remoto := strings.Replace(kubeconfigBueno, "https://127.0.0.1:41234", "https://prod.example.com:6443", 1)
	if err := entorno(t, f, remoto).VerificarIdentidad(context.Background()); err == nil {
		t.Fatal("un servidor remoto debe rechazarse")
	}
	otroCtx := strings.ReplaceAll(kubeconfigBueno, "kind-forja", "produccion")
	if err := entorno(t, f, otroCtx).VerificarIdentidad(context.Background()); err == nil {
		t.Fatal("un contexto ajeno debe rechazarse")
	}
	f2 := &fakeRunner{resp: map[string]resp{"docker container inspect": {out: `{"io.x-k8s.kind.cluster":"otro"}`}}}
	if err := entorno(t, f2, kubeconfigBueno).VerificarIdentidad(context.Background()); err == nil {
		t.Fatal("un nodo de otro clúster kind debe rechazarse")
	}
	if err := entorno(t, f, "").VerificarIdentidad(context.Background()); err == nil {
		t.Fatal("sin kubeconfig propio debe fallar")
	}
}

func TestSondaSiempreUsaKubeconfigPropio(t *testing.T) {
	f := &fakeRunner{resp: map[string]resp{
		"docker container inspect --format": {out: `{"io.x-k8s.kind.cluster":"forja"}`},
		"kubectl --kubeconfig":              {out: `{"kind":"Deployment"}`},
	}}
	e := entorno(t, f, kubeconfigBueno)
	doc, err := Prober{e}.Probe(context.Background(), probe.Spec{Sonda: "kube.objeto", Tipo: "deployment", Nombre: "web", Namespace: "forja-k8s-010"})
	if err != nil || doc == nil {
		t.Fatal(doc, err)
	}
	for _, l := range f.log {
		if strings.HasPrefix(l, "kubectl") && !strings.Contains(l, "--kubeconfig "+e.Kubeconfig()+" --context kind-forja") {
			t.Fatalf("kubectl sin kubeconfig/contexto propios: %s", l)
		}
	}
	if _, err := (Prober{e}).Probe(context.Background(), probe.Spec{Sonda: "kube.objeto", Tipo: "deployment", Nombre: "web", Namespace: "kube-system"}); err == nil {
		t.Fatal("namespaces ajenos a forja-* deben rechazarse")
	}
	if _, err := (Prober{e}).Probe(context.Background(), probe.Spec{Sonda: "docker.contenedor", Nombre: "postgres-prod"}); err == nil {
		t.Fatal("contenedores ajenos a forja-* deben rechazarse")
	}
}

func TestSondaDockerNoExiste(t *testing.T) {
	f := &fakeRunner{resp: map[string]resp{"docker container inspect forja-web": {err: "Error: No such container: forja-web", code: 1}}}
	doc, err := Prober{entorno(t, f, "")}.Probe(context.Background(), probe.Spec{Sonda: "docker.contenedor", Nombre: "forja-web"})
	if err != nil || doc != nil {
		t.Fatal(doc, err)
	}
}

func mision(t *testing.T, id string) *mission.Mision {
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := c.Get(id)
	return m
}

// Propiedad (T6): un contenedor forja-web sin etiqueta y creado antes de la misión no es nuestro.
func TestPlanNoBorraLoAjeno(t *testing.T) {
	m := mision(t, "docker-001-primer-contenedor")
	viejo := resp{out: `"2026-12-01T10:00:00Z" {"maintainer":"x"}`}
	f := &fakeRunner{resp: map[string]resp{"docker container inspect --format {{json .Created}}": viejo, "kind get clusters": {out: ""}}}
	e := entorno(t, f, "")
	e.guardarSesion(Sesion{Inicio: map[string]time.Time{m.ID: time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)}})
	plan, err := e.Plan(context.Background(), []*mission.Mision{m}, false)
	if err != nil || len(plan) != 0 {
		t.Fatalf("no debe planificar borrar un contenedor ajeno: %+v %v", plan, err)
	}
	if err := e.Iniciar(context.Background(), m, func(string) {}); err == nil && Disponible("docker") {
		t.Fatal("iniciar debe negarse si existe un forja-web ajeno")
	}
	nuevo := resp{out: `"2026-12-24T11:30:00Z" {}`}
	f.resp["docker container inspect --format {{json .Created}}"] = nuevo
	plan, _ = e.Plan(context.Background(), []*mission.Mision{m}, false)
	if len(plan) != 1 || plan[0].Nombre != "forja-web" {
		t.Fatalf("debe planificar borrar el forja-web creado durante la misión: %+v", plan)
	}
}
