// Package api expone la sesión emulada como un conjunto cerrado de métodos JSON.
// Lo usa el puente WebAssembly (cmd/forja-wasm) y se prueba de forma nativa.
package api

import (
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	"github.com/mapinedad/forja/internal/emu"
	"github.com/mapinedad/forja/internal/limits"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/progress"
)

// Version del motor (se sustituye en el build de release con -ldflags).
var Version = "0.1.0-dev"

// Motor envuelve una sesión emulada.
type Motor struct {
	s *emu.Sesion
}

// Nuevo crea un motor con el catálogo dado.
func Nuevo(cat *mission.Catalogo, seed uint64, t0 time.Time) *Motor {
	return &Motor{s: emu.NuevaSesion(cat, seed, t0)}
}

type resumen struct {
	ID          string   `json:"id"`
	Ruta        string   `json:"ruta"`
	Nivel       int      `json:"nivel"`
	Titulo      string   `json:"titulo"`
	Resumen     string   `json:"resumen"`
	XP          int      `json:"xp"`
	DuracionMin int      `json:"duracion_min"`
	Modos       []string `json:"modos"`
	Conceptos   []string `json:"conceptos"`
	Completada  bool     `json:"completada"`
	Pistas      int      `json:"pistas_usadas"`
}

type args struct {
	ID        string `json:"id"`
	Linea     string `json:"linea"`
	Cancelar  bool   `json:"cancelar,omitempty"`
	Ruta      string `json:"ruta"`
	Contenido string `json:"contenido"`
	JSON      string `json:"json"`
}

// Llamar ejecuta un método. Nunca hace panic hacia el llamador.
func (m *Motor) Llamar(metodo, argsJSON string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = errJSON(fmt.Errorf("error interno del motor: %v", r))
		}
	}()
	if len(argsJSON) > limits.MaxProgreso+1024 {
		return errJSON(fmt.Errorf("argumentos demasiado grandes"))
	}
	var a args
	if argsJSON != "" {
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return errJSON(fmt.Errorf("argumentos inválidos: %v", err))
		}
	}
	out, err := m.despachar(metodo, a)
	if err != nil {
		return errJSON(err)
	}
	b, err := json.Marshal(map[string]any{"ok": true, "datos": out})
	if err != nil {
		return errJSON(err)
	}
	return string(b)
}

func errJSON(err error) string {
	b, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
	return string(b)
}

func (m *Motor) despachar(metodo string, a args) (any, error) {
	s := m.s
	switch metodo {
	case "version":
		return map[string]string{"motor": Version}, nil
	case "memoria":
		// Para la prueba de resistencia (presupuesto de RAM). No expone datos del jugador.
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return map[string]uint64{"heap_alloc": ms.HeapAlloc, "sys": ms.Sys}, nil
	case "misiones":
		var out []resumen
		for _, x := range s.Cat.Todas() {
			e := s.Prog.Misiones[x.ID]
			out = append(out, resumen{x.ID, x.Ruta, x.Nivel, x.Titulo, x.Resumen, x.XP, x.DuracionMin, x.Modos, x.Conceptos, e.Completada, e.PistasUsadas})
		}
		return out, nil
	case "mision":
		x, ok := s.Cat.Get(a.ID)
		if !ok {
			return nil, fmt.Errorf("misión desconocida")
		}
		e := s.Prog.Misiones[x.ID]
		return map[string]any{
			"id": x.ID, "titulo": x.Titulo, "resumen": x.Resumen, "nivel": x.Nivel, "ruta": x.Ruta,
			"xp": x.XP, "duracion_min": x.DuracionMin, "requisitos": x.Requisitos, "modos": x.Modos,
			"secciones": x.Secciones, "pistas_total": len(x.Pistas), "pistas_vistas": x.Pistas[:e.PistasUsadas],
			"completada": e.Completada,
		}, nil
	case "iniciar":
		x, err := s.Iniciar(a.ID)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": x.ID}, nil
	case "reiniciar":
		x, err := s.Reiniciar(a.ID)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": x.ID}, nil
	case "exec":
		if a.Cancelar {
			s.Cancelar()
			return emu.Salida{Cwd: s.Sh.Cwd, Usuario: s.Sh.Usuario}, nil
		}
		return s.Exec(a.Linea), nil
	case "validar":
		inf, xp, err := s.Validar(a.ID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"informe": inf, "texto": inf.Texto(), "xp_nueva": xp, "xp_total": s.Prog.XP}, nil
	case "pista":
		n, p, err := s.Pista(a.ID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"numero": n, "texto": p}, nil
	case "escribir":
		return nil, s.FS.Write(a.Ruta, []byte(a.Contenido))
	case "leer":
		b, err := s.FS.Read(a.Ruta)
		if err != nil {
			return "", nil // archivo nuevo
		}
		return string(b), nil
	case "exportar":
		b, err := s.Prog.Exportar()
		if err != nil {
			return nil, err
		}
		return string(b), nil
	case "importar":
		p, err := progress.Importar([]byte(a.JSON), s.Cat)
		if err != nil {
			return nil, err
		}
		s.Prog = p
		return map[string]int{"xp_total": p.XP}, nil
	}
	return nil, fmt.Errorf("método desconocido %q", metodo)
}
