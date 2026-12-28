package shell

import (
	"fmt"
	"strings"
)

// opciones analiza argumentos al estilo GNU. conValor lista las opciones cortas que llevan valor
// (p. ej. "nkt"); largas: mapa de nombre largo a la letra corta equivalente ("" si no hay), y las
// largas con valor se escriben con "=" al final de la clave ("lines=": 'n').
type opciones struct {
	cortas map[rune][]string
	largas map[string][]string
	pos    []string
}

func (o *opciones) tiene(r rune) bool { _, ok := o.cortas[r]; return ok }
func (o *opciones) valor(r rune, def string) string {
	v := o.cortas[r]
	if len(v) == 0 {
		return def
	}
	return v[len(v)-1]
}
func (o *opciones) larga(n string) bool { _, ok := o.largas[n]; return ok }

func parsear(args []string, conValor string, largas map[string]rune) (*opciones, error) {
	o := &opciones{cortas: map[rune][]string{}, largas: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			o.pos = append(o.pos, args[i+1:]...)
			return o, nil
		case strings.HasPrefix(a, "--"):
			nombre, val, conIgual := strings.Cut(a[2:], "=")
			r, ok := largas[nombre]
			rv, okv := largas[nombre+"="]
			switch {
			case okv:
				if !conIgual {
					if i+1 >= len(args) {
						return nil, fmt.Errorf("option '--%s' requires an argument", nombre)
					}
					i++
					val = args[i]
				}
				if rv != 0 {
					o.cortas[rv] = append(o.cortas[rv], val)
				}
				o.largas[nombre] = append(o.largas[nombre], val)
			case ok:
				if r != 0 {
					o.cortas[r] = append(o.cortas[r], "")
				}
				o.largas[nombre] = append(o.largas[nombre], "")
			default:
				return nil, fmt.Errorf("unrecognized option '%s'", a)
			}
		case len(a) > 1 && a[0] == '-':
			runes := []rune(a[1:])
			for j, r := range runes {
				if strings.ContainsRune(conValor, r) {
					val := string(runes[j+1:])
					if val == "" {
						if i+1 >= len(args) {
							return nil, fmt.Errorf("option requires an argument -- '%c'", r)
						}
						i++
						val = args[i]
					}
					o.cortas[r] = append(o.cortas[r], val)
					break
				}
				if r >= '0' && r <= '9' && strings.ContainsRune(conValor, '#') {
					o.cortas['#'] = append(o.cortas['#'], string(runes[j:]))
					break
				}
				o.cortas[r] = append(o.cortas[r], "")
			}
		default:
			o.pos = append(o.pos, a)
		}
	}
	return o, nil
}

// conOpciones envuelve una orden: analiza y, si hay error, lo informa como GNU.
func conOpciones(c *Ctx, conValor string, largas map[string]rune, validas string) (*opciones, bool) {
	o, err := parsear(c.Args[1:], conValor, largas)
	if err == nil && validas != "" {
		for r := range o.cortas {
			if !strings.ContainsRune(validas+conValor, r) && r != '#' {
				err = fmt.Errorf("invalid option -- '%c'", r)
				break
			}
		}
	}
	if err != nil {
		c.Errf("%v", err)
		fmt.Fprintf(c.Err, "Try '%s --help' for more information.\n", c.Args[0])
		return nil, false
	}
	return o, true
}
