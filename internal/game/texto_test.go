package game

import (
	"strings"
	"testing"

	"github.com/mapinedad/forja/internal/check"
	"github.com/mapinedad/forja/internal/mission"
)

// Si falta el contenedor, el informe dice dónde mirar su nombre real.
func TestTextoContenedorAusenteOrienta(t *testing.T) {
	inf := Informe{Validaciones: []InformeValidacion{{
		Sonda: mission.SondaDockerContenedor, Objeto: "forja-web",
		Resultados: []check.Resultado{{OK: false}},
	}}}
	txt := inf.Texto()
	if !strings.Contains(txt, "no existe") || !strings.Contains(txt, "docker ps -a") {
		t.Fatalf("informe sin orientación:\n%s", txt)
	}
}
