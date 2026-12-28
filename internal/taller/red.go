package taller

import (
	"context"
	"fmt"
	"strings"
)

// Sondas de red del taller.
const (
	SondaPuertos    = "taller.puertos"
	SondaResolucion = "taller.resolucion"
)

// Servicio es un contenedor auxiliar de la red de Forja (catálogo cerrado en Go: las misiones
// solo lo nombran). Se sirve con nginx fijado por digest; el emulador sirve el mismo contenido.
type Servicio struct {
	Nombre     string
	Contenedor string
	Alias      string
	Imagen     string // ref@digest
	Puerto     int
	Raiz       string            // carpeta de documentos dentro del contenedor
	Archivos   map[string]string // ruta relativa a Raiz → contenido
	IPEmulada  string
}

// Servicios es el catálogo.
var Servicios = map[string]Servicio{
	"web": {
		Nombre: "web", Contenedor: "forja-svc-web", Alias: "web.forja.test", Puerto: 80,
		Imagen: "nginx:1.30-alpine@sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce",
		Raiz:   "/usr/share/nginx/html", IPEmulada: "172.30.0.3",
		Archivos: map[string]string{
			"index.html":       "<h1>Forja</h1>\n",
			"api/estado.json":  "{\"estado\":\"ok\",\"version\":3}\n",
			"api/equipos.json": "[{\"nombre\":\"backend\",\"miembros\":4},{\"nombre\":\"frontend\",\"miembros\":3}]\n",
		},
	},
}

// alcance clasifica una dirección local de ss.
func alcance(dir string) string {
	switch {
	case dir == "0.0.0.0" || dir == "*" || dir == "[::]" || dir == "::":
		return "todas"
	case strings.HasPrefix(dir, "127.") || dir == "[::1]" || dir == "::1":
		return "local"
	}
	return dir
}

func puertos(ctx context.Context, ej Ejecutor) (any, error) {
	out, code, err := ej.Run(ctx, "root", "ss", "-Hltnu")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("ss terminó con %d", code)
	}
	tcp, udp := map[string]any{}, map[string]any{}
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 5 {
			continue
		}
		i := strings.LastIndex(f[4], ":")
		if i < 0 {
			continue
		}
		dir, puerto := f[4][:i], f[4][i+1:]
		dir = strings.SplitN(dir, "%", 2)[0]
		if dir == "127.0.0.11" {
			continue // el DNS interno de Docker, no es del jugador
		}
		dest := tcp
		if f[0] == "udp" {
			dest = udp
		}
		a := alcance(dir)
		if prev, ok := dest[puerto].(map[string]any); ok && prev["alcance"] == "todas" {
			continue
		}
		dest[puerto] = map[string]any{"alcance": a}
	}
	return map[string]any{"tcp": tcp, "udp": udp}, nil
}

func resolucion(ctx context.Context, ej Ejecutor, nombre string) (any, error) {
	out, code, err := ej.Run(ctx, "root", "getent", "hosts", "--", nombre)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	dirs := map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f := strings.Fields(l); len(f) > 0 {
			dirs[f[0]] = true
		}
	}
	return map[string]any{"direcciones": dirs}, nil
}
