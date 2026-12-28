// Package limits concentra los límites de recursos del motor (modelo de amenazas T8, T9).
package limits

import "sync"

// Límites globales. Cualquier cambio debe reflejarse en docs/MODELO-AMENAZAS.md.
const (
	MaxLineaComando    = 8 << 10   // 8 KiB por línea de comando
	MaxArchivoVirtual  = 256 << 10 // 256 KiB por archivo del FS virtual
	MaxFSVirtual       = 8 << 20   // 8 MiB en total en el FS virtual
	MaxSalidaComando   = 1 << 20   // 1 MiB de salida retenida por comando
	MaxTokens          = 512       // argumentos por comando
	MaxObjetosKube     = 2000      // objetos en el API server emulado
	MaxContenedores    = 200       // contenedores en el Docker emulado
	MaxMision          = 64 << 10  // mision.yaml
	MaxMarkdown        = 64 << 10  // es.md
	MaxProgreso        = 1 << 20   // archivo de progreso importado
	MaxPaquete         = 4 << 20   // paquete de misiones que la web pasa al motor WASM (D22)
	MaxArchivosPaquete = 2000      // archivos en ese paquete
	MaxCuerpoHTTP      = 256 << 10 // cuerpo de petición en forja ui
	MaxSalidaSonda     = 4 << 20   // salida de una sonda real (docker/kubectl)
)

// RingBuffer es un io.Writer acotado que conserva los últimos Cap bytes.
// Es seguro para uso concurrente.
type RingBuffer struct {
	mu        sync.Mutex
	buf       []byte
	cap       int
	start     int
	n         int
	truncated bool
}

// NewRingBuffer crea un buffer circular de capacidad c (> 0).
func NewRingBuffer(c int) *RingBuffer {
	if c <= 0 {
		c = 1
	}
	return &RingBuffer{buf: make([]byte, c), cap: c}
}

// Write nunca falla; descarta los bytes más antiguos si se supera la capacidad.
func (r *RingBuffer) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := len(p)
	if len(p) >= r.cap {
		if len(p) > r.cap || r.n > 0 {
			r.truncated = true
		}
		copy(r.buf, p[len(p)-r.cap:])
		r.start, r.n = 0, r.cap
		return total, nil
	}
	for _, b := range p {
		if r.n < r.cap {
			r.buf[(r.start+r.n)%r.cap] = b
			r.n++
		} else {
			r.buf[r.start] = b
			r.start = (r.start + 1) % r.cap
			r.truncated = true
		}
	}
	return total, nil
}

// Bytes devuelve una copia del contenido actual en orden.
func (r *RingBuffer) Bytes() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]byte, r.n)
	for i := 0; i < r.n; i++ {
		out[i] = r.buf[(r.start+i)%r.cap]
	}
	return out
}

// String devuelve el contenido como texto.
func (r *RingBuffer) String() string { return string(r.Bytes()) }

// Truncated indica si se descartaron bytes.
func (r *RingBuffer) Truncated() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.truncated
}

// Len devuelve los bytes retenidos.
func (r *RingBuffer) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}
