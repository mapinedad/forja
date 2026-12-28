//go:build !forja_contenedores

package emu

import (
	"time"

	"github.com/mapinedad/forja/internal/emu/git"
	"github.com/mapinedad/forja/internal/emu/jq"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
)

// Módulo prereq: Git y jq emulados sobre el shell del taller.
func init() {
	modulos = append(modulos, mission.ModuloPrereq)
	extensiones = append(extensiones, func(*Sesion) extension { return extPrereq{} })
}

type extPrereq struct{}

func (extPrereq) comandos(s *Sesion) {
	git.Registrar(s.Sis.Comandos)
	jq.Registrar(s.Sis.Comandos)
}
func (extPrereq) sondear(probe.Spec) (any, bool) { return nil, false }
func (extPrereq) preparar(*mission.Mision)       {}
func (extPrereq) limpiar(*mission.Mision)        {}
func (extPrereq) tick(time.Duration)             {}
