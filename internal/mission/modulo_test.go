package mission_test

import (
	"strings"
	"testing"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func TestModuloDeCadaMision(t *testing.T) {
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]string{
		"prereq-001-terminal":          mission.ModuloPrereq,
		"prereq-030-git-commit":        mission.ModuloPrereq,
		"docker-001-primer-contenedor": mission.ModuloContenedores,
		"k8s-010-deployment":           mission.ModuloContenedores,
	}
	for id, mod := range quiero {
		m, ok := cat.Get(id)
		if !ok {
			t.Fatalf("falta %s", id)
		}
		if m.Modulo() != mod {
			t.Errorf("%s: módulo %q, quiero %q", id, m.Modulo(), mod)
		}
	}
	for _, m := range cat.Todas() {
		if m.Modulo() == "" {
			t.Errorf("%s sin módulo", m.ID)
		}
	}
}

// Los paquetes que se publican en la web solo llevan datos: nunca los scripts de solución (T3).
func TestPaquetesSinSoluciones(t *testing.T) {
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, mod := range mission.Modulos {
		paq, err := mission.Paquete(missions.FS, cat, mod)
		if err != nil {
			t.Fatal(err)
		}
		for ruta := range paq {
			if !strings.HasSuffix(ruta, "/mision.yaml") && !strings.HasSuffix(ruta, "/es.md") && ruta != "policy/imagenes.yaml" {
				t.Errorf("%s: archivo inesperado en el paquete: %s", mod, ruta)
			}
		}
		total += len(paq) - 1
	}
	if total != 2*len(cat.Todas()) {
		t.Errorf("los paquetes cubren %d archivos, quiero %d (dos por misión)", total, 2*len(cat.Todas()))
	}
}
