//go:build !forja_prereq

package api

import (
	"testing"

	"github.com/mapinedad/forja/internal/mission"
)

func TestFlujoCompleto(t *testing.T) {
	m := motorModulo(t, mission.ModuloContenedores)
	if r := call(t, m, "misiones", nil); r["ok"] != true || len(r["datos"].([]any)) < 2 {
		t.Fatal(r)
	}
	call(t, m, "iniciar", map[string]string{"id": "docker-001-primer-contenedor"})
	call(t, m, "pista", map[string]string{"id": "docker-001-primer-contenedor"})
	r := call(t, m, "exec", map[string]string{"linea": "docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine"})
	if r["datos"].(map[string]any)["code"].(float64) != 0 {
		t.Fatal(r)
	}
	r = call(t, m, "validar", map[string]string{"id": "docker-001-primer-contenedor"})
	d := r["datos"].(map[string]any)
	if d["informe"].(map[string]any)["ok"] != true || d["xp_nueva"].(float64) != 45 {
		t.Fatal(r)
	}
	exp := call(t, m, "exportar", nil)["datos"].(string)
	m2 := motorModulo(t, mission.ModuloContenedores)
	if r := call(t, m2, "importar", map[string]string{"json": exp}); r["datos"].(map[string]any)["xp_total"].(float64) != 45 {
		t.Fatal(r)
	}
	mis := call(t, m2, "mision", map[string]string{"id": "docker-001-primer-contenedor"})["datos"].(map[string]any)
	if len(mis["pistas_vistas"].([]any)) != 1 {
		t.Fatal("solo deben verse las pistas usadas")
	}
}
