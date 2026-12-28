//go:build !forja_contenedores

package api

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mapinedad/forja/internal/mission"
)

// La web juega una misión del taller a través del motor del módulo prereq.
func TestFlujoPrereq(t *testing.T) {
	m := motorModulo(t, mission.ModuloPrereq)
	const id = "prereq-001-terminal"
	if r := call(t, m, "iniciar", map[string]string{"id": id}); r["ok"] != true {
		t.Fatal(r)
	}
	if r := call(t, m, "iniciar", map[string]string{"id": "docker-001-primer-contenedor"}); r["ok"] != false {
		t.Fatal("una misión de otro módulo no está cargada en este motor")
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "missions", "prereq", id, "solucion", "correcta.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if r := call(t, m, "exec", map[string]string{"linea": string(src)}); r["datos"].(map[string]any)["code"].(float64) != 0 {
		t.Fatal(r)
	}
	r := call(t, m, "validar", map[string]string{"id": id})
	if r["datos"].(map[string]any)["informe"].(map[string]any)["ok"] != true {
		t.Fatal(r)
	}
}
