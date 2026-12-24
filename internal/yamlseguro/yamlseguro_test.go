package yamlseguro

import (
	"strings"
	"testing"
	"time"
)

var lim = Limites{Nodos: 4000, Profundidad: 24, Claves: 64, Documentos: 1}

func TestRechazaAdversarios(t *testing.T) {
	casos := map[string]string{
		"claves":      strings.Repeat("k: v\n", 12000),
		"duplicadas":  "a: 1\na: 2\n",
		"profundidad": strings.Repeat("[", 5000) + strings.Repeat("]", 5000),
		"alias":       "a: &a [x]\nb: [*a, *a]\n",
		"etiqueta":    "a: !!python/object:os.system x\n",
		"multidoc":    "a: 1\n---\nb: 2\n",
		"nodos":       "l: [" + strings.Repeat("1,", 9000) + "]",
	}
	for n, y := range casos {
		t0 := time.Now()
		if err := Validar([]byte(y), lim); err == nil {
			t.Errorf("%s: debería rechazarse", n)
		}
		if d := time.Since(t0); d > 300*time.Millisecond {
			t.Errorf("%s: %v", n, d)
		}
	}
	if err := Validar([]byte("a: 1\nb: [x, y]\nc: {d: e}\n"), lim); err != nil {
		t.Fatal(err)
	}
}

func FuzzValidar(f *testing.F) {
	f.Add("a: 1\nb: [x]\n")
	f.Fuzz(func(t *testing.T, y string) {
		if len(y) > 2048 {
			return
		}
		_ = Validar([]byte(y), lim)
	})
}
