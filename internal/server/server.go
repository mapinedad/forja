// Package server implementa `forja ui`: HTTP solo en loopback, token de sesión y validación
// estricta de Host y Origin (modelo de amenazas T1, T2, T13). No existe ningún endpoint que
// ejecute comandos: el jugador escribe los comandos en su propia terminal.
package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mapinedad/forja/internal/limits"
)

// Ops es lo que el servidor puede pedir al motor real. Conjunto cerrado.
type Ops interface {
	Misiones(ctx context.Context) (any, error)
	Mision(ctx context.Context, id string) (any, error)
	Iniciar(ctx context.Context, id string) (any, error)
	Validar(ctx context.Context, id string) (any, error)
	Reiniciar(ctx context.Context, id string) (any, error)
	Pista(ctx context.Context, id string) (any, error)
	LeerProgreso(ctx context.Context) (any, error)
	GuardarProgreso(ctx context.Context, data []byte) (any, error)
}

// Rutas es la lista cerrada de rutas de la API. Una prueba falla si el router expone otra.
var Rutas = []string{
	"GET /api/misiones",
	"GET /api/misiones/{id}",
	"POST /api/misiones/{id}/start",
	"POST /api/misiones/{id}/check",
	"POST /api/misiones/{id}/reset",
	"POST /api/misiones/{id}/pista",
	"GET /api/progreso",
	"PUT /api/progreso",
}

var reID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Servidor HTTP de la UI local.
type Servidor struct {
	ops      Ops
	token    string
	hosts    map[string]bool
	origenes map[string]bool
	estatico fs.FS
	mu       sync.Mutex // una operación de escenario a la vez
	mux      *http.ServeMux
}

// Config del servidor.
type Config struct {
	Puerto     int    // 0 = aleatorio
	Codespace  string // CODESPACE_NAME (opcional)
	DominioFwd string // GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN (opcional)
}

// NuevoToken genera 32 bytes aleatorios en hex.
func NuevoToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Escuchar abre el socket SOLO en 127.0.0.1.
func Escuchar(puerto int) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", puerto))
}

// Nuevo crea el servidor para un puerto ya abierto.
func Nuevo(ops Ops, token string, puerto int, cfg Config, estatico fs.FS) *Servidor {
	s := &Servidor{ops: ops, token: token, estatico: estatico, hosts: map[string]bool{}, origenes: map[string]bool{}}
	for _, h := range []string{"127.0.0.1", "localhost"} {
		hp := fmt.Sprintf("%s:%d", h, puerto)
		s.hosts[hp] = true
		s.origenes["http://"+hp] = true
	}
	if cfg.Codespace != "" && cfg.DominioFwd != "" {
		h := fmt.Sprintf("%s-%d.%s", cfg.Codespace, puerto, cfg.DominioFwd)
		s.hosts[h] = true
		s.origenes["https://"+h] = true
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/misiones", s.api(func(r *http.Request, _ string) (any, error) { return s.ops.Misiones(r.Context()) }, false))
	mux.HandleFunc("GET /api/misiones/{id}", s.api(func(r *http.Request, id string) (any, error) { return s.ops.Mision(r.Context(), id) }, false))
	mux.HandleFunc("POST /api/misiones/{id}/start", s.api(func(r *http.Request, id string) (any, error) { return s.ops.Iniciar(r.Context(), id) }, true))
	mux.HandleFunc("POST /api/misiones/{id}/check", s.api(func(r *http.Request, id string) (any, error) { return s.ops.Validar(r.Context(), id) }, true))
	mux.HandleFunc("POST /api/misiones/{id}/reset", s.api(func(r *http.Request, id string) (any, error) { return s.ops.Reiniciar(r.Context(), id) }, true))
	mux.HandleFunc("POST /api/misiones/{id}/pista", s.api(func(r *http.Request, id string) (any, error) { return s.ops.Pista(r.Context(), id) }, true))
	mux.HandleFunc("GET /api/progreso", s.api(func(r *http.Request, _ string) (any, error) { return s.ops.LeerProgreso(r.Context()) }, false))
	mux.HandleFunc("PUT /api/progreso", s.api(func(r *http.Request, _ string) (any, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		return s.ops.GuardarProgreso(r.Context(), body)
	}, true))
	var archivos http.Handler = http.NotFoundHandler()
	if estatico != nil {
		archivos = http.FileServerFS(estatico)
	}
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.Error(w, "no existe", http.StatusNotFound)
			return
		}
		archivos.ServeHTTP(w, r)
	}))
	s.mux = mux
	return s
}

// HTTPServer devuelve un http.Server con timeouts.
func (s *Servidor) HTTPServer() *http.Server {
	return &http.Server{
		Handler:           s,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Minute, // `start` puede crear el clúster kind
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	// Host exacto: bloquea DNS rebinding.
	if !s.hosts[r.Host] {
		http.Error(w, "host no permitido", http.StatusMisdirectedRequest)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Servidor) api(fn func(*http.Request, string) (any, error), muta bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		origen := r.Header.Get("Origin")
		if origen != "" && !s.origenes[origen] {
			http.Error(w, "origen no permitido", http.StatusForbidden)
			return
		}
		if muta && origen == "" {
			http.Error(w, "falta Origin", http.StatusForbidden)
			return
		}
		auth := r.Header.Get("Authorization")
		tok, okPref := strings.CutPrefix(auth, "Bearer ")
		if !okPref || subtle.ConstantTimeCompare([]byte(tok), []byte(s.token)) != 1 {
			http.Error(w, "token inválido", http.StatusUnauthorized)
			return
		}
		id := r.PathValue("id")
		if id != "" && (len(id) > 64 || !reID.MatchString(id)) {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limits.MaxCuerpoHTTP)
		if muta {
			s.mu.Lock()
			defer s.mu.Unlock()
		}
		out, err := fn(r, id)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			var mbe *http.MaxBytesError
			code := http.StatusUnprocessableEntity
			if errors.As(err, &mbe) {
				code = http.StatusRequestEntityTooLarge
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "datos": out})
	}
}
