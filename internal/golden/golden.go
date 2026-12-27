// Package golden normaliza las salidas de las herramientas reales y del emulador para
// compararlas (criterio de aceptación: "el emulador se compara con la salida real").
// Qué se compara y qué se ignora está documentado en docs/EMULADOR.md.
package golden

import (
	"regexp"
	"strings"

	"github.com/mapinedad/forja/internal/mission"
)

// Campos de `docker container inspect` que el emulador se compromete a reproducir.
var CamposDocker = []string{
	"Name", "State.Status", "State.Running", "State.ExitCode",
	"Config.Image", "Config.Cmd", "Config.Entrypoint", "Config.ExposedPorts", "Config.StopSignal",
	"HostConfig.PortBindings", "HostConfig.RestartPolicy.Name", "HostConfig.AutoRemove",
}

var reHashRS = regexp.MustCompile(`"([a-z0-9-]+)-[a-z0-9]{6,10}"`)

// Normalizar devuelve una copia comparable del documento según la sonda.
func Normalizar(sonda string, doc any) any {
	switch sonda {
	case mission.SondaDockerContenedor:
		out := map[string]any{}
		for _, c := range CamposDocker {
			if v, ok := get(doc, strings.Split(c, ".")); ok {
				out[c] = v
			}
		}
		return out
	case mission.SondaKubeObjeto:
		d := deepCopy(doc)
		m, _ := d.(map[string]any)
		if meta, ok := m["metadata"].(map[string]any); ok {
			for _, k := range []string{"uid", "resourceVersion", "creationTimestamp", "managedFields", "generateName"} {
				delete(meta, k)
			}
		}
		limpiar(d)
		return d
	case "taller.procesos":
		// Solo los procesos del jugador: los de root (init del contenedor) dependen del motor.
		out := map[string]any{}
		if por, ok := get(doc, []string{"por_comando"}); ok {
			for k, v := range por.(map[string]any) {
				if u, _ := get(v, []string{"usuario"}); u == "forja" {
					out[k] = v
				}
			}
		}
		return out
	case "taller.git":
		// Los hashes de commit dependen de la fecha; los de árbol y blob son deterministas.
		d := deepCopy(doc)
		quitarClave(d, "commit")
		return d
	case "taller.entorno":
		// Se comparan la orden resuelta, el PATH y las variables que no son del entorno base.
		d := deepCopy(doc).(map[string]any)
		if vars, ok := d["variables"].(map[string]any); ok {
			for _, k := range VariablesBase {
				delete(vars, k)
			}
		}
		return d
	}
	return doc
}

// VariablesBase son las variables que ponen Docker, bash o el emulador y que dependen del entorno.
var VariablesBase = []string{"HOME", "HOSTNAME", "LANG", "PATH", "PWD", "OLDPWD", "SHLVL", "_", "TERM", "USER", "LOGNAME", "SHELL", "MAIL"}

func get(doc any, path []string) (any, bool) {
	cur := doc
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[p]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func deepCopy(v any) any {
	switch x := v.(type) {
	case map[string]any:
		o := make(map[string]any, len(x))
		for k, e := range x {
			o[k] = deepCopy(e)
		}
		return o
	case []any:
		o := make([]any, len(x))
		for i, e := range x {
			o[i] = deepCopy(e)
		}
		return o
	}
	return v
}

// limpiar elimina marcas de tiempo, creationTimestamp nulos y hashes de ReplicaSet en mensajes.
func limpiar(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			switch {
			case k == "lastTransitionTime" || k == "lastUpdateTime" || k == "startedAt" || k == "lastProbeTime":
				delete(x, k)
			case k == "creationTimestamp" && e == nil:
				delete(x, k)
			case k == "message":
				if s, ok := e.(string); ok {
					x[k] = reHashRS.ReplaceAllString(s, `"$1-HASH"`)
				}
			default:
				limpiar(e)
			}
		}
	case []any:
		for _, e := range x {
			limpiar(e)
		}
	}
}

// Diferencias lista las rutas en las que a y b difieren (para mensajes de prueba legibles).
func Diferencias(a, b any) []string {
	var out []string
	diff("", a, b, &out)
	return out
}

func diff(p string, a, b any, out *[]string) {
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if aok && bok {
		keys := map[string]bool{}
		for k := range am {
			keys[k] = true
		}
		for k := range bm {
			keys[k] = true
		}
		for k := range keys {
			diff(p+"."+k, am[k], bm[k], out)
		}
		return
	}
	al, aok := a.([]any)
	bl, bok := b.([]any)
	if aok && bok {
		if len(al) != len(bl) {
			*out = append(*out, p+": longitud distinta")
			return
		}
		for i := range al {
			diff(p+"["+itoa(i)+"]", al[i], bl[i], out)
		}
		return
	}
	if !igual(a, b) {
		*out = append(*out, p+": real="+repr(a)+" emulado="+repr(b))
	}
}

func igual(a, b any) bool {
	fa, aok := a.(float64)
	fb, bok := b.(float64)
	if aok && bok {
		return fa == fb
	}
	return repr(a) == repr(b)
}

func itoa(i int) string {
	const d = "0123456789"
	if i < 10 {
		return d[i : i+1]
	}
	return itoa(i/10) + d[i%10:i%10+1]
}

func repr(v any) string {
	switch x := v.(type) {
	case nil:
		return "<ausente>"
	case string:
		return "\"" + x + "\""
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return strings.TrimRight(strings.TrimRight(strconvF(x), "0"), ".")
	case map[string]any, []any:
		return "{…}"
	}
	return "?"
}

func quitarClave(v any, k string) {
	switch x := v.(type) {
	case map[string]any:
		delete(x, k)
		for _, e := range x {
			quitarClave(e, k)
		}
	case []any:
		for _, e := range x {
			quitarClave(e, k)
		}
	}
}
