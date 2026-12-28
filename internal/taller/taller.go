// Package taller define las sondas del "taller": la máquina Linux de las misiones de
// prerrequisitos. Cada sonda es una lista fija de órdenes de solo lectura (argv constante; los
// parámetros de la misión van como argumentos separados, nunca interpolados en un script) y un
// analizador que convierte su salida en un documento JSON.
//
// Las mismas órdenes se ejecutan en el taller real (docker exec, internal/real) y en el emulado
// (el intérprete de internal/emu/shell). Así el emulador se contrasta con la herramienta real y
// el documento resultante es idéntico en los tres modos.
package taller

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/yamlseguro"
)

// Sondas del taller (lista cerrada).
const (
	SondaArchivo  = "taller.archivo"
	SondaUsuario  = "taller.usuario"
	SondaGrupo    = "taller.grupo"
	SondaProcesos = "taller.procesos"
	SondaEntorno  = "taller.entorno"
)

// Contenedor es el nombre del contenedor del taller real.
const Contenedor = "forja-taller"

// MaxContenido es lo máximo que se lee de un archivo (igual que el máximo del emulador).
const MaxContenido = limits.MaxArchivoVirtual

// Ejecutor ejecuta una orden de sonda en el taller como usuario ("root" o "forja").
type Ejecutor interface {
	Run(ctx context.Context, usuario string, argv ...string) (stdout []byte, code int, err error)
}

// Spec son los parámetros de una sonda del taller.
type Spec struct {
	Sonda   string
	Ruta    string
	Formato string
	Nombre  string
}

// Sondear ejecuta la sonda. Devuelve (nil, nil) si el objeto no existe.
func Sondear(ctx context.Context, ej Ejecutor, s Spec) (any, error) {
	switch s.Sonda {
	case SondaArchivo:
		return archivo(ctx, ej, s.Ruta, s.Formato)
	case SondaUsuario:
		return usuario(ctx, ej, s.Nombre)
	case SondaGrupo:
		return grupo(ctx, ej, s.Nombre)
	case SondaProcesos:
		return procesos(ctx, ej)
	case SondaEntorno:
		return entorno(ctx, ej, s.Nombre)
	case SondaGit:
		return gitDoc(ctx, ej, s.Ruta)
	case SondaPuertos:
		return puertos(ctx, ej)
	case SondaResolucion:
		return resolucion(ctx, ej, s.Nombre)
	case SondaCertificado:
		return certificado(ctx, ej, s.Ruta)
	case SondaRed:
		return red(ctx, ej)
	case SondaCortafuegos:
		return cortafuegos(ctx, ej)
	}
	return nil, fmt.Errorf("sonda del taller desconocida %q", s.Sonda)
}

var tipos = map[string]string{"regular file": "archivo", "regular empty file": "archivo", "directory": "directorio", "symbolic link": "enlace"}

func archivo(ctx context.Context, ej Ejecutor, ruta, formato string) (any, error) {
	out, code, err := ej.Run(ctx, "root", "stat", "-c", "%F|%a|%U|%G|%s", "--", ruta)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	f := strings.Split(strings.TrimSpace(string(out)), "|")
	if len(f) != 5 {
		return nil, fmt.Errorf("salida inesperada de stat: %q", out)
	}
	tipo, ok := tipos[f[0]]
	if !ok {
		tipo = "otro"
	}
	tam, _ := strconv.Atoi(f[4])
	doc := map[string]any{"tipo": tipo, "modo": f[1], "propietario": f[2], "grupo": f[3]}
	switch tipo {
	case "archivo":
		doc["tamano"] = float64(tam)
		data, code, err := ej.Run(ctx, "root", "head", "-c", strconv.Itoa(MaxContenido+1), "--", ruta)
		if err != nil {
			return nil, err
		}
		if code != 0 {
			return nil, fmt.Errorf("no se pudo leer %s", ruta)
		}
		if len(data) > MaxContenido {
			doc["truncado"] = true
			data = data[:MaxContenido]
		}
		if !utf8.Valid(data) {
			doc["binario"] = true
			break
		}
		txt := string(data)
		doc["contenido"] = txt
		doc["lineas"] = float64(strings.Count(txt, "\n"))
		if formato != "" {
			datos, err := Decodificar(data, formato)
			if err != nil {
				doc["error_formato"] = err.Error()
			} else {
				doc["datos"] = datos
			}
		}
	case "directorio":
		data, code, err := ej.Run(ctx, "root", "ls", "-1Ap", "--", ruta)
		if err != nil {
			return nil, err
		}
		entradas := map[string]any{}
		if code == 0 {
			for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				if l == "" {
					continue
				}
				if strings.HasSuffix(l, "/") {
					entradas[strings.TrimSuffix(l, "/")] = "directorio"
				} else {
					entradas[l] = "archivo"
				}
			}
		}
		doc["entradas"] = entradas
		doc["num_entradas"] = float64(len(entradas))
	}
	return doc, nil
}

// Decodificar valida y decodifica YAML (todos los documentos) o JSON con los límites de Forja.
// Un YAML de varios documentos devuelve una lista; uno solo, el documento.
func Decodificar(data []byte, formato string) (any, error) {
	switch formato {
	case "json":
		return decodificarJSON(data)
	case "yaml":
		docs, err := yamlseguro.Documentos(data, LimitesYAML)
		if err != nil {
			return nil, err
		}
		var out []any
		for _, n := range docs {
			var v any
			if err := n.Decode(&v); err != nil {
				return nil, err
			}
			out = append(out, normalizar(v))
		}
		if len(out) == 1 {
			return out[0], nil
		}
		return out, nil
	}
	return nil, fmt.Errorf("formato desconocido %q", formato)
}

// LimitesYAML son los límites para los archivos del jugador (admiten anclas y varios documentos).
var LimitesYAML = yamlseguro.Limites{Nodos: 20000, Profundidad: 64, Claves: 1000, Documentos: 100, Etiquetas: true, Alias: true}

func decodificarJSON(data []byte) (any, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// normalizar convierte la salida de yaml.v3 en la forma de encoding/json (claves texto, números float64).
func normalizar(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = normalizar(e)
		}
		return x
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[fmt.Sprint(k)] = normalizar(e)
		}
		return m
	case []any:
		for i, e := range x {
			x[i] = normalizar(e)
		}
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case uint64:
		return float64(x)
	case float32:
		return float64(x)
	}
	return v
}

func usuario(ctx context.Context, ej Ejecutor, nombre string) (any, error) {
	out, code, err := ej.Run(ctx, "root", "getent", "passwd", "--", nombre)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	f := strings.Split(strings.TrimSpace(string(out)), ":")
	if len(f) != 7 {
		return nil, fmt.Errorf("salida inesperada de getent: %q", out)
	}
	uid, _ := strconv.Atoi(f[2])
	gid, _ := strconv.Atoi(f[3])
	gout, code, err := ej.Run(ctx, "root", "id", "-nG", "--", nombre)
	if err != nil {
		return nil, err
	}
	grupos := map[string]any{}
	var lista []any
	if code == 0 {
		for _, g := range strings.Fields(string(gout)) {
			grupos[g] = true
			lista = append(lista, g)
		}
	}
	return map[string]any{"nombre": f[0], "uid": float64(uid), "gid": float64(gid), "home": f[5], "shell": f[6], "grupos": grupos, "lista_grupos": lista}, nil
}

func grupo(ctx context.Context, ej Ejecutor, nombre string) (any, error) {
	out, code, err := ej.Run(ctx, "root", "getent", "group", "--", nombre)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	f := strings.Split(strings.TrimSpace(string(out)), ":")
	if len(f) != 4 {
		return nil, fmt.Errorf("salida inesperada de getent: %q", out)
	}
	gid, _ := strconv.Atoi(f[2])
	miembros := map[string]any{}
	if f[3] != "" {
		for _, m := range strings.Split(f[3], ",") {
			miembros[m] = true
		}
	}
	return map[string]any{"nombre": f[0], "gid": float64(gid), "miembros": miembros}, nil
}

func procesos(ctx context.Context, ej Ejecutor) (any, error) {
	out, code, err := ej.Run(ctx, "root", "ps", "-eo", "user=,stat=,args=")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("ps terminó con %d", code)
	}
	por := map[string]any{}
	total := 0
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		cmd := strings.Join(f[2:], " ")
		if strings.HasPrefix(cmd, "ps -eo ") {
			continue // la propia sonda
		}
		total++
		if prev, ok := por[cmd].(map[string]any); ok {
			prev["cuenta"] = prev["cuenta"].(float64) + 1
			continue
		}
		por[cmd] = map[string]any{"usuario": f[0], "estado": f[1][:1], "cuenta": float64(1)}
	}
	return map[string]any{"por_comando": por, "total": float64(total)}, nil
}

// marcaEntorno separa la salida de env de la de command -v.
const marcaEntorno = "@@forja-comando@@"

// scriptEntorno es constante: el nombre a resolver llega como $1, nunca interpolado.
const scriptEntorno = `env; echo ` + marcaEntorno + `; if [ -n "$1" ]; then command -v -- "$1"; fi; exit 0`

func entorno(ctx context.Context, ej Ejecutor, nombre string) (any, error) {
	// Shell de login del jugador: lee ~/.profile (y este, ~/.bashrc), como una terminal nueva.
	out, _, err := ej.Run(ctx, "forja", "bash", "-lc", scriptEntorno, "bash", nombre)
	if err != nil {
		return nil, err
	}
	envTxt, cmdTxt, _ := strings.Cut(string(out), marcaEntorno+"\n")
	vars := map[string]any{}
	for _, l := range strings.Split(envTxt, "\n") {
		if k, v, ok := strings.Cut(l, "="); ok && k != "" && !strings.ContainsAny(k, " \t") {
			vars[k] = v
		}
	}
	doc := map[string]any{"variables": vars}
	if c := strings.TrimSpace(cmdTxt); c != "" {
		doc["comando"] = c
	}
	if p, ok := vars["PATH"].(string); ok {
		lista := []any{}
		for _, d := range strings.Split(p, ":") {
			lista = append(lista, d)
		}
		doc["path"] = lista
	}
	return doc, nil
}
