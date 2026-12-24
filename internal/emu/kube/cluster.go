package kube

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/sim"
	"github.com/mapinedad/forja/internal/limits"
)

// Cluster es el estado emulado de un clúster de un nodo (forja-control-plane).
type Cluster struct {
	clock    *sim.Clock
	rng      *sim.RNG
	rv       int
	ns       map[string]*Namespace
	deps     map[string]*Deployment // ns/name
	rss      map[string]*ReplicaSet
	pods     map[string]*Pod
	imagen   func(ref string) bool // ¿existe la imagen en el registro emulado?
	nextIP   int
	Contexto string
}

// New crea un clúster con los namespaces del sistema.
func New(c *sim.Clock, r *sim.RNG, imagenExiste func(string) bool) *Cluster {
	k := &Cluster{clock: c, rng: r, ns: map[string]*Namespace{}, deps: map[string]*Deployment{},
		rss: map[string]*ReplicaSet{}, pods: map[string]*Pod{}, imagen: imagenExiste, nextIP: 2, Contexto: "kind-forja"}
	for _, n := range []string{"default", "kube-node-lease", "kube-public", "kube-system", "local-path-storage"} {
		k.crearNS(n, nil)
	}
	return k
}

func key(ns, name string) string { return ns + "/" + name }

func (k *Cluster) nextRV() int { k.rv++; return k.rv }

func (k *Cluster) uid() string {
	h := k.rng.Hex(32)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func (k *Cluster) total() int { return len(k.ns) + len(k.deps) + len(k.rss) + len(k.pods) }

func (k *Cluster) crearNS(name string, labels map[string]string) *Namespace {
	l := copiaMapa(labels)
	l["kubernetes.io/metadata.name"] = name
	n := &Namespace{Name: name, Labels: l, UID: k.uid(), RV: k.nextRV(), Created: k.clock.Now()}
	k.ns[name] = n
	return n
}

// AsegurarNamespace crea (o recrea) el namespace de un escenario con sus etiquetas.
func (k *Cluster) AsegurarNamespace(name string, labels map[string]string) {
	if n, ok := k.ns[name]; ok && n.Borrado.IsZero() {
		for kk, v := range labels {
			n.Labels[kk] = v
		}
		return
	}
	k.crearNS(name, labels)
}

// BorrarNamespace elimina un namespace y todo su contenido de inmediato (reset de escenario).
func (k *Cluster) BorrarNamespace(name string) {
	delete(k.ns, name)
	for kk, d := range k.deps {
		if d.NS == name {
			delete(k.deps, kk)
		}
	}
	for kk, r := range k.rss {
		if r.NS == name {
			delete(k.rss, kk)
		}
	}
	for kk, p := range k.pods {
		if p.NS == name {
			delete(k.pods, kk)
		}
	}
}

// nombreContenedor reproduce cómo kubectl deriva el nombre del contenedor a partir de la imagen.
func nombreContenedor(image string) string {
	s := image
	if i := strings.Index(s, "@"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, ":"); i >= 0 {
		s = s[:i]
	}
	return s
}

func pullPolicy(image string) string {
	ref := image
	if strings.Contains(ref, "@") {
		return "IfNotPresent"
	}
	if i := strings.LastIndex(ref, ":"); i < 0 || strings.Contains(ref[i:], "/") || ref[i+1:] == "latest" {
		return "Always"
	}
	return "IfNotPresent"
}

func (k *Cluster) crearDeployment(d *Deployment) {
	d.UID, d.RV, d.Created, d.Generation = k.uid(), k.nextRV(), k.clock.Now(), 1
	d.conds = map[string]*condicion{}
	k.deps[key(d.NS, d.Name)] = d
	k.Reconciliar()
}

// Tick avanza el reloj y reconcilia.
func (k *Cluster) Tick(d time.Duration) {
	k.clock.Advance(d)
	k.Reconciliar()
}

// Reconciliar ejecuta los controladores hasta estabilizar (determinista).
func (k *Cluster) Reconciliar() {
	now := k.clock.Now()
	// Namespaces en Terminating se eliminan al siguiente ciclo.
	for name, n := range k.ns {
		if !n.Borrado.IsZero() && now.After(n.Borrado) {
			k.BorrarNamespace(name)
		}
	}
	// Pods en borrado desaparecen.
	for kk, p := range k.pods {
		if p.Borrando {
			delete(k.pods, kk)
		}
	}
	for _, d := range k.depsOrdenados() {
		k.reconciliarDeployment(d)
	}
	for _, r := range k.rssOrdenados() {
		k.reconciliarRS(r)
	}
	for _, p := range k.pods {
		if p.Phase == "Pending" && p.ImageOK && !now.Before(p.ReadyAt) {
			p.Phase, p.Ready, p.IP = "Running", true, fmt.Sprintf("10.244.0.%d", k.nextIP)
			k.nextIP++
			p.RV = k.nextRV()
		}
	}
	for _, d := range k.depsOrdenados() {
		k.estadoDeployment(d)
	}
}

func (k *Cluster) depsOrdenados() []*Deployment {
	out := make([]*Deployment, 0, len(k.deps))
	for _, d := range k.deps {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i].NS, out[i].Name) < key(out[j].NS, out[j].Name) })
	return out
}

func (k *Cluster) rssOrdenados() []*ReplicaSet {
	out := make([]*ReplicaSet, 0, len(k.rss))
	for _, r := range k.rss {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i].NS, out[i].Name) < key(out[j].NS, out[j].Name) })
	return out
}

func (k *Cluster) rsDe(d *Deployment) []*ReplicaSet {
	var out []*ReplicaSet
	for _, r := range k.rssOrdenados() {
		if r.NS == d.NS && r.Owner == d.Name {
			out = append(out, r)
		}
	}
	return out
}

func (k *Cluster) reconciliarDeployment(d *Deployment) {
	h := hashPlantilla(d.Template)
	name := d.Name + "-" + h
	r, ok := k.rss[key(d.NS, name)]
	if !ok {
		d.Revision++
		if d.Annotations == nil {
			d.Annotations = map[string]string{}
		}
		d.Annotations["deployment.kubernetes.io/revision"] = fmt.Sprint(d.Revision)
		labels := copiaMapa(d.Template.Labels)
		labels["pod-template-hash"] = h
		tpl := PlantillaPod{Labels: labels, Containers: d.Template.Containers}
		r = &ReplicaSet{Name: name, NS: d.NS, Labels: labels, Owner: d.Name, Hash: h, Template: tpl,
			Revision: d.Revision, UID: k.uid(), RV: k.nextRV(), Created: k.clock.Now(), Generation: 1}
		k.rss[key(d.NS, name)] = r
		k.setCond(d, "Progressing", "True", "NewReplicaSetCreated", fmt.Sprintf("Created new replica set %q", name))
	}
	if r.Replicas != d.Replicas {
		r.Replicas = d.Replicas
		r.Generation++
		r.RV = k.nextRV()
	}
	// Los ReplicaSets antiguos se escalan a 0 (estrategia simplificada; ver docs/EMULADOR.md).
	for _, o := range k.rsDe(d) {
		if o != r && o.Replicas != 0 {
			o.Replicas = 0
			o.Generation++
			o.RV = k.nextRV()
		}
	}
	d.ObservedGeneration = d.Generation
}

func (k *Cluster) podsDe(r *ReplicaSet) []*Pod {
	var out []*Pod
	for _, p := range k.pods {
		if p.NS == r.NS && p.Owner == r.Name && !p.Borrando {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Created.Equal(out[j].Created) {
			return out[i].Created.Before(out[j].Created)
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (k *Cluster) reconciliarRS(r *ReplicaSet) {
	pods := k.podsDe(r)
	for len(pods) < r.Replicas && k.total() < limits.MaxObjetosKube {
		name := r.Name + "-" + k.rng.Kube(5)
		if _, dup := k.pods[key(r.NS, name)]; dup {
			continue
		}
		c := r.Template.Containers[0]
		p := &Pod{Name: name, NS: r.NS, Labels: copiaMapa(r.Labels), Owner: r.Name, Container: c,
			Phase: "Pending", Created: k.clock.Now(), ReadyAt: k.clock.Now().Add(2 * time.Second),
			ImageOK: k.imagen(c.Image), UID: k.uid(), RV: k.nextRV()}
		k.pods[key(r.NS, name)] = p
		pods = append(pods, p)
	}
	for len(pods) > r.Replicas {
		p := pods[len(pods)-1]
		delete(k.pods, key(p.NS, p.Name))
		pods = pods[:len(pods)-1]
	}
}

func (k *Cluster) setCond(d *Deployment, typ, status, reason, msg string) {
	now := k.clock.Now()
	c, ok := d.conds[typ]
	if !ok {
		c = &condicion{Type: typ, LastTransition: now}
		d.conds[typ] = c
	}
	if c.Status != status {
		c.LastTransition = now
	}
	if c.Status != status || c.Reason != reason || c.Message != msg {
		c.LastUpdate = now
	}
	c.Status, c.Reason, c.Message = status, reason, msg
}

func (k *Cluster) estadoDeployment(d *Deployment) {
	total, updated, ready := 0, 0, 0
	var nuevo *ReplicaSet
	h := hashPlantilla(d.Template)
	for _, r := range k.rsDe(d) {
		ps := k.podsDe(r)
		total += len(ps)
		for _, p := range ps {
			if p.Ready {
				ready++
			}
		}
		if r.Hash == h {
			nuevo = r
			updated = len(ps)
		}
		rst := map[string]any{"observedGeneration": r.Generation, "replicas": len(ps)}
		rr := 0
		for _, p := range ps {
			if p.Ready {
				rr++
			}
		}
		if len(ps) > 0 {
			rst["fullyLabeledReplicas"] = len(ps)
		}
		if rr > 0 {
			rst["readyReplicas"], rst["availableReplicas"] = rr, rr
		}
		r.statusCache = rst
	}
	available := ready
	maxUnavailable := d.Replicas / 4 // 25 % redondeado hacia abajo
	if available >= d.Replicas-maxUnavailable {
		k.setCond(d, "Available", "True", "MinimumReplicasAvailable", "Deployment has minimum availability.")
	} else {
		k.setCond(d, "Available", "False", "MinimumReplicasUnavailable", "Deployment does not have minimum availability.")
	}
	if nuevo != nil {
		completo := updated == d.Replicas && total == d.Replicas && available == d.Replicas
		switch {
		case completo:
			k.setCond(d, "Progressing", "True", "NewReplicaSetAvailable", fmt.Sprintf("ReplicaSet %q has successfully progressed.", nuevo.Name))
		case d.conds["Progressing"].Reason == "NewReplicaSetCreated" && k.clock.Now().Equal(nuevo.Created):
			// recién creado: se conserva el mensaje de creación
		case k.clock.Now().Sub(nuevo.Created) > 600*time.Second:
			k.setCond(d, "Progressing", "False", "ProgressDeadlineExceeded", fmt.Sprintf("ReplicaSet %q has timed out progressing.", nuevo.Name))
		default:
			k.setCond(d, "Progressing", "True", "ReplicaSetUpdated", fmt.Sprintf("ReplicaSet %q is progressing.", nuevo.Name))
		}
	}
	// terminatingReplicas aparece siempre (0 incluido) en v1.37: verificado contra la salida real (golden).
	terminando := 0
	for _, p := range k.pods {
		if p.NS == d.NS && p.Borrando {
			for _, r := range k.rsDe(d) {
				if p.Owner == r.Name {
					terminando++
				}
			}
		}
	}
	st := map[string]any{"observedGeneration": d.ObservedGeneration, "terminatingReplicas": terminando}
	if total > 0 {
		st["replicas"] = total
	}
	if updated > 0 {
		st["updatedReplicas"] = updated
	}
	if ready > 0 {
		st["readyReplicas"] = ready
		st["availableReplicas"] = available
	}
	if un := d.Replicas - available; un > 0 {
		st["unavailableReplicas"] = un
	}
	var conds []any
	for _, t := range []string{"Available", "Progressing"} {
		if c, ok := d.conds[t]; ok {
			conds = append(conds, map[string]any{
				"lastTransitionTime": ts(c.LastTransition), "lastUpdateTime": ts(c.LastUpdate),
				"message": c.Message, "reason": c.Reason, "status": c.Status, "type": c.Type,
			})
		}
	}
	st["conditions"] = conds
	d.status = st
}

// DeploymentCompleto indica si el rollout terminó, y un texto de progreso.
func (k *Cluster) DeploymentCompleto(d *Deployment) (bool, bool, string) {
	updated, avail := 0, 0
	if v, ok := d.status["updatedReplicas"].(int); ok {
		updated = v
	}
	if v, ok := d.status["availableReplicas"].(int); ok {
		avail = v
	}
	if c, ok := d.conds["Progressing"]; ok && c.Reason == "ProgressDeadlineExceeded" {
		return false, true, ""
	}
	if updated < d.Replicas {
		return false, false, fmt.Sprintf("Waiting for deployment %q rollout to finish: %d out of %d new replicas have been updated...", d.Name, updated, d.Replicas)
	}
	if avail < updated {
		return false, false, fmt.Sprintf("Waiting for deployment %q rollout to finish: %d of %d updated replicas are available...", d.Name, avail, updated)
	}
	return true, false, ""
}

// ObjetoJSON devuelve el objeto como lo decodifica json.Unmarshal, o nil si no existe.
func (k *Cluster) ObjetoJSON(tipo, ns, name string) any {
	var m map[string]any
	switch tipo {
	case "deployment":
		if d, ok := k.deps[key(ns, name)]; ok {
			m = d.json()
		}
	case "replicaset":
		if r, ok := k.rss[key(ns, name)]; ok {
			m = r.json(r.statusCache)
		}
	case "pod":
		if p, ok := k.pods[key(ns, name)]; ok {
			m = p.json()
		}
	case "namespace":
		if n, ok := k.ns[name]; ok {
			m = n.json()
		}
	}
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	var v any
	_ = json.Unmarshal(b, &v)
	return v
}
