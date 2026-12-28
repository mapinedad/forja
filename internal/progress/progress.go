// Package progress define el formato de progreso local (sin cuentas ni telemetría).
// Un archivo importado es contenido no confiable (modelo de amenazas T14).
package progress

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"time"

	"github.com/mapinedad/forja/internal/game"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/mission"
)

const Version = 1

var reID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// EstadoMision guarda el avance en una misión.
type EstadoMision struct {
	Completada   bool   `json:"completada"`
	PistasUsadas int    `json:"pistas_usadas"`
	Intentos     int    `json:"intentos"`
	CompletadaEn string `json:"completada_en,omitempty"`
	XP           int    `json:"xp"`
}

// Progreso es el documento exportable.
type Progreso struct {
	Formato  string                  `json:"formato"`
	Version  int                     `json:"version"`
	XP       int                     `json:"xp"`
	Misiones map[string]EstadoMision `json:"misiones"`
}

// Nuevo crea un progreso vacío.
func Nuevo() *Progreso {
	return &Progreso{Formato: "forja-progreso", Version: Version, Misiones: map[string]EstadoMision{}}
}

// Importar valida y normaliza un JSON de progreso. Recalcula la XP con la fuente (catálogo o
// índice): el archivo no puede otorgar XP que las misiones publicadas no respalden.
func Importar(data []byte, cat mission.Fuente) (*Progreso, error) {
	if len(data) > limits.MaxProgreso {
		return nil, fmt.Errorf("el archivo de progreso supera %d bytes", limits.MaxProgreso)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var p Progreso
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("progreso inválido: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("progreso inválido: contenido extra al final")
	}
	if p.Formato != "forja-progreso" || p.Version != Version {
		return nil, fmt.Errorf("formato o versión de progreso no soportados")
	}
	if len(p.Misiones) > 5000 {
		return nil, fmt.Errorf("demasiadas misiones en el progreso")
	}
	out := Nuevo()
	for id, e := range p.Misiones {
		if !reID.MatchString(id) || len(id) > 64 {
			return nil, fmt.Errorf("id de misión inválido en el progreso")
		}
		m, ok := cat.Meta(id)
		if !ok {
			continue // misión de otra versión: se ignora
		}
		if e.PistasUsadas < 0 || e.PistasUsadas > m.Pistas || e.Intentos < 0 || e.Intentos > 1_000_000 {
			return nil, fmt.Errorf("valores fuera de rango para %s", id)
		}
		if e.CompletadaEn != "" {
			if _, err := time.Parse(time.RFC3339, e.CompletadaEn); err != nil {
				return nil, fmt.Errorf("fecha inválida para %s", id)
			}
		}
		e.XP = 0
		if e.Completada {
			e.XP = game.XP(m.XP, e.PistasUsadas)
		}
		out.Misiones[id] = e
	}
	out.recalcular()
	return out, nil
}

// Exportar serializa el progreso de forma determinista.
func (p *Progreso) Exportar() ([]byte, error) {
	p.recalcular()
	return json.MarshalIndent(p, "", "  ")
}

// PistaUsada registra el uso de una pista y devuelve el índice de la pista a mostrar.
func (p *Progreso) PistaUsada(m *mission.Mision) int {
	e := p.Misiones[m.ID]
	if e.PistasUsadas < len(m.Pistas) {
		e.PistasUsadas++
	}
	p.Misiones[m.ID] = e
	return e.PistasUsadas - 1
}

// Intento registra un intento de validación; si es correcto, marca la misión y otorga XP una vez.
func (p *Progreso) Intento(m *mission.Mision, ok bool, ahora time.Time) (xpNueva int) {
	e := p.Misiones[m.ID]
	e.Intentos++
	if ok && !e.Completada {
		e.Completada = true
		e.CompletadaEn = ahora.UTC().Format(time.RFC3339)
		e.XP = game.XPGanada(m, e.PistasUsadas)
		xpNueva = e.XP
	}
	p.Misiones[m.ID] = e
	p.recalcular()
	return xpNueva
}

func (p *Progreso) recalcular() {
	ids := make([]string, 0, len(p.Misiones))
	for id := range p.Misiones {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	total := 0
	for _, id := range ids {
		total += p.Misiones[id].XP
	}
	p.XP = total
}
