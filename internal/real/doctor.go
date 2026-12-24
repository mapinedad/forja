package real

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Chequeo es una línea del informe de `forja doctor`.
type Chequeo struct {
	Nombre  string
	OK      bool
	Detalle string
	Aviso   bool // no bloqueante
}

// Doctor revisa requisitos del modo real. No modifica nada.
func (e *Entorno) Doctor(ctx context.Context) []Chequeo {
	var cs []Chequeo
	add := func(n string, ok bool, d string) { cs = append(cs, Chequeo{Nombre: n, OK: ok, Detalle: d}) }
	aviso := func(n, d string) { cs = append(cs, Chequeo{Nombre: n, OK: true, Aviso: true, Detalle: d}) }

	cs = append(cs, Chequeo{Nombre: "sistema", OK: true, Detalle: runtime.GOOS + "/" + runtime.GOARCH + entornoTexto()})
	if runtime.GOOS == "windows" {
		add("windows", false, "usa WSL2: Ansible y kind no corren como nodo de control nativo en Windows")
	}
	if Disponible("docker") {
		out, se, code, err := e.R.Run(ctx, "docker", "version", "--format", "{{.Server.Version}}")
		if err != nil || code != 0 {
			add("docker", false, "el cliente existe pero el daemon no responde: "+strings.TrimSpace(se))
		} else {
			add("docker", true, "daemon "+string(out))
		}
	} else {
		add("docker", false, "no está instalado (https://docs.docker.com/engine/install/)")
	}
	if Disponible("kind") {
		out, _, _, _ := e.R.Run(ctx, "kind", "version")
		v := string(out)
		add("kind", strings.Contains(v, "v0.33."), v+" (se fija v0.33.0)")
	} else {
		add("kind", false, "no está instalado (https://kind.sigs.k8s.io/docs/user/quick-start/#installation); necesario para misiones de Kubernetes")
	}
	if Disponible("kubectl") {
		out, _, _, _ := e.R.Run(ctx, "kubectl", "version", "--client", "-o", "json")
		var v struct {
			ClientVersion struct{ GitVersion string } `json:"clientVersion"`
		}
		_ = json.Unmarshal(out, &v)
		add("kubectl", strings.HasPrefix(v.ClientVersion.GitVersion, "v1.3"), v.ClientVersion.GitVersion+" (recomendado v1.36–v1.38)")
	} else {
		add("kubectl", false, "no está instalado (https://kubernetes.io/docs/tasks/tools/)")
	}
	add("cpu", runtime.NumCPU() >= 2, fmt.Sprintf("%d núcleos (objetivo 4, mínimo 2)", runtime.NumCPU()))
	if mb, ok := memDisponibleMB(); ok {
		add("ram", mb >= 2048, fmt.Sprintf("%d MB disponibles (objetivo 8 GB totales; las misiones de Kubernetes piden ~2 GB libres)", mb))
	} else {
		aviso("ram", "no se pudo medir en este sistema; revisa que tengas al menos 2 GB libres")
	}
	if runtime.GOOS == "linux" {
		if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); err == nil {
			add("cgroup", true, "cgroup v2")
		} else {
			aviso("cgroup", "no se detectó cgroup v2; kind puede fallar en sistemas antiguos")
		}
	}
	if os.Getenv("KUBECONFIG") != "" && os.Getenv("KUBECONFIG") != e.Kubeconfig() {
		aviso("kubeconfig", "tu $KUBECONFIG apunta a otro archivo; para jugar ejecuta `eval \"$(forja env)\"` en esa terminal. Forja nunca modifica tu kubeconfig.")
	}
	return cs
}

func entornoTexto() string {
	var p []string
	if os.Getenv("CODESPACES") == "true" {
		p = append(p, "Codespaces")
	}
	if b, err := os.ReadFile("/proc/version"); err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft") {
		p = append(p, "WSL")
	}
	if len(p) == 0 {
		return ""
	}
	return " (" + strings.Join(p, ", ") + ")"
}

func memDisponibleMB() (int, bool) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		campos := strings.Fields(sc.Text())
		if len(campos) >= 2 && campos[0] == "MemAvailable:" {
			kb, err := strconv.Atoi(campos[1])
			if err != nil {
				return 0, false
			}
			return kb / 1024, true
		}
	}
	return 0, false
}
