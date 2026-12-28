// Package probe define la interfaz de las sondas. Las implementaciones son:
//   - internal/emu: estado emulado (WASM y pruebas), sin acceso al sistema.
//   - internal/real: lista cerrada de comandos de solo lectura con argv fijo (solo binario nativo).
package probe

import (
	"context"

	"github.com/mapinedad/forja/internal/mission"
)

// Spec identifica qué observar.
type Spec struct {
	Sonda     string
	Nombre    string
	Tipo      string
	Namespace string
	Ruta      string
	Formato   string
}

// FromValidacion construye la especificación a partir de una validación de misión.
func FromValidacion(v mission.Validacion) Spec {
	return Spec{Sonda: v.Sonda, Nombre: v.Nombre, Tipo: v.Tipo, Namespace: v.Namespace, Ruta: v.Ruta, Formato: v.Formato}
}

// Prober observa el estado. Devuelve (nil, nil) si el objeto no existe.
// El documento devuelto tiene la forma de json.Unmarshal en any (map[string]any, []any, float64...).
type Prober interface {
	Probe(ctx context.Context, s Spec) (any, error)
}
