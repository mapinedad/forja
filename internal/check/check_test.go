package check

import (
	"encoding/json"
	"testing"
)

func doc(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func ptrB(b bool) *bool       { return &b }
func ptrI(i int) *int         { return &i }
func ptrF(f float64) *float64 { return &f }

const inspect = `{"Name":"/forja-web","State":{"Running":true,"Status":"running"},
 "Config":{"Image":"nginx:1.29-alpine","Env":["A=1","B=2"]},
 "HostConfig":{"PortBindings":{"80/tcp":[{"HostIp":"","HostPort":"8080"}]}},
 "spec":{"replicas":3,"containers":[{"image":"a"},{"image":"b"}]}}`

func TestAfirmaciones(t *testing.T) {
	d := doc(t, inspect)
	casos := []struct {
		a  Afirmacion
		ok bool
	}{
		{Afirmacion{Ruta: "State.Running", Igual: true}, true},
		{Afirmacion{Ruta: "State.Running", Igual: false}, false},
		{Afirmacion{Ruta: `HostConfig.PortBindings["80/tcp"][0].HostPort`, Igual: "8080"}, true},
		{Afirmacion{Ruta: `HostConfig.PortBindings["80/tcp"][0].HostPort`, Igual: 8080}, false}, // tipos distintos
		{Afirmacion{Ruta: "spec.replicas", Igual: 3}, true},
		{Afirmacion{Ruta: "spec.replicas", MayorIgual: ptrF(2)}, true},
		{Afirmacion{Ruta: "spec.replicas", MenorIgual: ptrF(2)}, false},
		{Afirmacion{Ruta: "Config.Image", Coincide: `^nginx(:|@)`}, true},
		{Afirmacion{Ruta: "Config.Env", Contiene: "B=2"}, true},
		{Afirmacion{Ruta: "Config.Env", Contiene: "C=3"}, false},
		{Afirmacion{Ruta: "Name", Contiene: "forja"}, true},
		{Afirmacion{Ruta: "spec.containers[*].image", Cuenta: ptrI(2)}, true},
		{Afirmacion{Ruta: "spec.containers[*].image", Coincide: "^[ab]$"}, true},
		{Afirmacion{Ruta: "spec.containers[*].image", Igual: "a"}, false}, // todas deben cumplir
		{Afirmacion{Ruta: "No.Existe", Existe: ptrB(false)}, true},
		{Afirmacion{Ruta: "No.Existe", Igual: "x"}, false},
		{Afirmacion{Ruta: "State", Existe: ptrB(true)}, true},
		{Afirmacion{Ruta: "State.Running", Distinto: false}, true},
	}
	for _, c := range casos {
		comp, err := Compile(c.a)
		if err != nil {
			t.Fatalf("%+v: %v", c.a, err)
		}
		if r := comp.Eval(d); r.OK != c.ok {
			t.Errorf("%s %s: ok=%v quiero %v (obtenido %s)", c.a.Ruta, comp.Op(), r.OK, c.ok, r.Obtenido)
		}
	}
}

func TestDocumentoNil(t *testing.T) {
	c, _ := Compile(Afirmacion{Ruta: "State.Running", Igual: true})
	if c.Eval(nil).OK {
		t.Fatal("un objeto inexistente no puede cumplir igual")
	}
	c2, _ := Compile(Afirmacion{Ruta: "State", Existe: ptrB(false)})
	if !c2.Eval(nil).OK {
		t.Fatal("existe:false debe cumplirse si el objeto no existe")
	}
}

func TestCompileRechaza(t *testing.T) {
	malas := []Afirmacion{
		{Ruta: "a"},                                // sin operador
		{Ruta: "a", Igual: 1, Distinto: 2},         // dos operadores
		{Ruta: "a.", Igual: 1},                     // ruta mal formada
		{Ruta: "a[", Igual: 1},                     // corchete sin cerrar
		{Ruta: "a[-1]", Igual: 1},                  // índice negativo
		{Ruta: "a", Coincide: "("},                 // regex inválida
		{Ruta: "a", Igual: map[string]any{"x": 1}}, // no escalar
		{Ruta: "a", Cuenta: ptrI(-1)},              // cuenta negativa
		{Ruta: `a["x`, Igual: 1},                   // comillas sin cerrar
		{Ruta: "a b", Igual: 1},                    // espacio
	}
	for _, a := range malas {
		if _, err := Compile(a); err == nil {
			t.Errorf("debería rechazar %+v", a)
		}
	}
}

func FuzzParsePath(f *testing.F) {
	for _, s := range []string{"a.b", `a["x.y"][0]`, "a[*].b", "", "[", `["\"]`, "a..b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParsePath(s)
		if err != nil {
			return
		}
		_ = p.Eval(map[string]any{"a": []any{map[string]any{"b": 1.0}}})
	})
}

func FuzzEval(f *testing.F) {
	f.Add(inspect, "State.Running", `^r`)
	f.Fuzz(func(t *testing.T, js, ruta, re string) {
		var d any
		if json.Unmarshal([]byte(js), &d) != nil {
			return
		}
		c, err := Compile(Afirmacion{Ruta: ruta, Coincide: re})
		if err != nil {
			return
		}
		_ = c.Eval(d)
	})
}
