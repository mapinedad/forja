// Package kube emula un API server de Kubernetes mínimo, los controladores de Deployment y
// ReplicaSet, y un subconjunto de kubectl. Lo que emula y lo que no está en docs/EMULADOR.md.
package kube

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"
)

// Version de Kubernetes que emula (la de los exámenes y del clúster kind fijado).
const Version = "v1.37.0"

// LabelMision marca lo que crea Forja en el clúster.
const LabelMision = "forja.mapinedad.github.io/mision"

type Contenedor struct {
	Name            string
	Image           string
	ImagePullPolicy string
	Ports           []int
}

type PlantillaPod struct {
	Labels     map[string]string
	Containers []Contenedor
}

type Namespace struct {
	Name    string
	Labels  map[string]string
	UID     string
	RV      int
	Created time.Time
	Borrado time.Time // si no es cero, está en Terminating
}

type Deployment struct {
	Name, NS            string
	Labels, Annotations map[string]string
	Replicas            int
	Selector            map[string]string
	Template            PlantillaPod
	Generation          int
	ObservedGeneration  int
	UID                 string
	RV                  int
	Created             time.Time
	Revision            int
	conds               map[string]*condicion
	status              map[string]any
}

type condicion struct {
	Type, Status, Reason, Message string
	LastUpdate, LastTransition    time.Time
}

type ReplicaSet struct {
	Name, NS    string
	Labels      map[string]string
	Owner       string // nombre del Deployment
	Hash        string
	Replicas    int
	Template    PlantillaPod
	Revision    int
	UID         string
	RV          int
	Created     time.Time
	Generation  int
	statusCache map[string]any
}

type Pod struct {
	Name, NS  string
	Labels    map[string]string
	Owner     string // ReplicaSet
	Container Contenedor
	Phase     string
	Ready     bool
	Created   time.Time
	ReadyAt   time.Time
	ImageOK   bool
	IP        string
	UID       string
	RV        int
	Borrando  bool
}

// hashPlantilla calcula un hash estable de la plantilla (análogo al pod-template-hash; el
// algoritmo exacto de Kubernetes no se reproduce, por eso el golden lo normaliza).
func hashPlantilla(t PlantillaPod) string {
	b, _ := json.Marshal(t)
	h := fnv.New32a()
	h.Write(b)
	v := h.Sum32()
	const alfabeto = "bcdfghjklmnpqrstvwxz2456789"
	out := make([]byte, 0, 10)
	for i := 0; i < 10; i++ {
		out = append(out, alfabeto[v%uint32(len(alfabeto))])
		v = v/uint32(len(alfabeto)) + uint32(i)*2654435761
	}
	return string(out)
}

func copiaMapa(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func mapaAny(m map[string]string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func selectorTexto(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	return strings.Join(parts, ",")
}

func coincide(sel, labels map[string]string) bool {
	for k, v := range sel {
		if labels[k] != v {
			return false
		}
	}
	return true
}

// parseSelector analiza selectores de igualdad: a=b,c=d (también a==b).
func parseSelector(s string) (map[string]string, error) {
	out := map[string]string{}
	if s == "" {
		return out, nil
	}
	for _, p := range strings.Split(s, ",") {
		p = strings.ReplaceAll(p, "==", "=")
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" || strings.ContainsAny(p, "!()") {
			return nil, fmt.Errorf("[emulador] solo se soportan selectores de igualdad (clave=valor): %q", p)
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

// --- Representación JSON (lo que devuelve `kubectl get -o json`) ---

func (c Contenedor) json() map[string]any {
	m := map[string]any{
		"image":                    c.Image,
		"imagePullPolicy":          c.ImagePullPolicy,
		"name":                     c.Name,
		"resources":                map[string]any{},
		"terminationMessagePath":   "/dev/termination-log",
		"terminationMessagePolicy": "File",
	}
	if len(c.Ports) > 0 {
		var ps []any
		for _, p := range c.Ports {
			ps = append(ps, map[string]any{"containerPort": p, "protocol": "TCP"})
		}
		m["ports"] = ps
	}
	return m
}

func (t PlantillaPod) json() map[string]any {
	var cs []any
	for _, c := range t.Containers {
		cs = append(cs, c.json())
	}
	return map[string]any{
		"metadata": map[string]any{"labels": mapaAny(t.Labels)},
		"spec": map[string]any{
			"containers":                    cs,
			"dnsPolicy":                     "ClusterFirst",
			"restartPolicy":                 "Always",
			"schedulerName":                 "default-scheduler",
			"securityContext":               map[string]any{},
			"terminationGracePeriodSeconds": 30,
		},
	}
}

func (n *Namespace) json() map[string]any {
	status := map[string]any{"phase": "Active"}
	meta := map[string]any{
		"creationTimestamp": ts(n.Created), "labels": mapaAny(n.Labels), "name": n.Name,
		"resourceVersion": fmt.Sprint(n.RV), "uid": n.UID,
	}
	if !n.Borrado.IsZero() {
		status["phase"] = "Terminating"
		meta["deletionTimestamp"] = ts(n.Borrado)
	}
	return map[string]any{
		"apiVersion": "v1", "kind": "Namespace", "metadata": meta,
		"spec": map[string]any{"finalizers": []any{"kubernetes"}}, "status": status,
	}
}

func (d *Deployment) json() map[string]any {
	meta := map[string]any{
		"creationTimestamp": ts(d.Created), "generation": d.Generation, "labels": mapaAny(d.Labels),
		"name": d.Name, "namespace": d.NS, "resourceVersion": fmt.Sprint(d.RV), "uid": d.UID,
	}
	if len(d.Annotations) > 0 {
		meta["annotations"] = mapaAny(d.Annotations)
	}
	return map[string]any{
		"apiVersion": "apps/v1", "kind": "Deployment", "metadata": meta,
		"spec": map[string]any{
			"progressDeadlineSeconds": 600,
			"replicas":                d.Replicas,
			"revisionHistoryLimit":    10,
			"selector":                map[string]any{"matchLabels": mapaAny(d.Selector)},
			"strategy": map[string]any{
				"rollingUpdate": map[string]any{"maxSurge": "25%", "maxUnavailable": "25%"},
				"type":          "RollingUpdate",
			},
			"template": d.Template.json(),
		},
		"status": d.status,
	}
}

func (r *ReplicaSet) json(st map[string]any) map[string]any {
	return map[string]any{
		"apiVersion": "apps/v1", "kind": "ReplicaSet",
		"metadata": map[string]any{
			"annotations": map[string]any{
				"deployment.kubernetes.io/desired-replicas": fmt.Sprint(r.Replicas),
				"deployment.kubernetes.io/max-replicas":     fmt.Sprint(r.Replicas + (r.Replicas+3)/4),
				"deployment.kubernetes.io/revision":         fmt.Sprint(r.Revision),
			},
			"creationTimestamp": ts(r.Created), "generation": r.Generation, "labels": mapaAny(r.Labels),
			"name": r.Name, "namespace": r.NS, "resourceVersion": fmt.Sprint(r.RV), "uid": r.UID,
			"ownerReferences": []any{map[string]any{
				"apiVersion": "apps/v1", "blockOwnerDeletion": true, "controller": true,
				"kind": "Deployment", "name": r.Owner,
			}},
		},
		"spec": map[string]any{
			"replicas": r.Replicas,
			"selector": map[string]any{"matchLabels": mapaAny(r.Labels)},
			"template": r.Template.json(),
		},
		"status": st,
	}
}

func (p *Pod) json() map[string]any {
	ready := "False"
	if p.Ready {
		ready = "True"
	}
	cs := map[string]any{"image": p.Container.Image, "name": p.Container.Name, "ready": p.Ready, "restartCount": 0, "started": p.Ready}
	switch {
	case p.Ready:
		cs["state"] = map[string]any{"running": map[string]any{"startedAt": ts(p.ReadyAt)}}
	case !p.ImageOK && p.Phase == "Pending" && !p.ReadyAt.IsZero():
		cs["state"] = map[string]any{"waiting": map[string]any{"reason": "ImagePullBackOff", "message": "Back-off pulling image \"" + p.Container.Image + "\""}}
	default:
		cs["state"] = map[string]any{"waiting": map[string]any{"reason": "ContainerCreating"}}
	}
	status := map[string]any{
		"phase": p.Phase,
		"conditions": []any{
			map[string]any{"type": "Ready", "status": ready},
			map[string]any{"type": "ContainersReady", "status": ready},
			map[string]any{"type": "PodScheduled", "status": "True"},
		},
		"containerStatuses": []any{cs},
	}
	if p.IP != "" {
		status["podIP"] = p.IP
	}
	tpl := PlantillaPod{Containers: []Contenedor{p.Container}}.json()
	spec := tpl["spec"].(map[string]any)
	spec["nodeName"] = "forja-control-plane"
	return map[string]any{
		"apiVersion": "v1", "kind": "Pod",
		"metadata": map[string]any{
			"creationTimestamp": ts(p.Created), "generateName": p.Owner + "-", "labels": mapaAny(p.Labels),
			"name": p.Name, "namespace": p.NS, "resourceVersion": fmt.Sprint(p.RV), "uid": p.UID,
			"ownerReferences": []any{map[string]any{
				"apiVersion": "apps/v1", "blockOwnerDeletion": true, "controller": true,
				"kind": "ReplicaSet", "name": p.Owner,
			}},
		},
		"spec":   spec,
		"status": status,
	}
}
