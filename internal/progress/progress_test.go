package progress

import (
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func cat(t *testing.T) *mission.Catalogo {
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIdaYVuelta(t *testing.T) {
	c := cat(t)
	m, _ := c.Get("docker-001-primer-contenedor")
	p := Nuevo()
	p.PistaUsada(m)
	if xp := p.Intento(m, false, time.Now()); xp != 0 {
		t.Fatal("un intento fallido no da XP")
	}
	if xp := p.Intento(m, true, time.Now()); xp != 45 {
		t.Fatalf("xp=%d, quiero 45 (50 - 10%%)", xp)
	}
	if xp := p.Intento(m, true, time.Now()); xp != 0 {
		t.Fatal("la XP se otorga una sola vez")
	}
	b, err := p.Exportar()
	if err != nil {
		t.Fatal(err)
	}
	q, err := Importar(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if q.XP != 45 || !q.Misiones[m.ID].Completada || q.Misiones[m.ID].Intentos != 3 {
		t.Fatalf("%+v", q)
	}
}

func TestImportarNoConfiaEnXP(t *testing.T) {
	c := cat(t)
	in := `{"formato":"forja-progreso","version":1,"xp":999999,"misiones":{"docker-001-primer-contenedor":{"completada":true,"pistas_usadas":0,"intentos":1,"xp":999999}}}`
	p, err := Importar([]byte(in), c)
	if err != nil {
		t.Fatal(err)
	}
	if p.XP != 50 {
		t.Fatalf("xp=%d", p.XP)
	}
}

func TestImportarRechaza(t *testing.T) {
	c := cat(t)
	malos := []string{
		`{"formato":"otro","version":1,"xp":0,"misiones":{}}`,
		`{"formato":"forja-progreso","version":1,"xp":0,"misiones":{},"extra":1}`,
		`{"formato":"forja-progreso","version":1,"xp":0,"misiones":{"../x":{}}}`,
		`{"formato":"forja-progreso","version":1,"xp":0,"misiones":{"docker-001-primer-contenedor":{"pistas_usadas":99}}}`,
		`{"formato":"forja-progreso","version":1,"xp":0,"misiones":{}} {}`,
		strings.Repeat(" ", 2<<20),
	}
	for _, m := range malos {
		if _, err := Importar([]byte(m), c); err == nil {
			t.Errorf("debería rechazar %.60q", m)
		}
	}
}

func FuzzImportar(f *testing.F) {
	f.Add(`{"formato":"forja-progreso","version":1,"xp":0,"misiones":{}}`)
	c, _ := mission.LoadFS(missions.FS)
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 { // ver la nota de FuzzParse: la entrada grande la cubre TestImportarRechaza
			return
		}
		_, _ = Importar([]byte(s), c)
	})
}
