package check

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

const maxRegex = 256

// Afirmacion es una aserción declarativa sobre un documento. Debe tener exactamente un operador.
type Afirmacion struct {
	Ruta       string   `yaml:"ruta" json:"ruta"`
	Existe     *bool    `yaml:"existe,omitempty" json:"existe,omitempty"`
	Igual      any      `yaml:"igual,omitempty" json:"igual,omitempty"`
	Distinto   any      `yaml:"distinto,omitempty" json:"distinto,omitempty"`
	Coincide   string   `yaml:"coincide,omitempty" json:"coincide,omitempty"`
	MayorIgual *float64 `yaml:"mayor_igual,omitempty" json:"mayor_igual,omitempty"`
	MenorIgual *float64 `yaml:"menor_igual,omitempty" json:"menor_igual,omitempty"`
	Contiene   any      `yaml:"contiene,omitempty" json:"contiene,omitempty"`
	NoContiene any      `yaml:"no_contiene,omitempty" json:"no_contiene,omitempty"`
	Cuenta     *int     `yaml:"cuenta,omitempty" json:"cuenta,omitempty"`
	// Mensaje se muestra al jugador cuando la aserción falla.
	Mensaje string `yaml:"mensaje,omitempty" json:"mensaje,omitempty"`
}

// Compilada es una afirmación validada lista para evaluar.
type Compilada struct {
	A    Afirmacion
	path Path
	re   *regexp.Regexp
	op   string
}

// Op devuelve el nombre del operador.
func (c *Compilada) Op() string { return c.op }

// Compile valida la afirmación: ruta correcta, un único operador y regex RE2 acotada.
func Compile(a Afirmacion) (*Compilada, error) {
	p, err := ParsePath(a.Ruta)
	if err != nil {
		return nil, err
	}
	ops := []string{}
	if a.Existe != nil {
		ops = append(ops, "existe")
	}
	if a.Igual != nil {
		ops = append(ops, "igual")
	}
	if a.Distinto != nil {
		ops = append(ops, "distinto")
	}
	if a.Coincide != "" {
		ops = append(ops, "coincide")
	}
	if a.MayorIgual != nil {
		ops = append(ops, "mayor_igual")
	}
	if a.MenorIgual != nil {
		ops = append(ops, "menor_igual")
	}
	if a.Contiene != nil {
		ops = append(ops, "contiene")
	}
	if a.NoContiene != nil {
		ops = append(ops, "no_contiene")
	}
	if a.Cuenta != nil {
		ops = append(ops, "cuenta")
	}
	if len(ops) != 1 {
		return nil, fmt.Errorf("afirmación sobre %q: debe tener exactamente un operador, tiene %v", a.Ruta, ops)
	}
	c := &Compilada{A: a, path: p, op: ops[0]}
	if c.op == "coincide" {
		if len(a.Coincide) > maxRegex {
			return nil, fmt.Errorf("afirmación sobre %q: regex demasiado larga", a.Ruta)
		}
		re, err := regexp.Compile(a.Coincide) // RE2: tiempo lineal, sin ReDoS
		if err != nil {
			return nil, fmt.Errorf("afirmación sobre %q: regex inválida: %v", a.Ruta, err)
		}
		c.re = re
	}
	for _, v := range []any{a.Igual, a.Distinto, a.Contiene, a.NoContiene} {
		if v != nil && !isScalar(v) {
			return nil, fmt.Errorf("afirmación sobre %q: solo se comparan escalares (texto, número, booleano)", a.Ruta)
		}
	}
	if a.Cuenta != nil && *a.Cuenta < 0 {
		return nil, fmt.Errorf("afirmación sobre %q: cuenta negativa", a.Ruta)
	}
	return c, nil
}

// Resultado de evaluar una afirmación.
type Resultado struct {
	Ruta     string `json:"ruta"`
	Op       string `json:"op"`
	Esperado string `json:"esperado"`
	Obtenido string `json:"obtenido"`
	OK       bool   `json:"ok"`
	Mensaje  string `json:"mensaje,omitempty"`
}

// Eval evalúa la afirmación contra doc (resultado de json.Unmarshal en any; nil = el objeto no existe).
func (c *Compilada) Eval(doc any) Resultado {
	vals := c.path.Eval(doc)
	if doc == nil {
		vals = nil
	}
	r := Resultado{Ruta: c.A.Ruta, Op: c.op, Mensaje: c.A.Mensaje, Obtenido: render(vals)}
	switch c.op {
	case "existe":
		r.Esperado = fmt.Sprint(*c.A.Existe)
		r.OK = (len(vals) > 0) == *c.A.Existe
	case "cuenta":
		r.Esperado = fmt.Sprint(*c.A.Cuenta)
		r.Obtenido = fmt.Sprint(len(vals))
		r.OK = len(vals) == *c.A.Cuenta
	case "no_contiene":
		// Si el valor no existe, tampoco contiene nada: la afirmación se cumple.
		r.Esperado = fmt.Sprint(c.A.NoContiene)
		r.OK = true
		for _, v := range vals {
			if c.contiene(v, c.A.NoContiene) {
				r.OK = false
			}
		}
	default:
		r.Esperado = fmt.Sprint(c.expected())
		r.OK = len(vals) > 0
		for _, v := range vals {
			if !c.one(v) {
				r.OK = false
				break
			}
		}
	}
	return r
}

func (c *Compilada) expected() any {
	switch c.op {
	case "igual":
		return c.A.Igual
	case "distinto":
		return c.A.Distinto
	case "coincide":
		return "/" + c.A.Coincide + "/"
	case "mayor_igual":
		return ">= " + fmt.Sprint(*c.A.MayorIgual)
	case "menor_igual":
		return "<= " + fmt.Sprint(*c.A.MenorIgual)
	case "contiene":
		return c.A.Contiene
	}
	return nil
}

func (c *Compilada) one(v any) bool {
	switch c.op {
	case "igual":
		return scalarEqual(v, c.A.Igual)
	case "distinto":
		return !scalarEqual(v, c.A.Distinto)
	case "coincide":
		s, ok := v.(string)
		return ok && c.re.MatchString(s)
	case "mayor_igual":
		f, ok := toFloat(v)
		return ok && f >= *c.A.MayorIgual
	case "menor_igual":
		f, ok := toFloat(v)
		return ok && f <= *c.A.MenorIgual
	case "contiene":
		return c.contiene(v, c.A.Contiene)
	}
	return false
}

func (c *Compilada) contiene(v, buscado any) bool {
	switch x := v.(type) {
	case string:
		s, ok := buscado.(string)
		return ok && strings.Contains(x, s)
	case []any:
		for _, e := range x {
			if scalarEqual(e, buscado) {
				return true
			}
		}
	case map[string]any:
		s, ok := buscado.(string)
		_, esta := x[s]
		return ok && esta
	}
	return false
}

func isScalar(v any) bool {
	switch v.(type) {
	case string, bool, int, int64, int32, uint, uint64, float64, float32:
		return true
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, !math.IsNaN(x)
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

func scalarEqual(a, b any) bool {
	if fa, ok := toFloat(a); ok {
		fb, ok := toFloat(b)
		return ok && fa == fb
	}
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	}
	return false
}

func render(vals []any) string {
	if len(vals) == 0 {
		return "(no existe)"
	}
	if len(vals) == 1 {
		return short(vals[0])
	}
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		parts = append(parts, short(v))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func short(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	s := string(b)
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}
