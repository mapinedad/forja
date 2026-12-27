// Package jq emula un subconjunto de jq 1.7 para la terminal emulada. Conserva el orden de las
// claves (como jq) y formatea la salida igual que jq (sangría de 2 espacios). Lo no soportado se
// rechaza con un mensaje explícito en vez de dar un resultado distinto.
package jq

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mapinedad/forja/internal/emu/shell"
)

// Objeto es un objeto JSON con el orden de las claves.
type Objeto struct {
	Claves  []string
	Valores map[string]any
}

func nuevoObjeto() *Objeto { return &Objeto{Valores: map[string]any{}} }

func (o *Objeto) poner(k string, v any) {
	if _, ok := o.Valores[k]; !ok {
		o.Claves = append(o.Claves, k)
	}
	o.Valores[k] = v
}

// Decodificar lee uno o varios valores JSON conservando el orden de las claves.
func Decodificar(data []byte) ([]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var out []any
	for {
		v, err := leerValor(dec, 0)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		if len(out) > 10000 {
			return nil, errors.New("demasiados valores")
		}
	}
}

func leerValor(dec *json.Decoder, prof int) (any, error) {
	if prof > 256 {
		return nil, errors.New("Exceeds depth limit for parsing")
	}
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := t.(type) {
	case json.Delim:
		switch x {
		case '{':
			o := nuevoObjeto()
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				v, err := leerValor(dec, prof+1)
				if err != nil {
					return nil, err
				}
				o.poner(k, v)
			}
			_, err := dec.Token()
			return o, err
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := leerValor(dec, prof+1)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			_, err := dec.Token()
			return arr, err
		}
	case json.Number:
		f, err := x.Float64()
		if err != nil {
			return nil, err
		}
		return f, nil
	}
	return t, nil
}

// Formatear serializa como jq: con sangría (pretty) o compacto.
func Formatear(v any, compacto bool, raw bool) string {
	if s, ok := v.(string); ok && raw {
		return s
	}
	var b strings.Builder
	escribir(&b, v, compacto, 0)
	return b.String()
}

func numero(f float64) string {
	if math.IsInf(f, 1) {
		return "1.7976931348623157e+308"
	}
	if math.IsInf(f, -1) {
		return "-1.7976931348623157e+308"
	}
	if math.IsNaN(f) {
		return "null"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e17 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', 17, 64)
}

func cadena(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(b, `\u%04x`, r)
			} else if r == utf8.RuneError {
				b.WriteString("\ufffd")
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

func escribir(b *strings.Builder, v any, compacto bool, nivel int) {
	sangria := func(n int) {
		if !compacto {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat("  ", n))
		}
	}
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case float64:
		b.WriteString(numero(x))
	case string:
		cadena(b, x)
	case []any:
		if len(x) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			sangria(nivel + 1)
			escribir(b, e, compacto, nivel+1)
		}
		sangria(nivel)
		b.WriteByte(']')
	case *Objeto:
		if len(x.Claves) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, k := range x.Claves {
			if i > 0 {
				b.WriteByte(',')
			}
			sangria(nivel + 1)
			cadena(b, k)
			b.WriteByte(':')
			if !compacto {
				b.WriteByte(' ')
			}
			escribir(b, x.Valores[k], compacto, nivel+1)
		}
		sangria(nivel)
		b.WriteByte('}')
	}
}

// Registrar añade la orden jq.
func Registrar(m map[string]shell.Comando) { m["jq"] = cJq }

func cJq(c *shell.Ctx) int {
	raw, compacto, nulo, salidaErr, slurp := false, false, false, false, false
	var pos []string
	for _, a := range c.Args[1:] {
		switch {
		case a == "-r" || a == "--raw-output":
			raw = true
		case a == "-c" || a == "--compact-output":
			compacto = true
		case a == "-n" || a == "--null-input":
			nulo = true
		case a == "-e" || a == "--exit-status":
			salidaErr = true
		case a == "-s" || a == "--slurp":
			slurp = true
		case len(a) > 1 && a[0] == '-' && strings.Trim(a[1:], "rcnes") == "":
			raw = raw || strings.ContainsRune(a, 'r')
			compacto = compacto || strings.ContainsRune(a, 'c')
			nulo = nulo || strings.ContainsRune(a, 'n')
			salidaErr = salidaErr || strings.ContainsRune(a, 'e')
			slurp = slurp || strings.ContainsRune(a, 's')
		case strings.HasPrefix(a, "-") && a != "-":
			fmt.Fprintf(c.Err, "jq: Unknown option: %s\n[emulador] se emulan -r, -c, -n, -e y -s\n", a)
			return 2
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		fmt.Fprintln(c.Err, "Usage:\tjq [OPTIONS] FILTER [FILES...]")
		return 2
	}
	filtro, err := Compilar(pos[0])
	if err != nil {
		fmt.Fprintf(c.Err, "jq: error: %v\njq: 1 compile error\n", err)
		return 3
	}
	var entradas []any
	if nulo {
		entradas = []any{nil}
	} else {
		var datos [][]byte
		if len(pos) == 1 {
			datos = append(datos, c.Leer())
		}
		for _, f := range pos[1:] {
			b, err := c.Sh.FS.Leer(c.Sh.Cred, c.Abs(f))
			if err != nil {
				fmt.Fprintf(c.Err, "jq: error: Could not open %s: %v\n", f, err)
				return 2
			}
			datos = append(datos, b)
		}
		for _, d := range datos {
			vs, err := Decodificar(d)
			if err != nil {
				fmt.Fprintf(c.Err, "jq: error (at <stdin>:0): Cannot parse input: %v\n", err)
				return 2
			}
			entradas = append(entradas, vs...)
		}
		if slurp {
			entradas = []any{append([]any{}, entradas...)}
		}
	}
	ultimo := any(nil)
	hubo := false
	for _, in := range entradas {
		res, err := filtro(in)
		if err != nil {
			fmt.Fprintf(c.Err, "jq: error (at <stdin>:0): %v\n", err)
			return 5
		}
		for _, v := range res {
			fmt.Fprintln(c.Out, Formatear(v, compacto, raw))
			ultimo, hubo = v, true
		}
	}
	if salidaErr {
		if !hubo {
			return 4
		}
		if ultimo == nil || ultimo == false {
			return 1
		}
	}
	return 0
}

// --- utilidades de valores ---

func tipo(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case *Objeto:
		return "object"
	}
	return "unknown"
}

func verdadero(v any) bool { return !(v == nil || v == false) }

func descr(v any) string {
	s := Formatear(v, true, false)
	if len(s) > 11 {
		s = s[:10] + "..."
	}
	return fmt.Sprintf("%s (%s)", tipo(v), s)
}

// comparar ordena como jq: null < false < true < números < cadenas < arrays < objetos.
func comparar(a, b any) int {
	orden := map[string]int{"null": 0, "boolean": 1, "number": 3, "string": 4, "array": 5, "object": 6}
	ta, tb := tipo(a), tipo(b)
	if ta == "boolean" && a == true {
		orden["boolean"] = 2
	}
	oa := orden[ta]
	orden["boolean"] = 1
	if tb == "boolean" && b == true {
		orden["boolean"] = 2
	}
	ob := orden[tb]
	if oa != ob {
		return oa - ob
	}
	switch x := a.(type) {
	case float64:
		y := b.(float64)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	case string:
		return strings.Compare(x, b.(string))
	case []any:
		y := b.([]any)
		for i := 0; i < len(x) && i < len(y); i++ {
			if c := comparar(x[i], y[i]); c != 0 {
				return c
			}
		}
		return len(x) - len(y)
	case *Objeto:
		y := b.(*Objeto)
		ka, kb := append([]string(nil), x.Claves...), append([]string(nil), y.Claves...)
		sort.Strings(ka)
		sort.Strings(kb)
		if c := comparar(toAny(ka), toAny(kb)); c != 0 {
			return c
		}
		for _, k := range ka {
			if c := comparar(x.Valores[k], y.Valores[k]); c != 0 {
				return c
			}
		}
	}
	return 0
}

func toAny(s []string) []any {
	out := make([]any, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}
