package emu

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

var t0 = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

func catalogo(t testing.TB) *mission.Catalogo {
	t.Helper()
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// LineasScript devuelve los comandos de un script de solución (sin shebang, comentarios ni `set`).
func LineasScript(t testing.TB, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "set ") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// Criterio de aceptación en modo emulado: la solución correcta pasa y la incorrecta falla.
func TestSolucionesEnEmulador(t *testing.T) {
	cat := catalogo(t)
	for _, m := range cat.Todas() {
		if !m.TieneModo(mission.ModoEmulado) {
			continue
		}
		if !ModuloCompilado(m.Modulo()) {
			continue // la prueba de su módulo la cubre (make test-modulos)
		}
		dir := filepath.Join("..", "..", "missions", m.Ruta, m.ID)
		for _, caso := range []struct {
			script string
			quiere bool
		}{{m.Pruebas.Correcta, true}, {m.Pruebas.Incorrecta, false}} {
			t.Run(m.ID+"/"+caso.script, func(t *testing.T) {
				s := NuevaSesion(cat, 42, t0)
				if _, err := s.Iniciar(m.ID); err != nil {
					t.Fatal(err)
				}
				// El script completo se ejecuta en la terminal emulada, igual que en el taller real
				// (forja shell < solucion.sh) o en el anfitrión (bash solucion.sh).
				src, err := os.ReadFile(filepath.Join(dir, caso.script))
				if err != nil {
					t.Fatal(err)
				}
				if sal := s.Exec(string(src)); sal.Code != 0 {
					t.Fatalf("%s terminó con %d:\n%s", caso.script, sal.Code, sal.Out)
				}
				inf, _, err := s.Validar(m.ID)
				if err != nil {
					t.Fatal(err)
				}
				if inf.OK != caso.quiere {
					t.Fatalf("validación=%v, quiero %v\n%s", inf.OK, caso.quiere, inf.Texto())
				}
			})
		}
	}
}
