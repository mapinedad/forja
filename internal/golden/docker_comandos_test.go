//go:build !forja_prereq

package golden_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/emu"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

// Cómo termina nginx:1.30-alpine cuando se le pasa otro comando tras la imagen
// (capturado por test/real/docker-comandos.sh).
func TestDockerComandosIgualQueReal(t *testing.T) {
	archivos, _ := filepath.Glob(filepath.Join(dirGolden(), "docker-comandos", "*.json"))
	if len(archivos) == 0 {
		t.Fatalf("faltan las salidas reales en %s/docker-comandos: ejecuta test/real/docker-comandos.sh en la CI real", dirGolden())
	}
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range archivos {
		var real struct {
			Args     []string `json:"args"`
			Status   string   `json:"status"`
			ExitCode int      `json:"exit_code"`
			Logs     string   `json:"logs"`
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &real); err != nil {
			t.Fatal(err)
		}
		t.Run(filepath.Base(f), func(t *testing.T) {
			s := emu.NuevaSesion(cat, 42, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
			orden := "docker run -d --name forja-cmd nginx:1.30-alpine"
			for _, a := range real.Args {
				orden += " '" + a + "'"
			}
			if sal := s.Exec(orden); sal.Code != 0 {
				t.Fatalf("%s: %s", orden, sal.Out)
			}
			c, _ := s.Docker().InspectNombre("forja-cmd").(map[string]any)
			st, _ := c["State"].(map[string]any)
			if fmt.Sprint(st["Status"], "/", st["ExitCode"]) != fmt.Sprint(real.Status, "/", real.ExitCode) {
				t.Errorf("estado emulado %v/%v, real %s/%d", st["Status"], st["ExitCode"], real.Status, real.ExitCode)
			}
			logs := s.Exec("docker logs forja-cmd").Out
			if want := real.Logs; strings.TrimRight(logs, "\n") != want {
				t.Errorf("logs emulados %q, reales %q", logs, want)
			}
		})
	}
}
