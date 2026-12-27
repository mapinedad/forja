package emu

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

var t0 = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

func catalogo(t testing.TB) *mission.Catalogo {
	t.Helper()
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// LineasScript devuelve los comandos de un script de solución (sin shebang, comentarios ni `set`).
func LineasScript(t testing.TB, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "set ") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// Criterio de aceptación en modo emulado: la solución correcta pasa y la incorrecta falla.
func TestSolucionesEnEmulador(t *testing.T) {
	cat := catalogo(t)
	for _, m := range cat.Todas() {
		if !m.TieneModo(mission.ModoEmulado) {
			continue
		}
		dir := filepath.Join("..", "..", "missions", m.Ruta, m.ID)
		for _, caso := range []struct {
			script string
			quiere bool
		}{{m.Pruebas.Correcta, true}, {m.Pruebas.Incorrecta, false}} {
			t.Run(m.ID+"/"+caso.script, func(t *testing.T) {
				s := NuevaSesion(cat, 42, t0)
				if _, err := s.Iniciar(m.ID); err != nil {
					t.Fatal(err)
				}
				// El script completo se ejecuta en la terminal emulada, igual que en el taller real
				// (forja shell < solucion.sh) o en el anfitrión (bash solucion.sh).
				src, err := os.ReadFile(filepath.Join(dir, caso.script))
				if err != nil {
					t.Fatal(err)
				}
				if sal := s.Exec(string(src)); sal.Code != 0 {
					t.Fatalf("%s terminó con %d:\n%s", caso.script, sal.Code, sal.Out)
				}
				inf, _, err := s.Validar(m.ID)
				if err != nil {
					t.Fatal(err)
				}
				if inf.OK != caso.quiere {
					t.Fatalf("validación=%v, quiero %v\n%s", inf.OK, caso.quiere, inf.Texto())
				}
			})
		}
	}
}

func TestDockerFlujos(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	pasos := []struct {
		cmd  string
		code int
		has  string
	}{
		{"docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine", 0, "Downloaded newer image"},
		{"docker run -d --name forja-web -p 8081:80 nginx:1.30-alpine", 125, "is already in use"},
		{"docker run -d --name forja-otro -p 8080:80 nginx:1.30-alpine", 125, "port is already allocated"},
		{"docker ps", 0, "forja-web"},
		{"docker ps -a", 0, "forja-otro"},
		{"docker rm forja-web", 1, "container is running"},
		{"docker stop forja-web", 0, "forja-web"},
		{"docker start forja-otro", 0, "forja-otro"},
		{"docker rm -f forja-web forja-otro", 0, "forja-otro"},
		{"docker run -d --name x nginx:9.9", 125, "pull access denied"},
		{"docker run --rm nginx:1.30-alpine", 0, "Ctrl+C"},
		{"docker inspect nada", 1, "No such object"},
		{"docker frobnicar", 1, "no es un comando"},
		{"docker run -d --name forja-web -p 99999:80 nginx:1.30-alpine", 125, "puerto de host inválido"},
		// Opciones tras la imagen: son el comando del contenedor, que termina al momento.
		{"docker run -d nginx:1.30-alpine -p 8080:80 --name forja-web", 0, ""},
		{"docker ps", 0, "CONTAINER ID"},
		{"docker ps -a", 0, "Exited ("},
	}
	for _, p := range pasos {
		sal := s.Exec(p.cmd)
		if sal.Code != p.code || !strings.Contains(sal.Out, p.has) {
			t.Errorf("%q: code=%d (quiero %d) salida:\n%s", p.cmd, sal.Code, p.code, sal.Out)
		}
	}
	if s.Docker.InspectNombre("forja-web") != nil {
		t.Error("--name tras la imagen no debe nombrar el contenedor")
	}
	if out := s.Exec("docker ps").Out; strings.Contains(out, "Up ") {
		t.Errorf("el contenedor con comando «-p 8080:80 …» no debe seguir en ejecución:\n%s", out)
	}
}

func TestKubeFlujos(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	if _, err := s.Iniciar("k8s-010-deployment"); err != nil {
		t.Fatal(err)
	}
	pasos := []struct {
		cmd  string
		code int
		has  string
	}{
		{"kubectl get pods -n forja-k8s-010", 0, "No resources found"},
		{"kubectl create deployment web --image=nginx:1.30-alpine --replicas=3", 0, "created"}, // en default
		{"kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010", 0, "deployment.apps/web created"},
		{"kubectl create deployment web --image=nginx:1.30-alpine -n forja-k8s-010", 1, "already exists"},
		{"kubectl create deployment web --image=nginx:1.30-alpine -n nada", 1, `namespaces "nada" not found`},
		{"kubectl rollout status deployment/web -n forja-k8s-010", 0, "successfully rolled out"},
		{"kubectl get deploy web -n forja-k8s-010", 0, "3/3"},
		{"kubectl get pods -n forja-k8s-010 -l app=web", 0, "Running"},
		{"kubectl delete pod -n forja-k8s-010 -l app=web --wait=false", 0, "deleted"},
		{"kubectl get pods -n forja-k8s-010", 0, "ContainerCreating"},
		{"kubectl scale deployment web --replicas=1 -n forja-k8s-010", 0, "scaled"},
		{"kubectl get rs -n forja-k8s-010", 0, "web-"},
		{"kubectl get deploy web -n forja-k8s-010 -o json", 0, `"kind": "Deployment"`},
		{"kubectl get deploy -A", 0, "NAMESPACE"},
		{"kubectl get svc", 1, "doesn't have a resource type"},
		{"kubectl create deployment mala --image=nginx:9.9 -n forja-k8s-010", 0, "created"},
		{"kubectl rollout status deployment/mala -n forja-k8s-010 --timeout=30s", 1, "timed out"},
		{"kubectl delete namespace default", 1, "may not be deleted"},
		{"kubectl config current-context", 0, "kind-forja"},
		{"kubectl get deploy web -n forja-k8s-010 | grep -c web", 0, "1"},
	}
	for _, p := range pasos {
		sal := s.Exec(p.cmd)
		if sal.Code != p.code || !strings.Contains(sal.Out, p.has) {
			t.Errorf("%q: code=%d (quiero %d) salida:\n%s", p.cmd, sal.Code, p.code, sal.Out)
		}
	}
}

func TestApplyYAML(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	s.Iniciar("k8s-010-deployment")
	manifiesto := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: forja-k8s-010
  labels: {app: web}
spec:
  replicas: 3
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      containers:
        - name: nginx
          image: nginx:1.30-alpine
`
	if err := s.FS.Write("web.yaml", []byte(manifiesto)); err != nil {
		t.Fatal(err)
	}
	if sal := s.Exec("kubectl apply -f web.yaml"); sal.Code != 0 || !strings.Contains(sal.Out, "created") {
		t.Fatal(sal.Out)
	}
	if sal := s.Exec("kubectl apply -f web.yaml"); !strings.Contains(sal.Out, "unchanged") {
		t.Fatal(sal.Out)
	}
	s.Exec("kubectl rollout status deployment/web -n forja-k8s-010")
	inf, _, _ := s.Validar("k8s-010-deployment")
	if !inf.OK {
		t.Fatal(inf.Texto())
	}
	malo := strings.Replace(manifiesto, "      containers:", "      hostNetwork: true\n      containers:", 1)
	s.FS.Write("malo.yaml", []byte(malo))
	if sal := s.Exec("kubectl apply -f malo.yaml"); sal.Code == 0 || !strings.Contains(sal.Out, "no se emula") {
		t.Fatal("campos no emulados deben rechazarse explícitamente:", sal.Out)
	}
}

func TestValidarDemasiadoProntoFalla(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	s.Iniciar("k8s-010-deployment")
	s.Exec("kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010")
	inf, _, _ := s.Validar("k8s-010-deployment")
	if inf.OK {
		t.Fatal("las réplicas no pueden estar listas en el mismo instante")
	}
}

func TestReiniciar(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	s.Iniciar("docker-001-primer-contenedor")
	s.Exec("docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine")
	s.Exec("docker run -d --name ajeno nginx:1.30-alpine")
	s.Reiniciar("docker-001-primer-contenedor")
	if s.Docker.InspectNombre("forja-web") != nil {
		t.Fatal("reset debe borrar forja-web")
	}
	if s.Docker.InspectNombre("ajeno") == nil {
		t.Fatal("reset no debe tocar contenedores que no son de la misión")
	}
}

// Prueba de resistencia: 10 000 comandos sin crecimiento descontrolado del estado.
func TestEstres(t *testing.T) {
	if testing.Short() {
		t.Skip("estrés omitido en -short")
	}
	s := NuevaSesion(catalogo(t), 7, t0)
	s.Iniciar("k8s-010-deployment")
	cmds := []string{
		"docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine",
		"docker ps -a",
		"docker rm -f forja-web",
		"kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010",
		"kubectl get pods -n forja-k8s-010 -o json",
		"kubectl delete deployment web -n forja-k8s-010",
		"echo " + strings.Repeat("x", 4000),
	}
	for i := 0; i < 10000; i++ {
		s.Exec(cmds[i%len(cmds)])
	}
	if n := len(s.Kube.Exec([]string{"get", "pods", "-A", "-o", "name"}, s.FS.Read).Out); n > 10000 {
		t.Fatalf("estado crece sin control: %d bytes de pods", n)
	}
	if len(s.Sh.Hist) > 1000 {
		t.Fatal("historial sin límite")
	}
}

func FuzzExec(f *testing.F) {
	for _, s := range []string{"docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine", "kubectl get pods -A -o yaml", "kubectl scale deploy/web --replicas=2", "forja check"} {
		f.Add(s)
	}
	cat, _ := mission.LoadFS(missions.FS)
	f.Fuzz(func(t *testing.T, line string) {
		s := NuevaSesion(cat, 3, t0)
		s.Iniciar("k8s-010-deployment")
		_ = s.Exec(line)
		_ = s.Exec(line)
	})
}

// Un manifiesto adversario (cabe en el límite de 256 KiB) no debe agotar la memoria del Worker.
func TestApplyAdversario(t *testing.T) {
	s := NuevaSesion(catalogo(t), 1, t0)
	for nombre, y := range map[string]string{
		"claves":      "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: x\n" + strings.Repeat("k: v\n", 40000),
		"profundidad": strings.Repeat("[", 50000) + strings.Repeat("]", 50000),
		"alias":       "a: &a [x,x,x,x,x,x,x,x,x]\nb: &b [*a,*a,*a,*a,*a,*a,*a,*a,*a]\nc: [*b,*b,*b,*b,*b,*b,*b,*b,*b]\n",
	} {
		if len(y) > 256<<10 {
			y = y[:256<<10]
		}
		if err := s.FS.Write("x.yaml", []byte(y)); err != nil {
			t.Fatal(err)
		}
		t1 := time.Now()
		sal := s.Exec("kubectl apply -f x.yaml")
		if sal.Code == 0 || time.Since(t1) > time.Second {
			t.Errorf("%s: code=%d en %v: %s", nombre, sal.Code, time.Since(t1), sal.Out)
		}
	}
}
