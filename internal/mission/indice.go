package mission

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// Meta es lo mínimo de una misión que hace falta para validar un progreso: su XP y sus pistas.
type Meta struct {
	XP     int `json:"xp"`
	Pistas int `json:"pistas"`
}

// Fuente da la Meta de cualquier misión conocida. La implementan el Catalogo (CLI, con todas las
// misiones) y el Indice (motor WASM, que solo carga las misiones de su módulo, D22).
type Fuente interface {
	Meta(id string) (Meta, bool)
}

// Meta implementa Fuente.
func (c *Catalogo) Meta(id string) (Meta, bool) {
	m, ok := c.porID[id]
	if !ok {
		return Meta{}, false
	}
	return Meta{XP: m.XP, Pistas: len(m.Pistas)}, true
}

// Indice es la Meta de todas las misiones publicadas (lo genera forja-catalogo).
type Indice map[string]Meta

// Meta implementa Fuente.
func (ix Indice) Meta(id string) (Meta, bool) {
	m, ok := ix[id]
	return m, ok
}

var reIDIndice = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ParseIndice decodifica y acota un índice recibido de la web.
func ParseIndice(data []byte) (Indice, error) {
	var ix Indice
	if err := json.Unmarshal(data, &ix); err != nil {
		return nil, fmt.Errorf("índice de misiones inválido: %w", err)
	}
	if len(ix) > 5000 {
		return nil, fmt.Errorf("índice de misiones demasiado grande")
	}
	for id, m := range ix {
		if len(id) > 64 || !reIDIndice.MatchString(id) {
			return nil, fmt.Errorf("índice: id de misión inválido %q", id)
		}
		if m.XP < 0 || m.XP > 10000 || m.Pistas < 0 || m.Pistas > 10 {
			return nil, fmt.Errorf("índice: valores fuera de rango para %s", id)
		}
	}
	return ix, nil
}

// IndiceDe construye el índice de un catálogo.
func IndiceDe(c *Catalogo) Indice {
	ix := Indice{}
	for _, m := range c.orden {
		ix[m.ID] = Meta{XP: m.XP, Pistas: len(m.Pistas)}
	}
	return ix
}
