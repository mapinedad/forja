// Package shellparse divide una línea de comando al estilo POSIX, con un subconjunto acotado.
// Soporta comillas simples, dobles y escapes con barra invertida. Rechaza de forma explícita
// tuberías, redirecciones, sustitución de comandos, variables y encadenamiento: el emulador
// no los implementa y es mejor decirlo que fingir (docs/EMULADOR.md).
package shellparse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mapinedad/forja/internal/limits"
)

// ErrNoSoportado indica una construcción de shell que el emulador no implementa.
var ErrNoSoportado = errors.New("no soportado por el emulador")

// Split tokeniza una línea. Una línea vacía o de comentario devuelve nil, nil.
func Split(line string) ([]string, error) {
	if len(line) > limits.MaxLineaComando {
		return nil, fmt.Errorf("línea demasiado larga (máximo %d bytes)", limits.MaxLineaComando)
	}
	var (
		toks  []string
		cur   strings.Builder
		inTok bool
		i     int
		runes = []rune(line)
		n     = len(runes)
	)
	flush := func() {
		if inTok {
			toks = append(toks, cur.String())
			cur.Reset()
			inTok = false
		}
	}
	for i < n {
		c := runes[i]
		switch {
		case c == '#' && !inTok:
			i = n // comentario hasta el final
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			flush()
			i++
		case c == '\'':
			inTok = true
			j := i + 1
			for j < n && runes[j] != '\'' {
				cur.WriteRune(runes[j])
				j++
			}
			if j >= n {
				return nil, fmt.Errorf("comilla simple sin cerrar")
			}
			i = j + 1
		case c == '"':
			inTok = true
			j := i + 1
			for j < n && runes[j] != '"' {
				if runes[j] == '\\' && j+1 < n && strings.ContainsRune("\"\\$`", runes[j+1]) {
					cur.WriteRune(runes[j+1])
					j += 2
					continue
				}
				if runes[j] == '$' || runes[j] == '`' {
					return nil, fmt.Errorf("%w: variables y sustitución de comandos (%q)", ErrNoSoportado, string(runes[j]))
				}
				cur.WriteRune(runes[j])
				j++
			}
			if j >= n {
				return nil, fmt.Errorf("comilla doble sin cerrar")
			}
			i = j + 1
		case c == '\\':
			if i+1 < n {
				inTok = true
				cur.WriteRune(runes[i+1])
				i += 2
			} else {
				return nil, fmt.Errorf("barra invertida al final de la línea")
			}
		case strings.ContainsRune("|;&<>", c):
			return nil, fmt.Errorf("%w: %q (tuberías, redirecciones y encadenamiento)", ErrNoSoportado, string(c))
		case c == '$' || c == '`':
			return nil, fmt.Errorf("%w: variables y sustitución de comandos (%q)", ErrNoSoportado, string(c))
		case c == '(' || c == ')' || c == '{' || c == '}':
			if !inTok {
				return nil, fmt.Errorf("%w: agrupaciones de shell (%q)", ErrNoSoportado, string(c))
			}
			cur.WriteRune(c)
			i++
		default:
			inTok = true
			cur.WriteRune(c)
			i++
		}
		if len(toks) > limits.MaxTokens {
			return nil, fmt.Errorf("demasiados argumentos (máximo %d)", limits.MaxTokens)
		}
	}
	flush()
	return toks, nil
}
