package kube

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/mapinedad/forja/internal/emu/sim"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/yamlseguro"
)

// Resultado de un comando.
type Resultado struct {
	Out  string
	Code int
}

func ok(s string) Resultado { return Resultado{Out: s} }
func fallo(f string, a ...any) Resultado {
	return Resultado{Out: fmt.Sprintf(f, a...) + "\n", Code: 1}
}

// LeerArchivo permite a kubectl apply -f leer del FS virtual.
type LeerArchivo func(path string) ([]byte, error)

var reDNS = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

var comunes = []sim.FlagSpec{
	{Names: []string{"-n", "--namespace"}, Value: true},
	{Names: []string{"-A", "--all-namespaces"}},
	{Names: []string{"-o", "--output"}, Value: true},
	{Names: []string{"-l", "--selector"}, Value: true},
	{Names: []string{"--image"}, Value: true},
	{Names: []string{"--replicas"}, Value: true},
	{Names: []string{"--port"}, Value: true},
	{Names: []string{"-f", "--filename"}, Value: true},
	{Names: []string{"--timeout"}, Value: true},
	{Names: []string{"--wait"}, Value: true},
	{Names: []string{"--watch", "-w"}},
	{Names: []string{"--client"}},
	{Names: []string{"--dry-run"}, Value: true},
}

const ayuda = `kubectl controla el clúster de Kubernetes (emulador de Forja, subconjunto de la CLI real).

Comandos implementados:
  get        Lista recursos (deployments, replicasets, pods, namespaces, nodes)
  describe   Describe un deployment
  create     Crea un deployment o un namespace
  apply -f   Aplica un manifiesto YAML (Namespace, Deployment)
  scale      Cambia las réplicas de un deployment
  delete     Elimina deployments, pods o namespaces
  rollout    rollout status deployment/NOMBRE
  config     config current-context
  version    version --client

Flags: -n/--namespace, -A, -o json|yaml|wide|name, -l clave=valor, --replicas, --image.
`

// Exec ejecuta `kubectl ARGS...`.
func (k *Cluster) Exec(args []string, leer LeerArchivo) Resultado {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		return ok(ayuda)
	}
	cmd := args[0]
	f, err := sim.Parse(args[1:], comunes, false)
	if err != nil {
		return fallo("error: %v", err)
	}
	if f.Has("--watch") {
		return fallo("error: [emulador] --watch no se emula; repite el comando para ver cambios")
	}
	if f.Has("--dry-run") {
		return fallo("error: [emulador] --dry-run no se emula todavía")
	}
	ns := f.Get("-n", "default")
	switch cmd {
	case "get":
		return k.get(f, ns)
	case "describe":
		return k.describe(f, ns)
	case "create":
		return k.create(f, ns)
	case "apply":
		return k.apply(f, ns, leer)
	case "scale":
		return k.scale(f, ns)
	case "delete":
		return k.delete(f, ns)
	case "rollout":
		return k.rollout(f, ns)
	case "config":
		if len(f.Args) == 1 && f.Args[0] == "current-context" {
			return ok(k.Contexto + "\n")
		}
		return fallo("error: [emulador] solo se implementa `kubectl config current-context`")
	case "version":
		return ok("Client Version: " + Version + "\nServer Version: " + Version + "\n[emulador de Forja]\n")
	}
	return fallo("error: unknown command %q for \"kubectl\"\n[emulador] Escribe `kubectl help` para ver los comandos implementados.", cmd)
}

func normTipo(t string) (string, bool) {
	switch strings.ToLower(t) {
	case "deployment", "deployments", "deploy", "deployment.apps", "deployments.apps":
		return "deployment", true
	case "replicaset", "replicasets", "rs":
		return "replicaset", true
	case "pod", "pods", "po":
		return "pod", true
	case "namespace", "namespaces", "ns":
		return "namespace", true
	case "node", "nodes", "no":
		return "node", true
	}
	return "", false
}

func recurso(tipo string) string {
	switch tipo {
	case "deployment":
		return "deployments.apps"
	case "replicaset":
		return "replicasets.apps"
	case "pod":
		return "pods"
	case "namespace":
		return "namespaces"
	case "node":
		return "nodes"
	}
	return tipo
}

func singular(tipo string) string {
	switch tipo {
	case "deployment":
		return "deployment.apps"
	case "replicaset":
		return "replicaset.apps"
	}
	return tipo
}

// tipoYNombre acepta "deploy web", "deploy/web" y "deployment.apps/web".
func tipoYNombre(args []string) (string, []string, error) {
	if len(args) == 0 {
		return "", nil, errors.New("debes indicar el tipo de recurso")
	}
	t, n, slash := strings.Cut(args[0], "/")
	tipo, okT := normTipo(t)
	if !okT {
		return "", nil, fmt.Errorf("the server doesn't have a resource type %q\n[emulador] Tipos emulados: deployments, replicasets, pods, namespaces, nodes", t)
	}
	if slash {
		return tipo, append([]string{n}, args[1:]...), nil
	}
	return tipo, args[1:], nil
}

func (k *Cluster) nsExiste(ns string) bool { n, ok := k.ns[ns]; return ok && n.Borrado.IsZero() }

type fila struct {
	ns, name string
	obj      func() map[string]any
	cols     []string
	wide     []string
	labels   map[string]string
}

func (k *Cluster) filas(tipo, ns string, all bool) ([]fila, []string, []string) {
	now := k.clock.Now()
	var out []fila
	var head, wideHead []string
	switch tipo {
	case "deployment":
		head = []string{"NAME", "READY", "UP-TO-DATE", "AVAILABLE", "AGE"}
		wideHead = []string{"CONTAINERS", "IMAGES", "SELECTOR"}
		for _, d := range k.depsOrdenados() {
			if !all && d.NS != ns {
				continue
			}
			d := d
			ready, _ := d.status["readyReplicas"].(int)
			upd, _ := d.status["updatedReplicas"].(int)
			av, _ := d.status["availableReplicas"].(int)
			var cn, im []string
			for _, c := range d.Template.Containers {
				cn, im = append(cn, c.Name), append(im, c.Image)
			}
			out = append(out, fila{ns: d.NS, name: d.Name, obj: d.json, labels: d.Labels,
				cols: []string{d.Name, fmt.Sprintf("%d/%d", ready, d.Replicas), fmt.Sprint(upd), fmt.Sprint(av), sim.Edad(now.Sub(d.Created))},
				wide: []string{strings.Join(cn, ","), strings.Join(im, ","), selectorTexto(d.Selector)}})
		}
	case "replicaset":
		head = []string{"NAME", "DESIRED", "CURRENT", "READY", "AGE"}
		wideHead = []string{"CONTAINERS", "IMAGES", "SELECTOR"}
		for _, r := range k.rssOrdenados() {
			if !all && r.NS != ns {
				continue
			}
			r := r
			cur := len(k.podsDe(r))
			rd, _ := r.statusCache["readyReplicas"].(int)
			out = append(out, fila{ns: r.NS, name: r.Name, obj: func() map[string]any { return r.json(r.statusCache) }, labels: r.Labels,
				cols: []string{r.Name, fmt.Sprint(r.Replicas), fmt.Sprint(cur), fmt.Sprint(rd), sim.Edad(now.Sub(r.Created))},
				wide: []string{r.Template.Containers[0].Name, r.Template.Containers[0].Image, selectorTexto(r.Labels)}})
		}
	case "pod":
		head = []string{"NAME", "READY", "STATUS", "RESTARTS", "AGE"}
		wideHead = []string{"IP", "NODE", "NOMINATED NODE", "READINESS GATES"}
		ps := make([]*Pod, 0, len(k.pods))
		for _, p := range k.pods {
			if all || p.NS == ns {
				ps = append(ps, p)
			}
		}
		sort.Slice(ps, func(i, j int) bool { return key(ps[i].NS, ps[i].Name) < key(ps[j].NS, ps[j].Name) })
		for _, p := range ps {
			p := p
			ready, status := "0/1", "ContainerCreating"
			if p.Ready {
				ready, status = "1/1", "Running"
			} else if !p.ImageOK && now.Sub(p.Created) >= 2*time.Second {
				status = "ImagePullBackOff"
				if (now.Sub(p.Created)/time.Second)%2 == 0 {
					status = "ErrImagePull"
				}
			}
			ip := p.IP
			if ip == "" {
				ip = "<none>"
			}
			out = append(out, fila{ns: p.NS, name: p.Name, obj: p.json, labels: p.Labels,
				cols: []string{p.Name, ready, status, "0", sim.Edad(now.Sub(p.Created))},
				wide: []string{ip, "forja-control-plane", "<none>", "<none>"}})
		}
	case "namespace":
		head = []string{"NAME", "STATUS", "AGE"}
		names := make([]string, 0, len(k.ns))
		for n := range k.ns {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			x := k.ns[n]
			st := "Active"
			if !x.Borrado.IsZero() {
				st = "Terminating"
			}
			out = append(out, fila{name: n, obj: x.json, labels: x.Labels, cols: []string{n, st, sim.Edad(now.Sub(x.Created))}})
		}
	case "node":
		head = []string{"NAME", "STATUS", "ROLES", "AGE", "VERSION"}
		wideHead = []string{"INTERNAL-IP", "OS-IMAGE", "CONTAINER-RUNTIME"}
		out = append(out, fila{name: "forja-control-plane", obj: func() map[string]any {
			return map[string]any{"apiVersion": "v1", "kind": "Node", "metadata": map[string]any{"name": "forja-control-plane"},
				"status": map[string]any{"nodeInfo": map[string]any{"kubeletVersion": Version}}}
		}, cols: []string{"forja-control-plane", "Ready", "control-plane", sim.Edad(now.Sub(k.ns["default"].Created)), Version},
			wide: []string{"172.18.0.2", "Debian GNU/Linux (emulado)", "containerd (emulado)"}})
	}
	return out, head, wideHead
}

func (k *Cluster) get(f *sim.Flags, ns string) Resultado {
	tipo, nombres, err := tipoYNombre(f.Args)
	if err != nil {
		return fallo("error: %v", err)
	}
	all := f.Bool("-A")
	cluster := tipo == "namespace" || tipo == "node"
	if !cluster && !all && !k.nsExiste(ns) && len(nombres) == 0 {
		return ok(fmt.Sprintf("No resources found in %s namespace.\n", ns))
	}
	sel, err := parseSelector(f.Get("-l", ""))
	if err != nil {
		return fallo("error: %v", err)
	}
	filas, head, wideHead := k.filas(tipo, ns, all || cluster)
	var sal []fila
	var errs strings.Builder
	if len(nombres) > 0 {
		for _, n := range nombres {
			found := false
			for _, fl := range filas {
				if fl.name == n && (cluster || all || fl.ns == ns) {
					sal = append(sal, fl)
					found = true
					break
				}
			}
			if !found {
				errs.WriteString(fmt.Sprintf("Error from server (NotFound): %s %q not found\n", recurso(tipo), n))
			}
		}
	} else {
		for _, fl := range filas {
			if coincide(sel, fl.labels) {
				sal = append(sal, fl)
			}
		}
	}
	code := 0
	if errs.Len() > 0 {
		code = 1
	}
	if len(sal) == 0 {
		if code == 1 {
			return Resultado{Out: errs.String(), Code: 1}
		}
		if cluster {
			return ok("No resources found\n")
		}
		if all {
			return ok("No resources found\n")
		}
		return ok(fmt.Sprintf("No resources found in %s namespace.\n", ns))
	}
	out := f.Get("-o", "")
	switch out {
	case "json", "yaml":
		var doc any
		if len(nombres) == 1 {
			doc = sal[0].obj()
		} else {
			items := make([]any, 0, len(sal))
			for _, fl := range sal {
				items = append(items, fl.obj())
			}
			doc = map[string]any{"apiVersion": "v1", "items": items, "kind": "List", "metadata": map[string]any{"resourceVersion": ""}}
		}
		if out == "json" {
			b, _ := json.MarshalIndent(doc, "", "    ")
			return Resultado{Out: string(b) + "\n" + errs.String(), Code: code}
		}
		b, _ := yaml.Marshal(doc)
		return Resultado{Out: string(b) + errs.String(), Code: code}
	case "name":
		var b strings.Builder
		for _, fl := range sal {
			b.WriteString(singular(tipo) + "/" + fl.name + "\n")
		}
		return Resultado{Out: b.String() + errs.String(), Code: code}
	case "", "wide":
	default:
		return fallo("error: [emulador] formato de salida no soportado %q (usa json, yaml, wide o name)", out)
	}
	tabla := [][]string{}
	h := head
	if all && !cluster {
		h = append([]string{"NAMESPACE"}, h...)
	}
	if out == "wide" {
		h = append(h, wideHead...)
	}
	tabla = append(tabla, h)
	for _, fl := range sal {
		row := fl.cols
		if all && !cluster {
			row = append([]string{fl.ns}, row...)
		}
		if out == "wide" {
			row = append(row, fl.wide...)
		}
		tabla = append(tabla, row)
	}
	return Resultado{Out: sim.Tabla(tabla) + errs.String(), Code: code}
}

func (k *Cluster) create(f *sim.Flags, ns string) Resultado {
	if len(f.Args) < 2 {
		return fallo("error: [emulador] uso: kubectl create deployment NOMBRE --image=IMAGEN [--replicas=N] | kubectl create namespace NOMBRE")
	}
	switch f.Args[0] {
	case "namespace", "ns":
		name := f.Args[1]
		if !reDNS.MatchString(name) {
			return fallo("The Namespace %q is invalid: metadata.name: Invalid value: %q: a lowercase RFC 1123 label must consist of lower case alphanumeric characters or '-'", name, name)
		}
		if _, ex := k.ns[name]; ex {
			return fallo("Error from server (AlreadyExists): namespaces %q already exists", name)
		}
		k.crearNS(name, nil)
		return ok(fmt.Sprintf("namespace/%s created\n", name))
	case "deployment", "deploy":
		name := f.Args[1]
		img := f.Get("--image", "")
		if img == "" {
			return fallo("error: required flag(s) \"image\" not set")
		}
		if !reDNS.MatchString(name) {
			return fallo("error: failed to create deployment: Deployment.apps %q is invalid: metadata.name: Invalid value: %q", name, name)
		}
		if !k.nsExiste(ns) {
			return fallo("error: failed to create deployment: namespaces %q not found", ns)
		}
		if _, ex := k.deps[key(ns, name)]; ex {
			return fallo("error: failed to create deployment: deployments.apps %q already exists", name)
		}
		reps, err := strconv.Atoi(f.Get("--replicas", "1"))
		if err != nil || reps < 0 || reps > 50 {
			return fallo("error: [emulador] --replicas debe ser un entero entre 0 y 50")
		}
		c := Contenedor{Name: nombreContenedor(img), Image: img, ImagePullPolicy: pullPolicy(img)}
		if p := f.Get("--port", ""); p != "" {
			n, err := strconv.Atoi(p)
			if err != nil || n < 1 || n > 65535 {
				return fallo("error: --port inválido")
			}
			c.Ports = []int{n}
		}
		lbl := map[string]string{"app": name}
		k.crearDeployment(&Deployment{Name: name, NS: ns, Labels: copiaMapa(lbl), Replicas: reps,
			Selector: copiaMapa(lbl), Template: PlantillaPod{Labels: copiaMapa(lbl), Containers: []Contenedor{c}}})
		return ok(fmt.Sprintf("deployment.apps/%s created\n", name))
	}
	return fallo("error: [emulador] kubectl create %s no está implementado (solo deployment y namespace)", f.Args[0])
}

func (k *Cluster) scale(f *sim.Flags, ns string) Resultado {
	tipo, nombres, err := tipoYNombre(f.Args)
	if err != nil {
		return fallo("error: %v", err)
	}
	if tipo != "deployment" || len(nombres) != 1 {
		return fallo("error: [emulador] uso: kubectl scale deployment NOMBRE --replicas=N")
	}
	if !f.Has("--replicas") {
		return fallo("error: required flag(s) \"replicas\" not set")
	}
	reps, err := strconv.Atoi(f.Get("--replicas", ""))
	if err != nil || reps < 0 || reps > 50 {
		return fallo("error: [emulador] --replicas debe ser un entero entre 0 y 50")
	}
	d, ok2 := k.deps[key(ns, nombres[0])]
	if !ok2 {
		return fallo("Error from server (NotFound): deployments.apps %q not found", nombres[0])
	}
	if d.Replicas != reps {
		d.Replicas = reps
		d.Generation++
		d.RV = k.nextRV()
		k.Reconciliar()
	}
	return ok(fmt.Sprintf("deployment.apps/%s scaled\n", d.Name))
}

func (k *Cluster) delete(f *sim.Flags, ns string) Resultado {
	tipo, nombres, err := tipoYNombre(f.Args)
	if err != nil {
		return fallo("error: %v", err)
	}
	sel, err := parseSelector(f.Get("-l", ""))
	if err != nil {
		return fallo("error: %v", err)
	}
	if len(nombres) == 0 && len(sel) == 0 {
		return fallo("error: resource(s) were provided, but no name was specified")
	}
	var b strings.Builder
	code := 0
	match := func(name string, labels map[string]string) bool {
		if len(nombres) > 0 {
			for _, n := range nombres {
				if n == name {
					return true
				}
			}
			return false
		}
		return coincide(sel, labels)
	}
	borrados := 0
	switch tipo {
	case "deployment":
		for kk, d := range k.deps {
			if d.NS == ns && match(d.Name, d.Labels) {
				delete(k.deps, kk)
				for rk, r := range k.rss {
					if r.NS == ns && r.Owner == d.Name {
						delete(k.rss, rk)
						for pk, p := range k.pods {
							if p.NS == ns && p.Owner == r.Name {
								delete(k.pods, pk)
							}
						}
					}
				}
				b.WriteString(fmt.Sprintf("deployment.apps %q deleted\n", d.Name))
				borrados++
			}
		}
	case "pod":
		for _, p := range k.pods {
			if p.NS == ns && match(p.Name, p.Labels) {
				p.Borrando = true
				b.WriteString(fmt.Sprintf("pod %q deleted\n", p.Name))
				borrados++
			}
		}
	case "namespace":
		for _, n := range nombres {
			x, ok2 := k.ns[n]
			if !ok2 {
				continue
			}
			if n == "default" || strings.HasPrefix(n, "kube-") {
				b.WriteString(fmt.Sprintf("Error from server (Forbidden): namespaces %q is forbidden: this namespace may not be deleted\n", n))
				code = 1
				borrados++
				continue
			}
			x.Borrado = k.clock.Now()
			b.WriteString(fmt.Sprintf("namespace %q deleted\n", n))
			borrados++
		}
	default:
		return fallo("error: [emulador] kubectl delete %s no está implementado", tipo)
	}
	if borrados == 0 {
		if len(nombres) > 0 {
			return fallo("Error from server (NotFound): %s %q not found", recurso(tipo), nombres[0])
		}
		return ok("No resources found\n")
	}
	return Resultado{Out: b.String(), Code: code}
}

func (k *Cluster) rollout(f *sim.Flags, ns string) Resultado {
	if len(f.Args) < 2 || f.Args[0] != "status" {
		return fallo("error: [emulador] solo se implementa `kubectl rollout status deployment/NOMBRE`")
	}
	tipo, nombres, err := tipoYNombre(f.Args[1:])
	if err != nil || tipo != "deployment" || len(nombres) != 1 {
		return fallo("error: [emulador] uso: kubectl rollout status deployment/NOMBRE")
	}
	d, ok2 := k.deps[key(ns, nombres[0])]
	if !ok2 {
		return fallo("Error from server (NotFound): deployments.apps %q not found", nombres[0])
	}
	limite := 700 * time.Second
	if t := f.Get("--timeout", ""); t != "" {
		dur, err := time.ParseDuration(t)
		if err != nil {
			return fallo("error: --timeout inválido: %v", err)
		}
		if dur > 0 && dur < limite {
			limite = dur
		}
	}
	var b strings.Builder
	ultimo := ""
	inicio := k.clock.Now()
	for {
		completo, vencido, msg := k.DeploymentCompleto(d)
		if completo {
			b.WriteString(fmt.Sprintf("deployment %q successfully rolled out\n", d.Name))
			return ok(b.String())
		}
		if vencido {
			b.WriteString(fmt.Sprintf("error: deployment %q exceeded its progress deadline\n", d.Name))
			return Resultado{Out: b.String(), Code: 1}
		}
		if msg != ultimo {
			b.WriteString(msg + "\n")
			ultimo = msg
		}
		if k.clock.Now().Sub(inicio) >= limite {
			b.WriteString("error: timed out waiting for the condition\n")
			return Resultado{Out: b.String(), Code: 1}
		}
		k.Tick(time.Second)
	}
}

func (k *Cluster) describe(f *sim.Flags, ns string) Resultado {
	tipo, nombres, err := tipoYNombre(f.Args)
	if err != nil {
		return fallo("error: %v", err)
	}
	if tipo != "deployment" || len(nombres) != 1 {
		return fallo("error: [emulador] solo se implementa `kubectl describe deployment NOMBRE`")
	}
	d, ok2 := k.deps[key(ns, nombres[0])]
	if !ok2 {
		return fallo("Error from server (NotFound): deployments.apps %q not found", nombres[0])
	}
	upd, _ := d.status["updatedReplicas"].(int)
	tot, _ := d.status["replicas"].(int)
	av, _ := d.status["availableReplicas"].(int)
	un, _ := d.status["unavailableReplicas"].(int)
	var b strings.Builder
	fmt.Fprintf(&b, "Name:                   %s\nNamespace:              %s\nCreationTimestamp:      %s\n", d.Name, d.NS, d.Created.Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Labels:                 %s\nSelector:               %s\n", selectorTexto(d.Labels), selectorTexto(d.Selector))
	fmt.Fprintf(&b, "Replicas:               %d desired | %d updated | %d total | %d available | %d unavailable\n", d.Replicas, upd, tot, av, un)
	b.WriteString("StrategyType:           RollingUpdate\nRollingUpdateStrategy:  25% max unavailable, 25% max surge\nPod Template:\n")
	fmt.Fprintf(&b, "  Labels:  %s\n  Containers:\n", selectorTexto(d.Template.Labels))
	for _, c := range d.Template.Containers {
		fmt.Fprintf(&b, "   %s:\n    Image:  %s\n", c.Name, c.Image)
	}
	b.WriteString("Conditions:\n  Type           Status  Reason\n  ----           ------  ------\n")
	for _, t := range []string{"Available", "Progressing"} {
		if c, ok := d.conds[t]; ok {
			fmt.Fprintf(&b, "  %-14s %-7s %s\n", c.Type, c.Status, c.Reason)
		}
	}
	for _, r := range k.rsDe(d) {
		if r.Hash == hashPlantilla(d.Template) {
			fmt.Fprintf(&b, "NewReplicaSet:   %s (%d/%d replicas created)\n", r.Name, len(k.podsDe(r)), r.Replicas)
		}
	}
	b.WriteString("Events:          [emulador] los eventos no se emulan\n")
	return ok(b.String())
}

// --- apply -f ---

var camposDeployment = map[string]bool{"apiVersion": true, "kind": true, "metadata": true, "spec": true}

func (k *Cluster) apply(f *sim.Flags, ns string, leer LeerArchivo) Resultado {
	path := f.Get("-f", "")
	if path == "" {
		return fallo("error: must specify one of -f and -k")
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return fallo("error: [emulador] no hay red: aplica un archivo local creado con `nano ARCHIVO`")
	}
	data, err := leer(path)
	if err != nil {
		return fallo("error: the path %q does not exist", path)
	}
	if len(data) > limits.MaxArchivoVirtual {
		return fallo("error: archivo demasiado grande")
	}
	if err := yamlseguro.Validar(data, yamlseguro.Limites{Nodos: 20000, Profundidad: 32, Claves: 256, Documentos: 50}); err != nil {
		return fallo("error: error parsing %s: [emulador] %v", path, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var b strings.Builder
	code := 0
	for i := 0; i < 50; i++ {
		var doc map[string]any
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Resultado{Out: b.String() + fmt.Sprintf("error: error parsing %s: %v\n", path, err), Code: 1}
		}
		if doc == nil {
			continue
		}
		msg, err := k.aplicarDoc(doc, ns)
		if err != nil {
			b.WriteString(err.Error() + "\n")
			code = 1
			continue
		}
		b.WriteString(msg + "\n")
	}
	k.Reconciliar()
	return Resultado{Out: b.String(), Code: code}
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func mapa(m map[string]any, k string) map[string]any {
	x, _ := m[k].(map[string]any)
	return x
}

func etiquetas(m map[string]any) (map[string]string, error) {
	out := map[string]string{}
	for kk, v := range m {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("los valores de labels deben ser texto (%s)", kk)
		}
		out[kk] = s
	}
	return out, nil
}

func noSoportado(m map[string]any, permitidos map[string]bool, donde string) error {
	for kk := range m {
		if !permitidos[kk] {
			return fmt.Errorf("error: [emulador] el campo %s.%s no se emula todavía", donde, kk)
		}
	}
	return nil
}

func (k *Cluster) aplicarDoc(doc map[string]any, nsDefecto string) (string, error) {
	if err := noSoportado(doc, camposDeployment, "manifiesto"); err != nil {
		return "", err
	}
	kind, api := str(doc, "kind"), str(doc, "apiVersion")
	meta := mapa(doc, "metadata")
	if meta == nil {
		return "", errors.New("error: falta metadata")
	}
	if err := noSoportado(meta, map[string]bool{"name": true, "namespace": true, "labels": true, "annotations": true}, "metadata"); err != nil {
		return "", err
	}
	name := str(meta, "name")
	if !reDNS.MatchString(name) {
		return "", fmt.Errorf("error: metadata.name inválido %q", name)
	}
	labels, err := etiquetas(mapa(meta, "labels"))
	if err != nil {
		return "", err
	}
	switch {
	case kind == "Namespace" && api == "v1":
		if n, ok := k.ns[name]; ok && n.Borrado.IsZero() {
			for kk, v := range labels {
				n.Labels[kk] = v
			}
			return fmt.Sprintf("namespace/%s unchanged", name), nil
		}
		k.crearNS(name, labels)
		return fmt.Sprintf("namespace/%s created", name), nil
	case kind == "Deployment" && api == "apps/v1":
		ns := str(meta, "namespace")
		if ns == "" {
			ns = nsDefecto
		}
		if !k.nsExiste(ns) {
			return "", fmt.Errorf("Error from server (NotFound): error when creating: namespaces %q not found", ns)
		}
		spec := mapa(doc, "spec")
		if spec == nil {
			return "", errors.New("error: falta spec")
		}
		if err := noSoportado(spec, map[string]bool{"replicas": true, "selector": true, "template": true}, "spec"); err != nil {
			return "", err
		}
		reps := 1
		if v, ok := spec["replicas"]; ok {
			n, ok := v.(int)
			if !ok || n < 0 || n > 50 {
				return "", errors.New("error: [emulador] spec.replicas debe ser un entero entre 0 y 50")
			}
			reps = n
		}
		sel, err := etiquetas(mapa(mapa(spec, "selector"), "matchLabels"))
		if err != nil || len(sel) == 0 {
			return "", fmt.Errorf("The Deployment %q is invalid: spec.selector: Required value", name)
		}
		tpl := mapa(spec, "template")
		if err := noSoportado(tpl, map[string]bool{"metadata": true, "spec": true}, "spec.template"); err != nil {
			return "", err
		}
		if err := noSoportado(mapa(tpl, "metadata"), map[string]bool{"labels": true}, "spec.template.metadata"); err != nil {
			return "", err
		}
		if err := noSoportado(mapa(tpl, "spec"), map[string]bool{"containers": true}, "spec.template.spec"); err != nil {
			return "", err
		}
		tlabels, err := etiquetas(mapa(mapa(tpl, "metadata"), "labels"))
		if err != nil {
			return "", err
		}
		if !coincide(sel, tlabels) {
			return "", fmt.Errorf("The Deployment %q is invalid: spec.template.metadata.labels: Invalid value: `selector` does not match template `labels`", name)
		}
		cs, _ := mapa(tpl, "spec")["containers"].([]any)
		if len(cs) != 1 {
			return "", errors.New("error: [emulador] solo se emula un contenedor por Pod")
		}
		cm, _ := cs[0].(map[string]any)
		if err := noSoportado(cm, map[string]bool{"name": true, "image": true, "ports": true, "imagePullPolicy": true}, "containers[0]"); err != nil {
			return "", err
		}
		c := Contenedor{Name: str(cm, "name"), Image: str(cm, "image"), ImagePullPolicy: str(cm, "imagePullPolicy")}
		if c.Name == "" || c.Image == "" {
			return "", fmt.Errorf("The Deployment %q is invalid: spec.template.spec.containers[0]: name e image son obligatorios", name)
		}
		if c.ImagePullPolicy == "" {
			c.ImagePullPolicy = pullPolicy(c.Image)
		}
		if ps, ok := cm["ports"].([]any); ok {
			for _, p := range ps {
				pm, _ := p.(map[string]any)
				n, ok := pm["containerPort"].(int)
				if !ok || n < 1 || n > 65535 {
					return "", errors.New("error: containerPort inválido")
				}
				c.Ports = append(c.Ports, n)
			}
		}
		if d, ok := k.deps[key(ns, name)]; ok {
			cambio := d.Replicas != reps || hashPlantilla(d.Template) != hashPlantilla(PlantillaPod{Labels: tlabels, Containers: []Contenedor{c}})
			if !cambio {
				return fmt.Sprintf("deployment.apps/%s unchanged", name), nil
			}
			d.Replicas, d.Template, d.Labels = reps, PlantillaPod{Labels: tlabels, Containers: []Contenedor{c}}, labels
			d.Generation++
			d.RV = k.nextRV()
			return fmt.Sprintf("deployment.apps/%s configured", name), nil
		}
		k.crearDeployment(&Deployment{Name: name, NS: ns, Labels: labels, Replicas: reps, Selector: sel,
			Template: PlantillaPod{Labels: tlabels, Containers: []Contenedor{c}}})
		return fmt.Sprintf("deployment.apps/%s created", name), nil
	}
	return "", fmt.Errorf("error: [emulador] %s %s no se emula todavía (solo v1/Namespace y apps/v1/Deployment)", api, kind)
}
