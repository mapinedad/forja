package mission_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func TestCatalogoEmbebido(t *testing.T) {
	c, err := mission.LoadFS(missions.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"docker-001-primer-contenedor", "k8s-010-deployment"} {
		m, ok := c.Get(id)
		if !ok {
			t.Fatalf("falta %s", id)
		}
		for _, modo := range []string{"emulado", "codespaces", "local"} {
			if !m.TieneModo(modo) {
				t.Errorf("%s: falta modo %s", id, modo)
			}
		}
	}
}

func TestSolucionesNoEmbebidas(t *testing.T) {
	err := fs.WalkDir(missions.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(p, "solucion") || strings.HasSuffix(p, ".sh") {
			t.Errorf("el binario no debe contener %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Cada misión cumple el JSON Schema publicado y sus scripts de prueba existen en el repo.
func TestEsquemaYScripts(t *testing.T) {
	sch, err := jsonschema.NewCompiler().Compile("../../missions/schema/mission.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("../../missions/*/*/mision.yaml")
	if len(files) == 0 {
		t.Fatal("no hay misiones")
	}
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		var v any
		if err := yaml.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(v)
		inst, _ := jsonschema.UnmarshalJSON(strings.NewReader(string(b)))
		if err := sch.Validate(inst); err != nil {
			t.Errorf("%s: %v", f, err)
		}
		m, err := mission.Parse(raw, mustRead(t, filepath.Join(filepath.Dir(f), "es.md")))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{m.Pruebas.Correcta, m.Pruebas.Incorrecta} {
			if _, err := os.Stat(filepath.Join(filepath.Dir(f), s)); err != nil {
				t.Errorf("%s: falta %s", m.ID, s)
			}
		}
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const md = "## Caso real\nx\n## Concepto\nx\n## Reto\nx\n## Solución explicada\nx\n## Errores comunes\nx\n"

func base() string {
	b, _ := fs.ReadFile(missions.FS, "docker/docker-001-primer-contenedor/mision.yaml")
	return string(b)
}

func TestRechazaContenidoMalicioso(t *testing.T) {
	casos := map[string]string{
		"campo desconocido": base() + "\nshell: rm -rf /\n",
		"etiqueta python":   strings.Replace(base(), "titulo: Tu primer contenedor web", "titulo: !!python/object:os.system x", 1),
		"ancla":             strings.Replace(base(), "xp: 50", "xp: &a 50\nduracion_min2: *a", 1),
		"dos documentos":    base() + "\n---\nid: otra\n",
		"contenedor ajeno":  strings.ReplaceAll(base(), "forja-web", "web-del-usuario"),
		"imagen sin digest": strings.Replace(base(), "digest: sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce", "digest: latest", 1),
		"sonda desconocida": strings.Replace(base(), "sonda: docker.contenedor", "sonda: shell.exec", 1),
		"regex inválida":    strings.Replace(base(), `coincide: '^(docker`, `coincide: '((^(docker`, 1),
		"prueba fuera":      strings.Replace(base(), "correcta: solucion/correcta.sh", "correcta: ../../etc/passwd", 1),
		"mezcla módulos":    strings.Replace(base(), "  cluster: false\n", "  cluster: false\n  taller: true\n", 1),
	}
	for nombre, y := range casos {
		if _, err := mission.Parse([]byte(y), []byte(md)); err == nil {
			t.Errorf("%s: debería rechazarse", nombre)
		}
	}
	if _, err := mission.Parse([]byte(base()), []byte("## Caso real\nsolo esto\n")); err == nil {
		t.Error("faltan secciones: debería rechazarse")
	}
	if _, err := mission.Parse([]byte(strings.Repeat("#", 70<<10)), []byte(md)); err == nil {
		t.Error("tamaño excesivo: debería rechazarse")
	}
}

// La instrumentación de cobertura del fuzzer hace que go-yaml sea muy lento con entradas de
// varios KB (unas pocas ejecuciones por segundo). Se limita la entrada a 1 KiB para que el fuzzing
// sea efectivo; la resistencia con entradas grandes y adversarias la cubre TestParseAdversarial.
func FuzzParse(f *testing.F) {
	f.Add("apiVersion: forja/v1alpha1\nkind: Mision\nid: x\nnivel: 1\nvalidacion:\n  - sonda: docker.contenedor\n    afirmar: [{ruta: a, igual: 1}]\n", md)
	f.Add("id: x", "## Reto\n")
	f.Fuzz(func(t *testing.T, y, m string) {
		if len(y) > 1024 || len(m) > 4096 {
			return
		}
		_, _ = mission.Parse([]byte(y), []byte(m))
	})
}

// Entradas grandes y patológicas (hasta el límite de 64 KiB) deben procesarse rápido.
func TestParseAdversarial(t *testing.T) {
	casos := map[string]string{
		"anidación profunda": strings.Repeat("a:\n"+strings.Repeat(" ", 0), 1) + strings.Repeat("[", 10000) + strings.Repeat("]", 10000),
		"muchas claves":      strings.Repeat("k: v\n", 12000),
		"escalar enorme":     "titulo: " + strings.Repeat("x", 60000),
		"lista enorme":       "conceptos: [" + strings.Repeat("D-001,", 9000) + "]",
		"alias en cadena":    "a: &a [x]\nb: &b [*a,*a,*a,*a,*a,*a,*a,*a]\nc: &c [*b,*b,*b,*b,*b,*b,*b,*b]\nd: [*c,*c,*c,*c,*c,*c,*c,*c]\n",
	}
	for nombre, y := range casos {
		if len(y) > 64<<10 {
			y = y[:64<<10]
		}
		t0 := time.Now()
		_, _ = mission.Parse([]byte(y), []byte(md))
		if d := time.Since(t0); d > 500*time.Millisecond {
			t.Errorf("%s: %v (máximo 500 ms)", nombre, d)
		}
	}
}
