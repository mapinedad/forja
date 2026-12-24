package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func motor(t *testing.T) *Motor {
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	return Nuevo(c, 1, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
}

func call(t *testing.T, m *Motor, metodo string, a any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(a)
	var r map[string]any
	if err := json.Unmarshal([]byte(m.Llamar(metodo, string(b))), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFlujoCompleto(t *testing.T) {
	m := motor(t)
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
	m2 := motor(t)
	if r := call(t, m2, "importar", map[string]string{"json": exp}); r["datos"].(map[string]any)["xp_total"].(float64) != 45 {
		t.Fatal(r)
	}
	mis := call(t, m2, "mision", map[string]string{"id": "docker-001-primer-contenedor"})["datos"].(map[string]any)
	if len(mis["pistas_vistas"].([]any)) != 1 {
		t.Fatal("solo deben verse las pistas usadas")
	}
}

func TestErroresSinPanic(t *testing.T) {
	m := motor(t)
	for _, c := range [][2]string{{"nada", "{}"}, {"mision", `{"id":"x"}`}, {"exec", "no-json"}, {"importar", `{"json":"{}"}`}, {"escribir", `{"ruta":"/etc/passwd","contenido":"x"}`}} {
		out := m.Llamar(c[0], c[1])
		if !strings.Contains(out, `"ok":false`) {
			t.Errorf("%s: %s", c[0], out)
		}
	}
}
