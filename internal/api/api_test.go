package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

var t0 = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)

func catalogo(t *testing.T) *mission.Catalogo {
	t.Helper()
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func motor(t *testing.T) *Motor { return Nuevo(catalogo(t), 1, t0) }

// motorModulo arranca un motor como lo hace la web (D22): vacío, y luego "cargar" con el paquete
// del módulo y el índice de todas las misiones.
func motorModulo(t *testing.T, modulo string) *Motor {
	t.Helper()
	c := catalogo(t)
	paq, err := mission.Paquete(missions.FS, c, modulo)
	if err != nil {
		t.Fatal(err)
	}
	m := NuevoSinMisiones(1, t0)
	if r := call(t, m, "cargar", map[string]any{"indice": mission.IndiceDe(c), "archivos": paq}); r["ok"] != true {
		t.Fatal(r)
	}
	return m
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

func TestErroresSinPanic(t *testing.T) {
	m := motor(t)
	for _, c := range [][2]string{{"nada", "{}"}, {"mision", `{"id":"x"}`}, {"exec", "no-json"}, {"importar", `{"json":"{}"}`}, {"escribir", `{"ruta":"/etc/passwd","contenido":"x"}`}} {
		out := m.Llamar(c[0], c[1])
		if !strings.Contains(out, `"ok":false`) {
			t.Errorf("%s: %s", c[0], out)
		}
	}
}

func TestCargarRechaza(t *testing.T) {
	c := catalogo(t)
	paq, err := mission.Paquete(missions.FS, c, mission.ModuloPrereq)
	if err != nil {
		t.Fatal(err)
	}
	ix := mission.IndiceDe(c)
	if r := call(t, NuevoSinMisiones(1, t0), "iniciar", map[string]string{"id": "prereq-001-terminal"}); r["ok"] != false {
		t.Fatal("sin cargar no debe poder iniciarse nada")
	}
	trucado := mission.Indice{}
	for k, v := range ix {
		trucado[k] = v
	}
	trucado["prereq-001-terminal"] = mission.Meta{XP: 9999, Pistas: 3}
	conRuta := map[string]string{"../../etc/passwd": "x"}
	for k, v := range paq {
		conRuta[k] = v
	}
	sinPolitica := map[string]string{}
	for k, v := range paq {
		if k != "policy/imagenes.yaml" {
			sinPolitica[k] = v
		}
	}
	malo := map[string]string{}
	for k, v := range paq {
		malo[k] = v
	}
	malo["prereq/prereq-001-terminal/mision.yaml"] += "\nshell: rm -rf /\n"
	casos := map[string]map[string]any{
		"índice que no coincide": {"indice": trucado, "archivos": paq},
		"ruta fuera":             {"indice": ix, "archivos": conRuta},
		"sin política":           {"indice": ix, "archivos": sinPolitica},
		"misión maliciosa":       {"indice": ix, "archivos": malo},
		"demasiado grande":       {"indice": ix, "archivos": map[string]string{"a/b/mision.yaml": strings.Repeat("x", 5<<20)}},
	}
	for nombre, a := range casos {
		if r := call(t, NuevoSinMisiones(1, t0), "cargar", a); r["ok"] != false {
			t.Errorf("%s: debería rechazarse", nombre)
		}
	}
	m := motorModulo(t, mission.ModuloPrereq)
	if r := call(t, m, "cargar", map[string]any{"indice": ix, "archivos": paq}); r["ok"] != false {
		t.Error("cargar dos veces debería rechazarse")
	}
}

// Un motor de un módulo no pierde el progreso ganado en el otro (D22).
func TestProgresoEntreModulos(t *testing.T) {
	m := motorModulo(t, mission.ModuloPrereq)
	in := `{"formato":"forja-progreso","version":1,"xp":0,"misiones":{"docker-001-primer-contenedor":{"completada":true,"pistas_usadas":1,"intentos":1,"xp":0}}}`
	if r := call(t, m, "importar", map[string]string{"json": in}); r["ok"] != true || r["datos"].(map[string]any)["xp_total"].(float64) != 45 {
		t.Fatal(r)
	}
	exp := call(t, m, "exportar", nil)["datos"].(string)
	if !strings.Contains(exp, "docker-001-primer-contenedor") {
		t.Fatalf("se perdió el progreso del otro módulo:\n%s", exp)
	}
}
