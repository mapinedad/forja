// Package images contiene los Dockerfile de las imágenes propias de Forja. Se embeben en el
// binario `forja` para construirlas en la máquina del jugador (no se publica ninguna imagen).
package images

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

//go:embed taller/Dockerfile
var TallerDockerfile []byte

// EtiquetaTaller deriva la etiqueta de la imagen del contenido del Dockerfile: si cambia, se
// reconstruye sola.
func EtiquetaTaller() string {
	h := sha256.Sum256(TallerDockerfile)
	return hex.EncodeToString(h[:6])
}
