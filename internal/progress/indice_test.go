package progress

import (
	"strings"
	"testing"

	"github.com/mapinedad/forja/internal/mission"
)

// D22: el motor de un módulo solo carga sus misiones, pero valida el progreso con el índice de
// todas. Importar y exportar no debe perder lo ganado en misiones de otros módulos.
func TestImportarConIndiceConservaOtrosModulos(t *testing.T) {
	ix := mission.Indice{
		"prereq-001-terminal":          {XP: 40, Pistas: 3},
		"docker-001-primer-contenedor": {XP: 50, Pistas: 3},
	}
	in := `{"formato":"forja-progreso","version":1,"xp":999,"misiones":{
		"prereq-001-terminal":{"completada":true,"pistas_usadas":1,"intentos":2,"xp":999},
		"docker-001-primer-contenedor":{"completada":true,"pistas_usadas":0,"intentos":1,"xp":0},
		"mision-retirada":{"completada":true,"pistas_usadas":0,"intentos":1,"xp":10}}}`
	p, err := Importar([]byte(in), ix)
	if err != nil {
		t.Fatal(err)
	}
	if p.XP != 36+50 {
		t.Fatalf("XP recalculada = %d, quiero 86 (40 con una pista + 50)", p.XP)
	}
	if _, ok := p.Misiones["mision-retirada"]; ok {
		t.Error("una misión que no está en el índice debe ignorarse")
	}
	out, err := p.Exportar()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "docker-001-primer-contenedor") {
		t.Error("el progreso de otro módulo se perdió al exportar")
	}
	if _, err := Importar([]byte(strings.Replace(in, `"pistas_usadas":0,"intentos":1,"xp":0`, `"pistas_usadas":4,"intentos":1,"xp":0`, 1)), ix); err == nil {
		t.Error("más pistas de las que tiene la misión: debe rechazarse")
	}
}

func TestParseIndiceAcota(t *testing.T) {
	for _, mal := range []string{`{"../x":{"xp":1,"pistas":1}}`, `{"a":{"xp":-1,"pistas":1}}`, `{"a":{"xp":1,"pistas":99}}`, `[]`} {
		if _, err := mission.ParseIndice([]byte(mal)); err == nil {
			t.Errorf("%s: debería rechazarse", mal)
		}
	}
}
