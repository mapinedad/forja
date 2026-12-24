package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/game"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/progress"
	"github.com/mapinedad/forja/internal/real"
)

var httpErrServerClosed = http.ErrServerClosed

// ops conecta el servidor local con el modo real. Conjunto cerrado de operaciones.
type ops struct{ a *app }

func (o *ops) get(id string) (*mission.Mision, error) {
	m, ok := o.a.cat.Get(id)
	if !ok {
		return nil, fmt.Errorf("misión desconocida")
	}
	return m, nil
}

func (o *ops) Misiones(context.Context) (any, error) {
	p := o.a.leerProgreso()
	var out []map[string]any
	for _, m := range o.a.cat.Todas() {
		e := p.Misiones[m.ID]
		out = append(out, map[string]any{
			"id": m.ID, "ruta": m.Ruta, "nivel": m.Nivel, "titulo": m.Titulo, "resumen": m.Resumen,
			"xp": m.XP, "duracion_min": m.DuracionMin, "modos": m.Modos, "conceptos": m.Conceptos,
			"completada": e.Completada, "pistas_usadas": e.PistasUsadas,
		})
	}
	return out, nil
}

func (o *ops) Mision(_ context.Context, id string) (any, error) {
	m, err := o.get(id)
	if err != nil {
		return nil, err
	}
	e := o.a.leerProgreso().Misiones[m.ID]
	return map[string]any{
		"id": m.ID, "titulo": m.Titulo, "resumen": m.Resumen, "nivel": m.Nivel, "ruta": m.Ruta,
		"xp": m.XP, "duracion_min": m.DuracionMin, "requisitos": m.Requisitos, "modos": m.Modos,
		"secciones": m.Secciones, "pistas_total": len(m.Pistas), "pistas_vistas": m.Pistas[:e.PistasUsadas],
		"completada": e.Completada,
	}, nil
}

func (o *ops) Iniciar(ctx context.Context, id string) (any, error) {
	m, err := o.get(id)
	if err != nil {
		return nil, err
	}
	var log []string
	if err := o.a.env.Iniciar(ctx, m, func(s string) { log = append(log, s) }); err != nil {
		return nil, err
	}
	return map[string]any{"id": m.ID, "mensajes": log, "env": "eval \"$(forja env)\""}, nil
}

func (o *ops) Validar(ctx context.Context, id string) (any, error) {
	m, err := o.get(id)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	inf := game.Validar(ctx, m, real.Prober{E: o.a.env})
	p := o.a.leerProgreso()
	xp := p.Intento(m, inf.OK, time.Now())
	if err := o.a.guardarProgreso(p); err != nil {
		return nil, err
	}
	return map[string]any{"informe": inf, "texto": inf.Texto(), "xp_nueva": xp, "xp_total": p.XP}, nil
}

func (o *ops) Reiniciar(ctx context.Context, id string) (any, error) {
	m, err := o.get(id)
	if err != nil {
		return nil, err
	}
	plan, err := o.a.env.Plan(ctx, []*mission.Mision{m}, false)
	if err != nil {
		return nil, err
	}
	if err := o.a.env.Ejecutar(ctx, plan, []*mission.Mision{m}); err != nil {
		return nil, err
	}
	var borrados []string
	for _, x := range plan {
		borrados = append(borrados, x.Tipo+" "+x.Nombre)
	}
	if _, err := o.Iniciar(ctx, id); err != nil {
		return nil, err
	}
	return map[string]any{"id": m.ID, "borrados": strings.Join(borrados, ", ")}, nil
}

func (o *ops) Pista(_ context.Context, id string) (any, error) {
	m, err := o.get(id)
	if err != nil {
		return nil, err
	}
	p := o.a.leerProgreso()
	i := p.PistaUsada(m)
	if err := o.a.guardarProgreso(p); err != nil {
		return nil, err
	}
	return map[string]any{"numero": i + 1, "texto": m.Pistas[i]}, nil
}

func (o *ops) LeerProgreso(context.Context) (any, error) {
	b, err := o.a.leerProgreso().Exportar()
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (o *ops) GuardarProgreso(_ context.Context, data []byte) (any, error) {
	p, err := progress.Importar(data, o.a.cat)
	if err != nil {
		return nil, err
	}
	if err := o.a.guardarProgreso(p); err != nil {
		return nil, err
	}
	return map[string]int{"xp_total": p.XP}, nil
}
