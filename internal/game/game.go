// Package game contiene la lógica común a los tres modos: validar, pistas y XP.
package game

import (
	"context"
	"fmt"
	"strings"

	"github.com/mapinedad/forja/internal/check"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
)

// InformeValidacion es el resultado de una sonda y sus afirmaciones.
type InformeValidacion struct {
	Sonda      string            `json:"sonda"`
	Objeto     string            `json:"objeto"`
	Existe     bool              `json:"existe"`
	Error      string            `json:"error,omitempty"`
	Resultados []check.Resultado `json:"resultados"`
}

// Informe es el resultado de validar una misión.
type Informe struct {
	Mision       string              `json:"mision"`
	OK           bool                `json:"ok"`
	Validaciones []InformeValidacion `json:"validaciones"`
}

// Validar ejecuta todas las validaciones de la misión. Valida ESTADO, nunca texto de comandos.
func Validar(ctx context.Context, m *mission.Mision, p probe.Prober) Informe {
	inf := Informe{Mision: m.ID, OK: true}
	for i, v := range m.Validacion {
		iv := InformeValidacion{Sonda: v.Sonda, Objeto: objeto(v)}
		doc, err := p.Probe(ctx, probe.FromValidacion(v))
		if err != nil {
			iv.Error = err.Error()
			inf.OK = false
			inf.Validaciones = append(inf.Validaciones, iv)
			continue
		}
		iv.Existe = doc != nil
		for _, c := range m.Compiladas(i) {
			r := c.Eval(doc)
			if !r.OK {
				inf.OK = false
			}
			iv.Resultados = append(iv.Resultados, r)
		}
		inf.Validaciones = append(inf.Validaciones, iv)
	}
	return inf
}

func objeto(v mission.Validacion) string {
	switch v.Sonda {
	case mission.SondaKubeObjeto:
		return fmt.Sprintf("%s/%s -n %s", v.Tipo, v.Nombre, v.Namespace)
	case "taller.archivo", "taller.git":
		return v.Ruta
	case "taller.procesos":
		return "procesos del taller"
	case "taller.puertos":
		return "puertos en escucha del taller"
	case "taller.entorno":
		if v.Nombre != "" {
			return "entorno de una terminal nueva (orden " + v.Nombre + ")"
		}
		return "entorno de una terminal nueva"
	default:
		return v.Nombre
	}
}

// Texto formatea el informe para la terminal.
func (inf Informe) Texto() string {
	var b strings.Builder
	for _, v := range inf.Validaciones {
		if v.Error != "" {
			fmt.Fprintf(&b, "✗ %s %s: no se pudo observar: %s\n", v.Sonda, v.Objeto, v.Error)
			continue
		}
		if !v.Existe {
			falla := false
			for _, r := range v.Resultados {
				falla = falla || !r.OK
			}
			if falla {
				fmt.Fprintf(&b, "✗ %s %s: no existe\n", v.Sonda, v.Objeto)
				if v.Sonda == mission.SondaDockerContenedor {
					fmt.Fprintf(&b, "  Mira la columna NAMES de `docker ps -a`: ahí ves cómo se llama cada contenedor y si terminó (Exited).\n")
				}
			} else {
				fmt.Fprintf(&b, "✓ %s %s: no existe, como se pide\n", v.Sonda, v.Objeto)
				continue
			}
		}
		for _, r := range v.Resultados {
			if r.OK {
				fmt.Fprintf(&b, "✓ %s %s %s\n", r.Ruta, r.Op, r.Esperado)
			} else if v.Existe {
				msg := r.Mensaje
				if msg == "" {
					msg = "no cumple"
				}
				fmt.Fprintf(&b, "✗ %s: %s (esperado %s %s, obtenido %s)\n", r.Ruta, msg, r.Op, r.Esperado, r.Obtenido)
			}
		}
	}
	if inf.OK {
		b.WriteString("Misión superada.\n")
	} else {
		b.WriteString("Todavía no. Revisa los puntos marcados con ✗.\n")
	}
	return b.String()
}

// XPGanada aplica una penalización de 10 % por pista usada, con un mínimo del 50 %.
func XPGanada(m *mission.Mision, pistasUsadas int) int { return XP(m.XP, pistasUsadas) }

// XP es XPGanada a partir de la XP base de la misión.
func XP(base, pistasUsadas int) int {
	if pistasUsadas < 0 {
		pistasUsadas = 0
	}
	pct := 100 - 10*pistasUsadas
	if pct < 50 {
		pct = 50
	}
	return base * pct / 100
}
