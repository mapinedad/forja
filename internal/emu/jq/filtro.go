package jq

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Filtro transforma una entrada en cero o más salidas.
type Filtro func(any) ([]any, error)

type tok struct {
	tipo string // id, num, str, op, fin
	val  string
	num  float64
}

func lexer(src string) ([]tok, error) {
	var ts []tok
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '"':
			j := i + 1
			for j < len(src) && src[j] != '"' {
				if src[j] == '\\' {
					if j+1 < len(src) && src[j+1] == '(' {
						return nil, errors.New("[emulador] la interpolación de cadenas \\(...) no se emula")
					}
					j++
				}
				j++
			}
			if j >= len(src) {
				return nil, errors.New("syntax error: unterminated string")
			}
			var s string
			if err := json.Unmarshal([]byte(src[i:j+1]), &s); err != nil {
				return nil, fmt.Errorf("syntax error: invalid string %s", src[i:j+1])
			}
			ts = append(ts, tok{tipo: "str", val: s})
			i = j + 1
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (src[j] >= '0' && src[j] <= '9' || src[j] == '.' || src[j] == 'e' || src[j] == 'E') {
				j++
			}
			f, err := strconv.ParseFloat(src[i:j], 64)
			if err != nil {
				return nil, fmt.Errorf("syntax error: invalid number %s", src[i:j])
			}
			ts = append(ts, tok{tipo: "num", num: f})
			i = j
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			j := i
			for j < len(src) && (src[j] == '_' || src[j] >= 'a' && src[j] <= 'z' || src[j] >= 'A' && src[j] <= 'Z' || src[j] >= '0' && src[j] <= '9') {
				j++
			}
			ts = append(ts, tok{tipo: "id", val: src[i:j]})
			i = j
		case c == '$':
			return nil, errors.New("[emulador] las variables ($x, as $x) no se emulan")
		default:
			for _, op := range []string{"==", "!=", "<=", ">=", "//", "..", "|", ",", ".", "[", "]", "(", ")", "{", "}", ":", "<", ">", "+", "-", "*", "/", "%", "?"} {
				if strings.HasPrefix(src[i:], op) {
					ts = append(ts, tok{tipo: "op", val: op})
					i += len(op)
					goto siguiente
				}
			}
			return nil, fmt.Errorf("syntax error: unexpected character '%c'", c)
		siguiente:
		}
	}
	return append(ts, tok{tipo: "fin"}), nil
}

type parser struct {
	ts []tok
	i  int
}

func (p *parser) mirar() tok { return p.ts[p.i] }
func (p *parser) es(op string) bool {
	t := p.ts[p.i]
	return (t.tipo == "op" || t.tipo == "id") && t.val == op
}
func (p *parser) tomar(op string) bool {
	if p.es(op) {
		p.i++
		return true
	}
	return false
}
func (p *parser) esperar(op string) error {
	if !p.tomar(op) {
		return fmt.Errorf("syntax error: se esperaba '%s'", op)
	}
	return nil
}

// Compilar analiza un filtro de jq.
func Compilar(src string) (Filtro, error) {
	if len(src) > 4096 {
		return nil, errors.New("filtro demasiado largo")
	}
	ts, err := lexer(src)
	if err != nil {
		return nil, err
	}
	p := &parser{ts: ts}
	f, err := p.tuberia()
	if err != nil {
		return nil, err
	}
	if p.mirar().tipo != "fin" {
		return nil, fmt.Errorf("syntax error: unexpected '%s'", p.mirar().val)
	}
	return f, nil
}

func (p *parser) tuberia() (Filtro, error) {
	l, err := p.coma()
	if err != nil {
		return nil, err
	}
	for p.tomar("|") {
		r, err := p.coma()
		if err != nil {
			return nil, err
		}
		l = componer(l, r)
	}
	return l, nil
}

func componer(a, b Filtro) Filtro {
	return func(v any) ([]any, error) {
		xs, err := a(v)
		if err != nil {
			return nil, err
		}
		var out []any
		for _, x := range xs {
			ys, err := b(x)
			if err != nil {
				return nil, err
			}
			out = append(out, ys...)
			if len(out) > 1_000_000 {
				return nil, errors.New("demasiados resultados")
			}
		}
		return out, nil
	}
}

func (p *parser) coma() (Filtro, error) {
	l, err := p.alternativa()
	if err != nil {
		return nil, err
	}
	for p.tomar(",") {
		r, err := p.alternativa()
		if err != nil {
			return nil, err
		}
		a, b := l, r
		l = func(v any) ([]any, error) {
			x, err := a(v)
			if err != nil {
				return nil, err
			}
			y, err := b(v)
			return append(x, y...), err
		}
	}
	return l, nil
}

func (p *parser) alternativa() (Filtro, error) {
	l, err := p.or()
	if err != nil {
		return nil, err
	}
	for p.tomar("//") {
		r, err := p.or()
		if err != nil {
			return nil, err
		}
		a, b := l, r
		l = func(v any) ([]any, error) {
			xs, err := a(v)
			var buenos []any
			if err == nil {
				for _, x := range xs {
					if verdadero(x) {
						buenos = append(buenos, x)
					}
				}
			}
			if len(buenos) > 0 {
				return buenos, nil
			}
			return b(v)
		}
	}
	return l, nil
}

func (p *parser) or() (Filtro, error) {
	l, err := p.and()
	if err != nil {
		return nil, err
	}
	for p.tomar("or") {
		r, err := p.and()
		if err != nil {
			return nil, err
		}
		l = binario(l, r, func(a, b any) (any, error) { return verdadero(a) || verdadero(b), nil })
	}
	return l, nil
}

func (p *parser) and() (Filtro, error) {
	l, err := p.cmp()
	if err != nil {
		return nil, err
	}
	for p.tomar("and") {
		r, err := p.cmp()
		if err != nil {
			return nil, err
		}
		l = binario(l, r, func(a, b any) (any, error) { return verdadero(a) && verdadero(b), nil })
	}
	return l, nil
}

// binario evalúa ambos lados con la misma entrada y combina el producto cartesiano.
func binario(a, b Filtro, op func(x, y any) (any, error)) Filtro {
	return func(v any) ([]any, error) {
		xs, err := a(v)
		if err != nil {
			return nil, err
		}
		ys, err := b(v)
		if err != nil {
			return nil, err
		}
		var out []any
		for _, y := range ys {
			for _, x := range xs {
				r, err := op(x, y)
				if err != nil {
					return nil, err
				}
				out = append(out, r)
			}
		}
		return out, nil
	}
}

func (p *parser) cmp() (Filtro, error) {
	l, err := p.suma()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if p.tomar(op) {
			r, err := p.suma()
			if err != nil {
				return nil, err
			}
			o := op
			return binario(l, r, func(a, b any) (any, error) {
				c := comparar(a, b)
				switch o {
				case "==":
					return c == 0, nil
				case "!=":
					return c != 0, nil
				case "<":
					return c < 0, nil
				case "<=":
					return c <= 0, nil
				case ">":
					return c > 0, nil
				}
				return c >= 0, nil
			}), nil
		}
	}
	return l, nil
}

func (p *parser) suma() (Filtro, error) {
	l, err := p.mult()
	if err != nil {
		return nil, err
	}
	for p.es("+") || p.es("-") {
		op := p.mirar().val
		p.i++
		r, err := p.mult()
		if err != nil {
			return nil, err
		}
		o := op
		l = binario(l, r, func(a, b any) (any, error) { return aritmetica(o, a, b) })
	}
	return l, nil
}

func (p *parser) mult() (Filtro, error) {
	l, err := p.unario()
	if err != nil {
		return nil, err
	}
	for p.es("*") || p.es("/") || p.es("%") {
		op := p.mirar().val
		p.i++
		r, err := p.unario()
		if err != nil {
			return nil, err
		}
		o := op
		l = binario(l, r, func(a, b any) (any, error) { return aritmetica(o, a, b) })
	}
	return l, nil
}

func aritmetica(op string, a, b any) (any, error) {
	switch op {
	case "+":
		switch x := a.(type) {
		case nil:
			return b, nil
		case float64:
			if y, ok := b.(float64); ok {
				return x + y, nil
			}
		case string:
			if y, ok := b.(string); ok {
				return x + y, nil
			}
		case []any:
			if y, ok := b.([]any); ok {
				return append(append([]any{}, x...), y...), nil
			}
		case *Objeto:
			if y, ok := b.(*Objeto); ok {
				o := nuevoObjeto()
				for _, k := range x.Claves {
					o.poner(k, x.Valores[k])
				}
				for _, k := range y.Claves {
					o.poner(k, y.Valores[k])
				}
				return o, nil
			}
		}
		if b == nil {
			return a, nil
		}
	case "-":
		if x, ok := a.(float64); ok {
			if y, ok := b.(float64); ok {
				return x - y, nil
			}
		}
		if x, ok := a.([]any); ok {
			if y, ok := b.([]any); ok {
				var out []any
				for _, e := range x {
					fuera := false
					for _, f := range y {
						if comparar(e, f) == 0 {
							fuera = true
						}
					}
					if !fuera {
						out = append(out, e)
					}
				}
				if out == nil {
					out = []any{}
				}
				return out, nil
			}
		}
	case "*", "/", "%":
		x, ok1 := a.(float64)
		y, ok2 := b.(float64)
		if ok1 && ok2 {
			switch op {
			case "*":
				return x * y, nil
			case "/":
				if y == 0 {
					return nil, fmt.Errorf("%s and %s cannot be divided because the divisor is zero", descr(a), descr(b))
				}
				return x / y, nil
			default:
				if int64(y) == 0 {
					return nil, fmt.Errorf("%s and %s cannot be divided because the divisor is zero", descr(a), descr(b))
				}
				return float64(int64(x) % int64(y)), nil
			}
		}
		if s, ok := a.(string); ok && op == "/" {
			if sep, ok := b.(string); ok {
				return toAny(strings.Split(s, sep)), nil
			}
		}
	}
	verbo := map[string]string{"+": "added", "-": "subtracted", "*": "multiplied", "/": "divided", "%": "divided"}[op]
	return nil, fmt.Errorf("%s and %s cannot be %s", descr(a), descr(b), verbo)
}

func (p *parser) unario() (Filtro, error) {
	if p.tomar("-") {
		f, err := p.postfijo()
		if err != nil {
			return nil, err
		}
		return func(v any) ([]any, error) {
			xs, err := f(v)
			if err != nil {
				return nil, err
			}
			for i, x := range xs {
				n, ok := x.(float64)
				if !ok {
					return nil, fmt.Errorf("%s cannot be negated", descr(x))
				}
				xs[i] = -n
			}
			return xs, nil
		}, nil
	}
	return p.postfijo()
}

func identidad(v any) ([]any, error) { return []any{v}, nil }

func (p *parser) postfijo() (Filtro, error) {
	f, err := p.primario()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.es("."):
			if t := p.ts[p.i+1]; t.tipo == "id" || t.tipo == "str" {
				p.i += 2
				f = componer(f, campo(t.val, false))
				continue
			}
			if p.ts[p.i+1].val == "[" {
				p.i++
				continue
			}
			return f, nil
		case p.es("["):
			g, err := p.indice()
			if err != nil {
				return nil, err
			}
			f = componer(f, g)
		case p.es("?"):
			p.i++
			g := f
			f = func(v any) ([]any, error) {
				xs, err := g(v)
				if err != nil {
					return []any{}, nil
				}
				return xs, nil
			}
		default:
			return f, nil
		}
	}
}

func campo(k string, opcional bool) Filtro {
	return func(v any) ([]any, error) {
		switch x := v.(type) {
		case nil:
			return []any{nil}, nil
		case *Objeto:
			if e, ok := x.Valores[k]; ok {
				return []any{e}, nil
			}
			return []any{nil}, nil
		}
		if opcional {
			return []any{}, nil
		}
		return nil, fmt.Errorf("Cannot index %s with \"%s\"", tipo(v), k)
	}
}

// indice analiza [], [expr] y [a:b] tras un valor.
func (p *parser) indice() (Filtro, error) {
	if err := p.esperar("["); err != nil {
		return nil, err
	}
	if p.tomar("]") {
		return iterar, nil
	}
	var desde, hasta Filtro
	var err error
	if !p.es(":") {
		if desde, err = p.tuberia(); err != nil {
			return nil, err
		}
	}
	if p.tomar(":") {
		if !p.es("]") {
			if hasta, err = p.tuberia(); err != nil {
				return nil, err
			}
		}
		if err := p.esperar("]"); err != nil {
			return nil, err
		}
		return func(v any) ([]any, error) {
			ini, fin := 0.0, math.Inf(1)
			if desde != nil {
				xs, err := desde(v)
				if err != nil || len(xs) != 1 {
					return nil, errors.New("[emulador] índice de corte no soportado")
				}
				ini, _ = xs[0].(float64)
			}
			if hasta != nil {
				xs, err := hasta(v)
				if err != nil || len(xs) != 1 {
					return nil, errors.New("[emulador] índice de corte no soportado")
				}
				fin, _ = xs[0].(float64)
			}
			cortar := func(n int) (int, int) {
				a, b := int(ini), n
				if !math.IsInf(fin, 1) {
					b = int(fin)
				}
				if a < 0 {
					a += n
				}
				if b < 0 {
					b += n
				}
				a, b = max(0, min(a, n)), max(0, min(b, n))
				if b < a {
					b = a
				}
				return a, b
			}
			switch x := v.(type) {
			case []any:
				a, b := cortar(len(x))
				return []any{append([]any{}, x[a:b]...)}, nil
			case string:
				r := []rune(x)
				a, b := cortar(len(r))
				return []any{string(r[a:b])}, nil
			case nil:
				return []any{nil}, nil
			}
			return nil, fmt.Errorf("Cannot index %s with object", tipo(v))
		}, nil
	}
	if err := p.esperar("]"); err != nil {
		return nil, err
	}
	return func(v any) ([]any, error) {
		ks, err := desde(v)
		if err != nil {
			return nil, err
		}
		var out []any
		for _, k := range ks {
			switch x := k.(type) {
			case string:
				r, err := campo(x, false)(v)
				if err != nil {
					return nil, err
				}
				out = append(out, r...)
			case float64:
				switch arr := v.(type) {
				case []any:
					i := int(x)
					if i < 0 {
						i += len(arr)
					}
					if i >= 0 && i < len(arr) {
						out = append(out, arr[i])
					} else {
						out = append(out, nil)
					}
				case nil:
					out = append(out, nil)
				default:
					return nil, fmt.Errorf("Cannot index %s with number", tipo(v))
				}
			default:
				return nil, fmt.Errorf("Cannot index %s with %s", tipo(v), tipo(k))
			}
		}
		return out, nil
	}, nil
}

func iterar(v any) ([]any, error) {
	switch x := v.(type) {
	case []any:
		return append([]any{}, x...), nil
	case *Objeto:
		out := make([]any, 0, len(x.Claves))
		for _, k := range x.Claves {
			out = append(out, x.Valores[k])
		}
		return out, nil
	}
	return nil, fmt.Errorf("Cannot iterate over %s", descr(v))
}

func (p *parser) primario() (Filtro, error) {
	t := p.mirar()
	switch {
	case t.tipo == "num":
		p.i++
		n := t.num
		return func(any) ([]any, error) { return []any{n}, nil }, nil
	case t.tipo == "str":
		p.i++
		s := t.val
		return func(any) ([]any, error) { return []any{s}, nil }, nil
	case p.es(".."):
		p.i++
		return recursivo, nil
	case p.es("."):
		p.i++
		switch n := p.mirar(); {
		case n.tipo == "id" || n.tipo == "str":
			p.i++
			return campo(n.val, false), nil
		case p.es("["):
			return p.indice()
		}
		return identidad, nil
	case p.es("("):
		p.i++
		f, err := p.tuberia()
		if err != nil {
			return nil, err
		}
		return f, p.esperar(")")
	case p.es("["):
		p.i++
		if p.tomar("]") {
			return func(any) ([]any, error) { return []any{[]any{}}, nil }, nil
		}
		f, err := p.tuberia()
		if err != nil {
			return nil, err
		}
		if err := p.esperar("]"); err != nil {
			return nil, err
		}
		return func(v any) ([]any, error) {
			xs, err := f(v)
			if err != nil {
				return nil, err
			}
			if xs == nil {
				xs = []any{}
			}
			return []any{xs}, nil
		}, nil
	case p.es("{"):
		return p.objeto()
	case t.tipo == "id":
		return p.funcion()
	}
	return nil, fmt.Errorf("syntax error: unexpected '%s'", t.val)
}

func recursivo(v any) ([]any, error) {
	out := []any{v}
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			r, _ := recursivo(e)
			out = append(out, r...)
		}
	case *Objeto:
		for _, k := range x.Claves {
			r, _ := recursivo(x.Valores[k])
			out = append(out, r...)
		}
	}
	return out, nil
}

func (p *parser) objeto() (Filtro, error) {
	p.i++
	type par struct {
		clave Filtro
		valor Filtro
	}
	var pares []par
	for !p.tomar("}") {
		t := p.mirar()
		var clave Filtro
		var nombre string
		switch {
		case t.tipo == "id" || t.tipo == "str":
			p.i++
			nombre = t.val
			n := nombre
			clave = func(any) ([]any, error) { return []any{n}, nil }
		case p.es("("):
			p.i++
			f, err := p.tuberia()
			if err != nil {
				return nil, err
			}
			if err := p.esperar(")"); err != nil {
				return nil, err
			}
			clave = f
		default:
			return nil, fmt.Errorf("syntax error: clave de objeto inesperada '%s'", t.val)
		}
		var valor Filtro
		if p.tomar(":") {
			f, err := p.alternativa()
			if err != nil {
				return nil, err
			}
			valor = f
		} else if nombre != "" {
			valor = campo(nombre, false)
		} else {
			return nil, errors.New("syntax error: se esperaba ':'")
		}
		pares = append(pares, par{clave, valor})
		if !p.tomar(",") {
			if err := p.esperar("}"); err != nil {
				return nil, err
			}
			break
		}
	}
	return func(v any) ([]any, error) {
		resultados := []*Objeto{nuevoObjeto()}
		for _, pr := range pares {
			ks, err := pr.clave(v)
			if err != nil {
				return nil, err
			}
			vs, err := pr.valor(v)
			if err != nil {
				return nil, err
			}
			var nuevos []*Objeto
			for _, base := range resultados {
				for _, k := range ks {
					ks, ok := k.(string)
					if !ok {
						return nil, fmt.Errorf("Object keys must be strings")
					}
					for _, x := range vs {
						o := nuevoObjeto()
						for _, kk := range base.Claves {
							o.poner(kk, base.Valores[kk])
						}
						o.poner(ks, x)
						nuevos = append(nuevos, o)
					}
				}
			}
			resultados = nuevos
		}
		out := make([]any, len(resultados))
		for i, o := range resultados {
			out[i] = o
		}
		return out, nil
	}, nil
}

func (p *parser) argumentos() ([]Filtro, error) {
	var args []Filtro
	if !p.tomar("(") {
		return nil, nil
	}
	for {
		f, err := p.tuberiaSinPuntoYComa()
		if err != nil {
			return nil, err
		}
		args = append(args, f)
		if p.tomar(")") {
			return args, nil
		}
		return nil, errors.New("[emulador] las funciones con varios argumentos (;) no se emulan")
	}
}

func (p *parser) tuberiaSinPuntoYComa() (Filtro, error) { return p.tuberia() }

func (p *parser) funcion() (Filtro, error) {
	nombre := p.mirar().val
	p.i++
	args, err := p.argumentos()
	if err != nil {
		return nil, err
	}
	arg := func(i int) Filtro {
		if i < len(args) {
			return args[i]
		}
		return identidad
	}
	n := len(args)
	uno := func(fn func(any) (any, error)) Filtro {
		return func(v any) ([]any, error) {
			r, err := fn(v)
			if err != nil {
				return nil, err
			}
			return []any{r}, nil
		}
	}
	conArg := func(fn func(v, a any) (any, error)) Filtro {
		f := arg(0)
		return func(v any) ([]any, error) {
			as, err := f(v)
			if err != nil {
				return nil, err
			}
			var out []any
			for _, a := range as {
				r, err := fn(v, a)
				if err != nil {
					return nil, err
				}
				out = append(out, r)
			}
			return out, nil
		}
	}
	switch {
	case nombre == "true" && n == 0:
		return func(any) ([]any, error) { return []any{true}, nil }, nil
	case nombre == "false" && n == 0:
		return func(any) ([]any, error) { return []any{false}, nil }, nil
	case nombre == "null" && n == 0:
		return func(any) ([]any, error) { return []any{nil}, nil }, nil
	case nombre == "empty" && n == 0:
		return func(any) ([]any, error) { return []any{}, nil }, nil
	case nombre == "not" && n == 0:
		return uno(func(v any) (any, error) { return !verdadero(v), nil }), nil
	case nombre == "length" && n == 0:
		return uno(longitud), nil
	case (nombre == "keys" || nombre == "keys_unsorted") && n == 0:
		ordenar := nombre == "keys"
		return uno(func(v any) (any, error) {
			switch x := v.(type) {
			case *Objeto:
				ks := append([]string(nil), x.Claves...)
				if ordenar {
					sort.Strings(ks)
				}
				return toAny(ks), nil
			case []any:
				out := make([]any, len(x))
				for i := range x {
					out[i] = float64(i)
				}
				return out, nil
			}
			return nil, fmt.Errorf("%s has no keys", descr(v))
		}), nil
	case nombre == "has" && n == 1:
		return conArg(func(v, a any) (any, error) {
			switch x := v.(type) {
			case *Objeto:
				k, ok := a.(string)
				if !ok {
					return nil, fmt.Errorf("Cannot check whether object has a key of type %s", tipo(a))
				}
				_, esta := x.Valores[k]
				return esta, nil
			case []any:
				i, ok := a.(float64)
				return ok && i >= 0 && int(i) < len(x), nil
			}
			return nil, fmt.Errorf("Cannot check whether %s has a key", tipo(v))
		}), nil
	case nombre == "select" && n == 1:
		f := args[0]
		return func(v any) ([]any, error) {
			rs, err := f(v)
			if err != nil {
				return nil, err
			}
			var out []any
			for _, r := range rs {
				if verdadero(r) {
					out = append(out, v)
				}
			}
			return out, nil
		}, nil
	case nombre == "map" && n == 1:
		return componer(func(v any) ([]any, error) {
			xs, err := iterar(v)
			if err != nil {
				return nil, err
			}
			var out []any
			for _, x := range xs {
				r, err := args[0](x)
				if err != nil {
					return nil, err
				}
				out = append(out, r...)
			}
			if out == nil {
				out = []any{}
			}
			return []any{out}, nil
		}, identidad), nil
	case nombre == "add" && n == 0:
		return uno(func(v any) (any, error) {
			xs, err := iterar(v)
			if err != nil {
				return nil, err
			}
			var acc any
			for _, x := range xs {
				if acc, err = aritmetica("+", acc, x); err != nil {
					return nil, err
				}
			}
			return acc, nil
		}), nil
	case (nombre == "sort" || nombre == "unique" || nombre == "reverse" || nombre == "min" || nombre == "max") && n == 0:
		return uno(func(v any) (any, error) {
			xs, ok := v.([]any)
			if !ok {
				return nil, fmt.Errorf("%s cannot be sorted, as it is not an array", descr(v))
			}
			ys := append([]any{}, xs...)
			if nombre == "reverse" {
				for i, j := 0, len(ys)-1; i < j; i, j = i+1, j-1 {
					ys[i], ys[j] = ys[j], ys[i]
				}
				return ys, nil
			}
			sort.SliceStable(ys, func(i, j int) bool { return comparar(ys[i], ys[j]) < 0 })
			switch nombre {
			case "unique":
				var out []any
				for i, y := range ys {
					if i == 0 || comparar(y, ys[i-1]) != 0 {
						out = append(out, y)
					}
				}
				if out == nil {
					out = []any{}
				}
				return out, nil
			case "min":
				if len(ys) == 0 {
					return nil, nil
				}
				return ys[0], nil
			case "max":
				if len(ys) == 0 {
					return nil, nil
				}
				return ys[len(ys)-1], nil
			}
			return ys, nil
		}), nil
	case (nombre == "sort_by" || nombre == "group_by" || nombre == "unique_by") && n == 1:
		f := args[0]
		return uno(func(v any) (any, error) {
			xs, ok := v.([]any)
			if !ok {
				return nil, fmt.Errorf("Cannot index %s with number", tipo(v))
			}
			type kv struct {
				k any
				v any
			}
			ps := make([]kv, len(xs))
			for i, x := range xs {
				ks, err := f(x)
				if err != nil {
					return nil, err
				}
				ps[i] = kv{toAnySlice(ks), x}
			}
			sort.SliceStable(ps, func(i, j int) bool { return comparar(ps[i].k, ps[j].k) < 0 })
			switch nombre {
			case "sort_by":
				out := make([]any, len(ps))
				for i, p := range ps {
					out[i] = p.v
				}
				return out, nil
			case "unique_by":
				var out []any
				for i, p := range ps {
					if i == 0 || comparar(p.k, ps[i-1].k) != 0 {
						out = append(out, p.v)
					}
				}
				if out == nil {
					out = []any{}
				}
				return out, nil
			}
			var grupos []any
			for i, p := range ps {
				if i == 0 || comparar(p.k, ps[i-1].k) != 0 {
					grupos = append(grupos, []any{})
				}
				grupos[len(grupos)-1] = append(grupos[len(grupos)-1].([]any), p.v)
			}
			if grupos == nil {
				grupos = []any{}
			}
			return grupos, nil
		}), nil
	case (nombre == "first" || nombre == "last") && n == 0:
		return uno(func(v any) (any, error) {
			xs, ok := v.([]any)
			if !ok {
				return nil, fmt.Errorf("Cannot index %s with number", tipo(v))
			}
			if len(xs) == 0 {
				return nil, nil
			}
			if nombre == "first" {
				return xs[0], nil
			}
			return xs[len(xs)-1], nil
		}), nil
	case nombre == "type" && n == 0:
		return uno(func(v any) (any, error) { return tipo(v), nil }), nil
	case nombre == "tostring" && n == 0:
		return uno(func(v any) (any, error) {
			if s, ok := v.(string); ok {
				return s, nil
			}
			return Formatear(v, true, false), nil
		}), nil
	case nombre == "tonumber" && n == 0:
		return uno(func(v any) (any, error) {
			switch x := v.(type) {
			case float64:
				return x, nil
			case string:
				f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
				if err != nil {
					return nil, fmt.Errorf("Cannot parse '%s' as JSON", x)
				}
				return f, nil
			}
			return nil, fmt.Errorf("%s cannot be parsed as a number", descr(v))
		}), nil
	case (nombre == "ascii_downcase" || nombre == "ascii_upcase") && n == 0:
		return uno(func(v any) (any, error) {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s cannot be lowercased", descr(v))
			}
			if nombre == "ascii_downcase" {
				return strings.ToLower(s), nil
			}
			return strings.ToUpper(s), nil
		}), nil
	case (nombre == "startswith" || nombre == "endswith" || nombre == "ltrimstr" || nombre == "rtrimstr" || nombre == "split" || nombre == "join" || nombre == "contains" || nombre == "test") && n == 1:
		return conArg(func(v, a any) (any, error) { return funcCadena(nombre, v, a) }), nil
	case nombre == "to_entries" && n == 0:
		return uno(func(v any) (any, error) {
			o, ok := v.(*Objeto)
			if !ok {
				return nil, fmt.Errorf("%s has no keys", descr(v))
			}
			out := []any{}
			for _, k := range o.Claves {
				e := nuevoObjeto()
				e.poner("key", k)
				e.poner("value", o.Valores[k])
				out = append(out, e)
			}
			return out, nil
		}), nil
	case nombre == "from_entries" && n == 0:
		return uno(func(v any) (any, error) {
			xs, ok := v.([]any)
			if !ok {
				return nil, fmt.Errorf("Cannot iterate over %s", descr(v))
			}
			o := nuevoObjeto()
			for _, x := range xs {
				e, ok := x.(*Objeto)
				if !ok {
					return nil, fmt.Errorf("Cannot index %s with \"key\"", tipo(x))
				}
				k := e.Valores["key"]
				if k == nil {
					k = e.Valores["name"]
				}
				ks, ok := k.(string)
				if !ok {
					ks = Formatear(k, true, false)
				}
				o.poner(ks, e.Valores["value"])
			}
			return o, nil
		}), nil
	case (nombre == "any" || nombre == "all") && n == 0:
		return uno(func(v any) (any, error) {
			xs, err := iterar(v)
			if err != nil {
				return nil, err
			}
			for _, x := range xs {
				if verdadero(x) == (nombre == "any") {
					return nombre == "any", nil
				}
			}
			return nombre == "all", nil
		}), nil
	case nombre == "floor" && n == 0:
		return uno(func(v any) (any, error) {
			f, ok := v.(float64)
			if !ok {
				return nil, fmt.Errorf("%s number required", descr(v))
			}
			return math.Floor(f), nil
		}), nil
	case nombre == "values" && n == 0:
		return func(v any) ([]any, error) {
			if v == nil {
				return []any{}, nil
			}
			return []any{v}, nil
		}, nil
	}
	return nil, fmt.Errorf("%s/%d is not defined\n[emulador] Forja emula un subconjunto de jq (docs/EMULADOR.md)", nombre, n)
}

func toAnySlice(xs []any) any {
	if len(xs) == 1 {
		return xs[0]
	}
	return append([]any{}, xs...)
}

func longitud(v any) (any, error) {
	switch x := v.(type) {
	case nil:
		return 0.0, nil
	case bool:
		return nil, fmt.Errorf("boolean (%v) has no length", x)
	case float64:
		return math.Abs(x), nil
	case string:
		return float64(len([]rune(x))), nil
	case []any:
		return float64(len(x)), nil
	case *Objeto:
		return float64(len(x.Claves)), nil
	}
	return nil, errors.New("unknown")
}

func funcCadena(nombre string, v, a any) (any, error) {
	s, ok := v.(string)
	if nombre == "join" {
		sep, _ := a.(string)
		xs, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("Cannot iterate over %s", descr(v))
		}
		var parts []string
		for _, x := range xs {
			switch y := x.(type) {
			case nil:
				parts = append(parts, "")
			case string:
				parts = append(parts, y)
			case float64, bool:
				parts = append(parts, Formatear(y, true, false))
			default:
				return nil, fmt.Errorf("Cannot join with %s", tipo(x))
			}
		}
		return strings.Join(parts, sep), nil
	}
	if nombre == "contains" {
		return contiene(v, a), nil
	}
	b, ok2 := a.(string)
	if !ok || !ok2 {
		return nil, fmt.Errorf("%s() requires string inputs", nombre)
	}
	switch nombre {
	case "startswith":
		return strings.HasPrefix(s, b), nil
	case "endswith":
		return strings.HasSuffix(s, b), nil
	case "ltrimstr":
		return strings.TrimPrefix(s, b), nil
	case "rtrimstr":
		return strings.TrimSuffix(s, b), nil
	case "split":
		return toAny(strings.Split(s, b)), nil
	case "test":
		re, err := compilarRegex(b)
		if err != nil {
			return nil, err
		}
		return re.MatchString(s), nil
	}
	return nil, nil
}

func contiene(a, b any) bool {
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && strings.Contains(x, y)
	case []any:
		y, ok := b.([]any)
		if !ok {
			return false
		}
		for _, e := range y {
			hallado := false
			for _, f := range x {
				if contiene(f, e) {
					hallado = true
				}
			}
			if !hallado {
				return false
			}
		}
		return true
	case *Objeto:
		y, ok := b.(*Objeto)
		if !ok {
			return false
		}
		for _, k := range y.Claves {
			v, esta := x.Valores[k]
			if !esta || !contiene(v, y.Valores[k]) {
				return false
			}
		}
		return true
	}
	return comparar(a, b) == 0
}

var cacheRegex = map[string]*regexp.Regexp{}

func compilarRegex(p string) (*regexp.Regexp, error) {
	if re, ok := cacheRegex[p]; ok {
		return re, nil
	}
	if len(p) > 256 {
		return nil, errors.New("expresión regular demasiado larga")
	}
	re, err := regexp.Compile(p)
	if err != nil {
		return nil, fmt.Errorf("%s (at offset 0) is not a valid regex: %v", p, err)
	}
	if len(cacheRegex) > 128 {
		cacheRegex = map[string]*regexp.Regexp{}
	}
	cacheRegex[p] = re
	return re, nil
}
