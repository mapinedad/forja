package jq

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

const datos = `{"servicios":[{"nombre":"web","puerto":80,"activo":true,"equipo":"frontend"},{"nombre":"api","puerto":8080,"activo":true,"equipo":"backend"},{"nombre":"cache","puerto":6379,"activo":false,"equipo":"backend"},{"nombre":"db","puerto":5432,"activo":true,"equipo":"datos"}],"version":1.5,"meta":{"z":1,"a":"ñ\"x"}}`

var filtros = []string{
	".", ".servicios[0]", ".servicios[] | .nombre", ".servicios[] | select(.activo) | .nombre",
	"[.servicios[] | select(.equipo == \"backend\") | .puerto]", ".servicios | length", ".meta | keys",
	".meta | keys_unsorted", ".servicios | map(.puerto) | add", ".servicios | sort_by(.puerto) | .[0].nombre",
	"{nombre: .servicios[0].nombre, total: (.servicios | length)}", ".version", ".nada // \"defecto\"",
	".servicios | map(select(.puerto > 1000)) | length", ".servicios[-1].nombre", ".servicios[1:3] | map(.nombre)",
	"[.servicios[].equipo] | unique", ".servicios | group_by(.equipo) | map(length)", ".meta | to_entries",
	".servicios | map(.nombre) | join(\",\")", "[.servicios[] | .nombre | ascii_upcase]", ".meta.a | length",
	"[.servicios[] | has(\"puerto\")] | all", ".servicios[] | select(.nombre | startswith(\"c\")) | .puerto",
}

// Compara con jq real si está instalado (la CI lo instala: los resultados deben ser idénticos).
func TestIgualQueJqReal(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil || runtime.GOOS == "windows" {
		t.Skip("sin jq en un sistema tipo Unix")
	}
	vs, err := Decodificar([]byte(datos))
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []bool{false, true} {
		for _, f := range filtros {
			args := []string{f}
			if raw {
				args = []string{"-r", f}
			}
			cmd := exec.Command("jq", args...)
			cmd.Stdin = strings.NewReader(datos)
			cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
			real, err := cmd.Output()
			if err != nil {
				t.Fatalf("jq real %q: %v", f, err)
			}
			fl, err := Compilar(f)
			if err != nil {
				t.Fatalf("%q: %v", f, err)
			}
			res, err := fl(vs[0])
			if err != nil {
				t.Fatalf("%q: %v", f, err)
			}
			var b strings.Builder
			for _, r := range res {
				b.WriteString(Formatear(r, false, raw) + "\n")
			}
			if b.String() != string(real) {
				t.Errorf("%q (raw=%v):\n--- real\n%s--- emulado\n%s", f, raw, real, b.String())
			}
		}
	}
}

func FuzzJq(f *testing.F) {
	for _, s := range filtros {
		f.Add(s)
	}
	vs, _ := Decodificar([]byte(datos))
	f.Fuzz(func(t *testing.T, filtro string) {
		if len(filtro) > 512 {
			return
		}
		fl, err := Compilar(filtro)
		if err != nil {
			return
		}
		_, _ = fl(vs[0])
	})
}
