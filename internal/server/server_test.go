package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

type fakeOps struct{ llamadas []string }

func (f *fakeOps) reg(n string) (any, error) {
	f.llamadas = append(f.llamadas, n)
	return map[string]string{"r": n}, nil
}
func (f *fakeOps) Misiones(context.Context) (any, error)                    { return f.reg("misiones") }
func (f *fakeOps) Mision(_ context.Context, id string) (any, error)         { return f.reg("mision:" + id) }
func (f *fakeOps) Iniciar(_ context.Context, id string) (any, error)        { return f.reg("start:" + id) }
func (f *fakeOps) Validar(_ context.Context, id string) (any, error)        { return f.reg("check:" + id) }
func (f *fakeOps) Reiniciar(_ context.Context, id string) (any, error)      { return f.reg("reset:" + id) }
func (f *fakeOps) Pista(_ context.Context, id string) (any, error)          { return f.reg("pista:" + id) }
func (f *fakeOps) LeerProgreso(context.Context) (any, error)                { return f.reg("leer") }
func (f *fakeOps) GuardarProgreso(_ context.Context, b []byte) (any, error) { return f.reg("guardar") }

const tok = "a1b2c3"

func srv(t *testing.T) (*Servidor, *fakeOps) {
	f := &fakeOps{}
	st := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>hola")}}
	return Nuevo(f, tok, 8800, Config{Codespace: "octo-space", DominioFwd: "app.github.dev"}, st), f
}

func do(s *Servidor, method, url, host, origin, auth, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Host = host
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestSeguridad(t *testing.T) {
	s, f := srv(t)
	h, o, a := "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer "+tok
	casos := []struct {
		nombre                          string
		method, url, host, origin, auth string
		code                            int
	}{
		{"ok listado", "GET", "/api/misiones", h, "", a, 200},
		{"ok start", "POST", "/api/misiones/docker-001-primer-contenedor/start", h, o, a, 200},
		{"dns rebinding", "GET", "/api/misiones", "evil.example:8800", "", a, 421},
		{"host sin puerto correcto", "GET", "/api/misiones", "127.0.0.1:9999", "", a, 421},
		{"origen ajeno", "POST", "/api/misiones/x/start", h, "https://evil.example", a, 403},
		{"origen null", "POST", "/api/misiones/x/start", h, "null", a, 403},
		{"POST sin origin", "POST", "/api/misiones/x/start", h, "", a, 403},
		{"sin token", "GET", "/api/misiones", h, "", "", 401},
		{"token malo", "GET", "/api/misiones", h, "", "Bearer zzz", 401},
		{"token en otro esquema", "GET", "/api/misiones", h, "", "Basic " + tok, 401},
		{"id con traversal", "POST", "/api/misiones/..%2f..%2fetc/start", h, o, a, 400},
		{"id mayúsculas", "POST", "/api/misiones/ABC/check", h, o, a, 400},
		{"ruta inexistente", "POST", "/api/exec", h, o, a, 405},
		{"ruta inexistente GET", "GET", "/api/exec", h, o, a, 404},
		{"método no permitido", "DELETE", "/api/progreso", h, o, a, 405},
		{"codespaces ok", "POST", "/api/misiones/x/check", "octo-space-8800.app.github.dev", "https://octo-space-8800.app.github.dev", a, 200},
		{"codespaces otro puerto", "POST", "/api/misiones/x/check", "octo-space-8800.app.github.dev", "https://octo-space-9000.app.github.dev", a, 403},
		{"estático sin token", "GET", "/", h, "", "", 200},
	}
	for _, c := range casos {
		w := do(s, c.method, c.url, c.host, c.origin, c.auth, "")
		if w.Code != c.code {
			t.Errorf("%s: code=%d quiero %d (%s)", c.nombre, w.Code, c.code, strings.TrimSpace(w.Body.String()))
		}
	}
	for _, l := range f.llamadas {
		if strings.Contains(l, "..") || strings.Contains(l, "ABC") {
			t.Fatalf("una petición rechazada llegó al motor: %s", l)
		}
	}
}

func TestCabeceras(t *testing.T) {
	s, _ := srv(t)
	w := do(s, "GET", "/", "127.0.0.1:8800", "", "", "")
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy"} {
		if w.Header().Get(h) == "" {
			t.Errorf("falta %s", h)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("CSP sin frame-ancestors")
	}
}

func TestCuerpoLimitado(t *testing.T) {
	s, _ := srv(t)
	big := strings.Repeat("x", 300<<10)
	w := do(s, "PUT", "/api/progreso", "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer "+tok, big)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("code=%d", w.Code)
	}
}

// La API es un conjunto cerrado: cualquier ruta nueva debe añadirse a Rutas y al modelo de amenazas.
func TestRutasCerradas(t *testing.T) {
	s, _ := srv(t)
	if len(Rutas) != 8 {
		t.Fatalf("hay %d rutas; actualiza docs/MODELO-AMENAZAS.md si cambian", len(Rutas))
	}
	for _, rt := range Rutas {
		method, path, _ := strings.Cut(rt, " ")
		path = strings.ReplaceAll(path, "{id}", "x")
		origin := "http://127.0.0.1:8800"
		w := do(s, method, path, "127.0.0.1:8800", origin, "Bearer "+tok, "{}")
		if w.Code == 404 || w.Code == 405 {
			t.Errorf("%s no está registrada (code %d)", rt, w.Code)
		}
	}
	for _, p := range []string{"/api/exec", "/api/shell", "/api/run", "/api/comando", "/api/misiones/x/exec"} {
		for _, m := range []string{"GET", "POST", "PUT"} {
			w := do(s, m, p, "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer "+tok, "")
			b, _ := io.ReadAll(w.Body)
			if w.Code != 404 && w.Code != 405 {
				t.Errorf("%s %s respondió %d: %s", m, p, w.Code, b)
			}
		}
	}
}

func TestEscucharSoloLoopback(t *testing.T) {
	l, err := Escuchar(0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if !strings.HasPrefix(l.Addr().String(), "127.0.0.1:") {
		t.Fatalf("escucha en %s", l.Addr())
	}
}

func FuzzServidor(f *testing.F) {
	f.Add("POST", "/api/misiones/x/start", "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer a1b2c3")
	s, _ := srv(&testing.T{})
	f.Fuzz(func(t *testing.T, method, path, host, origin, auth string) {
		if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, " \r\n#?") || len(method) == 0 || strings.ContainsAny(method, " \r\n/") {
			return
		}
		defer func() { _ = recover() }() // httptest.NewRequest hace panic con entradas inválidas
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code == 200 && strings.HasPrefix(path, "/api/") && auth != "Bearer "+tok {
			t.Fatalf("200 sin token válido: %s %s", method, path)
		}
	})
}

// Presupuesto: el servidor no debe superar 100 MB ni crecer sin control bajo carga.
func TestEstresMemoria(t *testing.T) {
	if testing.Short() {
		t.Skip("estrés omitido en -short")
	}
	s, _ := srv(t)
	var ms runtime.MemStats
	carga := func(n int) {
		for i := 0; i < n; i++ {
			do(s, "POST", "/api/misiones/docker-001-primer-contenedor/check", "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer "+tok, "")
			do(s, "PUT", "/api/progreso", "127.0.0.1:8800", "http://127.0.0.1:8800", "Bearer "+tok, strings.Repeat("x", 10<<10))
			do(s, "GET", "/api/misiones", "evil:1", "", "", "")
		}
	}
	carga(5000)
	runtime.GC()
	runtime.ReadMemStats(&ms)
	mitad := ms.HeapAlloc
	carga(5000)
	runtime.GC()
	runtime.ReadMemStats(&ms)
	t.Logf("heap mitad=%.1f MB fin=%.1f MB sys=%.1f MB", float64(mitad)/1e6, float64(ms.HeapAlloc)/1e6, float64(ms.Sys)/1e6)
	if ms.Sys > 100<<20 {
		t.Fatalf("Sys=%d supera 100 MB", ms.Sys)
	}
	if float64(ms.HeapAlloc) > float64(mitad)*1.1+1<<20 {
		t.Fatalf("el heap crece: %d → %d", mitad, ms.HeapAlloc)
	}
}
