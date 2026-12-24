// Package check evalúa aserciones declarativas sobre documentos JSON genéricos.
// No hay eval, plantillas ni ejecución: solo rutas y operadores cerrados (modelo de amenazas T3).
package check

import (
	"fmt"
	"strconv"
	"strings"
)

const maxRuta = 256

type segKind int

const (
	segKey segKind = iota
	segIndex
	segAll
)

type segment struct {
	kind  segKind
	key   string
	index int
}

// Path es una ruta compilada, p. ej. `HostConfig.PortBindings["80/tcp"][0].HostPort`
// o `spec.template.spec.containers[*].image`.
type Path struct {
	src  string
	segs []segment
}

func (p Path) String() string { return p.src }

// HasWildcard indica si la ruta contiene [*].
func (p Path) HasWildcard() bool {
	for _, s := range p.segs {
		if s.kind == segAll {
			return true
		}
	}
	return false
}

// ParsePath compila una ruta. Gramática:
//
//	ruta    := clave ( '.' clave | '[' indice ']' )*
//	clave   := [A-Za-z0-9_-]+ | '[' "cadena" ']'
//	indice  := entero >= 0 | '*'
func ParsePath(s string) (Path, error) {
	if s == "" {
		return Path{}, fmt.Errorf("ruta vacía")
	}
	if len(s) > maxRuta {
		return Path{}, fmt.Errorf("ruta demasiado larga (%d > %d)", len(s), maxRuta)
	}
	p := Path{src: s}
	i := 0
	expectKey := true
	for i < len(s) {
		c := s[i]
		switch {
		case c == '.':
			if expectKey {
				return Path{}, fmt.Errorf("ruta %q: '.' inesperado en la posición %d", s, i)
			}
			expectKey = true
			i++
		case c == '[':
			end := i + 1
			if end < len(s) && s[end] == '"' {
				// clave entre comillas
				j := end + 1
				var b strings.Builder
				closed := false
				for j < len(s) {
					if s[j] == '\\' && j+1 < len(s) {
						b.WriteByte(s[j+1])
						j += 2
						continue
					}
					if s[j] == '"' {
						closed = true
						break
					}
					b.WriteByte(s[j])
					j++
				}
				if !closed || j+1 >= len(s) || s[j+1] != ']' {
					return Path{}, fmt.Errorf("ruta %q: clave entre comillas sin cerrar", s)
				}
				p.segs = append(p.segs, segment{kind: segKey, key: b.String()})
				i = j + 2
			} else {
				j := strings.IndexByte(s[end:], ']')
				if j < 0 {
					return Path{}, fmt.Errorf("ruta %q: '[' sin cerrar", s)
				}
				inner := s[end : end+j]
				if inner == "*" {
					p.segs = append(p.segs, segment{kind: segAll})
				} else {
					n, err := strconv.Atoi(inner)
					if err != nil || n < 0 || n > 1<<20 {
						return Path{}, fmt.Errorf("ruta %q: índice inválido %q", s, inner)
					}
					p.segs = append(p.segs, segment{kind: segIndex, index: n})
				}
				i = end + j + 1
			}
			expectKey = false
		default:
			if !expectKey {
				return Path{}, fmt.Errorf("ruta %q: se esperaba '.' o '[' en la posición %d", s, i)
			}
			j := i
			for j < len(s) && isKeyChar(s[j]) {
				j++
			}
			if j == i {
				return Path{}, fmt.Errorf("ruta %q: carácter inválido %q en la posición %d", s, c, i)
			}
			p.segs = append(p.segs, segment{kind: segKey, key: s[i:j]})
			i = j
			expectKey = false
		}
	}
	if expectKey {
		return Path{}, fmt.Errorf("ruta %q: termina en '.'", s)
	}
	return p, nil
}

func isKeyChar(c byte) bool {
	return c == '_' || c == '-' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// Eval devuelve los valores alcanzados por la ruta. Sin comodines devuelve 0 o 1 valores.
func (p Path) Eval(doc any) []any {
	cur := []any{doc}
	for _, s := range p.segs {
		var next []any
		for _, v := range cur {
			switch s.kind {
			case segKey:
				if m, ok := v.(map[string]any); ok {
					if x, ok := m[s.key]; ok {
						next = append(next, x)
					}
				}
			case segIndex:
				if a, ok := v.([]any); ok && s.index < len(a) {
					next = append(next, a[s.index])
				}
			case segAll:
				if a, ok := v.([]any); ok {
					next = append(next, a...)
				}
			}
		}
		cur = next
		if len(cur) == 0 {
			return nil
		}
	}
	return cur
}
