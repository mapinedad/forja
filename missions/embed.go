// Package missions embebe las misiones (solo mision.yaml, es.md y la política) en los binarios.
// Los scripts de solucion/ NO se embeben: solo los ejecuta la CI (modelo de amenazas T3).
package missions

import "embed"

//go:embed */*/mision.yaml */*/es.md policy/imagenes.yaml
var FS embed.FS
