// Package sim contiene utilidades compartidas por los emuladores: reloj discreto,
// generador pseudoaleatorio determinista y un analizador de flags tipo CLI.
package sim

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

// Clock es un reloj simulado: avanza solo cuando el motor lo indica.
type Clock struct {
	t time.Time
}

// NewClock crea un reloj que empieza en t0 (UTC, truncado a segundos).
func NewClock(t0 time.Time) *Clock { return &Clock{t: t0.UTC().Truncate(time.Second)} }

func (c *Clock) Now() time.Time          { return c.t }
func (c *Clock) Advance(d time.Duration) { c.t = c.t.Add(d) }

// RNG es un generador determinista (semilla fija en pruebas).
type RNG struct{ r *rand.Rand }

func NewRNG(seed uint64) *RNG { return &RNG{r: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))} }

const hexdig = "0123456789abcdef"

// Hex devuelve n dígitos hexadecimales.
func (g *RNG) Hex(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = hexdig[g.r.IntN(16)]
	}
	return string(b)
}

// Kube devuelve n caracteres del alfabeto que usa Kubernetes para sufijos (sin vocales ni ambiguos).
func (g *RNG) Kube(n int) string {
	const alfabeto = "bcdfghjklmnpqrstvwxz2456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = alfabeto[g.r.IntN(len(alfabeto))]
	}
	return string(b)
}

// Edad formatea una duración como lo hace kubectl en la columna AGE.
func Edad(d time.Duration) string {
	s := int(d.Seconds())
	switch {
	case s < 0:
		return "0s"
	case s < 120:
		return fmt.Sprintf("%ds", s)
	case s < 600:
		m := s / 60
		if r := s % 60; r != 0 {
			return fmt.Sprintf("%dm%ds", m, r)
		}
		return fmt.Sprintf("%dm", m)
	case s < 3*3600:
		return fmt.Sprintf("%dm", s/60)
	default:
		return fmt.Sprintf("%dh", s/3600)
	}
}

// Humano formatea una duración como "3 seconds", "About a minute" (estilo docker ps, aproximado).
func Humano(d time.Duration) string {
	s := int(d.Seconds())
	switch {
	case s < 1:
		return "Less than a second"
	case s == 1:
		return "1 second"
	case s < 60:
		return fmt.Sprintf("%d seconds", s)
	case s < 120:
		return "About a minute"
	case s < 3600:
		return fmt.Sprintf("%d minutes", s/60)
	default:
		return fmt.Sprintf("%d hours", s/3600)
	}
}

// FlagSpec describe un flag.
type FlagSpec struct {
	Names []string // p. ej. {"-n", "--namespace"}
	Value bool     // true si espera valor
}

// Flags es el resultado del análisis.
type Flags struct {
	vals   map[string][]string
	Args   []string
	byName map[string]string
}

func (f *Flags) canon(n string) string {
	if c, ok := f.byName[n]; ok {
		return c
	}
	return n
}

// Has indica si se pasó el flag (acepta cualquiera de sus nombres).
func (f *Flags) Has(name string) bool { _, ok := f.vals[f.canon(name)]; return ok }

// Get devuelve el último valor del flag o def.
func (f *Flags) Get(name, def string) string {
	v := f.vals[f.canon(name)]
	if len(v) == 0 {
		return def
	}
	return v[len(v)-1]
}

// All devuelve todos los valores de un flag repetible.
func (f *Flags) All(name string) []string { return f.vals[f.canon(name)] }

// Parse analiza args. Si stopAtPositional es true, el primer argumento posicional y todo lo
// que sigue va a Args (como en `docker run IMAGE CMD...`).
func Parse(args []string, specs []FlagSpec, stopAtPositional bool) (*Flags, error) {
	f := &Flags{vals: map[string][]string{}, byName: map[string]string{}}
	value := map[string]bool{}
	for _, s := range specs {
		for _, n := range s.Names {
			f.byName[n] = s.Names[0]
			value[n] = s.Value
		}
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			f.Args = append(f.Args, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			if stopAtPositional {
				f.Args = append(f.Args, args[i:]...)
				break
			}
			f.Args = append(f.Args, a)
			continue
		}
		name, val, hasEq := strings.Cut(a, "=")
		canon, ok := f.byName[name]
		if !ok {
			// combinaciones de flags cortos booleanos: -it, -ad
			if !strings.HasPrefix(a, "--") && len(a) > 2 && !hasEq {
				okAll := true
				for _, r := range a[1:] {
					c, ok := f.byName["-"+string(r)]
					if !ok || value["-"+string(r)] {
						okAll = false
						break
					}
					f.vals[c] = append(f.vals[c], "true")
				}
				if okAll {
					continue
				}
			}
			return nil, fmt.Errorf("flag desconocido %q (el emulador implementa un subconjunto; ver `help`)", name)
		}
		if value[name] {
			if !hasEq {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("el flag %s necesita un valor", name)
				}
				i++
				val = args[i]
			}
			f.vals[canon] = append(f.vals[canon], val)
		} else {
			if hasEq {
				if val != "true" && val != "false" {
					return nil, fmt.Errorf("el flag %s es booleano", name)
				}
			} else {
				val = "true"
			}
			f.vals[canon] = append(f.vals[canon], val)
		}
	}
	return f, nil
}

// Bool devuelve el valor booleano de un flag.
func (f *Flags) Bool(canon string) bool { return f.Get(canon, "false") == "true" }

// Tabla formatea filas alineadas con 3 espacios entre columnas (como tabwriter de kubectl/docker).
func Tabla(filas [][]string) string {
	if len(filas) == 0 {
		return ""
	}
	anchos := make([]int, len(filas[0]))
	for _, f := range filas {
		for i, c := range f {
			if i < len(anchos) && len([]rune(c)) > anchos[i] {
				anchos[i] = len([]rune(c))
			}
		}
	}
	var b strings.Builder
	for _, f := range filas {
		for i, c := range f {
			b.WriteString(c)
			if i < len(f)-1 {
				b.WriteString(strings.Repeat(" ", anchos[i]-len([]rune(c))+3))
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
