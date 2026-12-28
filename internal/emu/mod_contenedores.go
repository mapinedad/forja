//go:build !forja_prereq

package emu

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/docker"
	"github.com/mapinedad/forja/internal/emu/kube"
	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/internal/probe"
)

// Módulo contenedores: Docker y Kubernetes emulados.
func init() {
	modulos = append(modulos, mission.ModuloContenedores)
	extensiones = append(extensiones, nuevoContenedores)
}

// imagenesConocidas describe las imágenes del registro emulado. Los campos que se comparan con
// la herramienta real (golden) están en internal/golden.
var imagenesConocidas = map[string]docker.Imagen{
	"nginx:1.30-alpine": {
		Repo: "nginx", Tag: "1.30-alpine",
		Entrypoint:   []string{"/docker-entrypoint.sh"},
		Cmd:          []string{"nginx", "-g", "daemon off;"},
		ExposedPorts: []string{"80/tcp"},
		StopSignal:   "SIGQUIT",
		Env:          []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "NGINX_VERSION=1.30.9"},
		Logs: []string{
			"/docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration",
			"/docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/",
			"/docker-entrypoint.sh: Configuration complete; ready for start up",
			"[emulador] nginx/1.30.9 arrancado y escuchando en el puerto 80",
		},
		Servidores: []string{"nginx", "nginx-debug"},
		ErrorExec:  "/docker-entrypoint.sh: exec: line 47: ",
	},
}

type extContenedores struct {
	docker *docker.Docker
	kube   *kube.Cluster
}

func nuevoContenedores(s *Sesion) extension {
	cat := s.Cat
	d := docker.New(s.clock, s.rng)
	registradas := map[string]bool{}
	for _, m := range cat.Todas() {
		for _, im := range m.Imagenes {
			if registradas[im.Ref] {
				continue
			}
			meta, ok := imagenesConocidas[im.Ref]
			if !ok {
				repo, tag, _ := strings.Cut(im.Ref, ":")
				meta = docker.Imagen{Repo: repo, Tag: tag}
			}
			meta.Digest = im.Digest
			img := meta
			d.Registrar(&img)
			registradas[im.Ref] = true
		}
	}
	existe := func(ref string) bool {
		r := strings.TrimPrefix(strings.TrimPrefix(ref, "docker.io/"), "library/")
		base := strings.Split(r, "@")[0]
		for _, m := range cat.Todas() {
			for _, im := range m.Imagenes {
				if base == im.Ref || strings.HasSuffix(r, "@"+im.Digest) {
					return true
				}
			}
		}
		return false
	}
	return &extContenedores{docker: d, kube: kube.New(s.clock, s.rng, existe)}
}

func (e *extContenedores) comandos(s *Sesion) {
	s.Sis.Comandos["docker"] = func(c *shell.Ctx) int {
		r := e.docker.Exec(c.Args[1:])
		io.WriteString(c.Out, r.Out)
		return r.Code
	}
	kubectl := func(c *shell.Ctx) int {
		r := e.kube.Exec(c.Args[1:], func(p string) ([]byte, error) {
			b, err := s.FS.Leer(c.Sh.Cred, c.Abs(p))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			return b, nil
		})
		io.WriteString(c.Out, r.Out)
		return r.Code
	}
	s.Sis.Comandos["kubectl"] = kubectl
	s.Sis.Comandos["k"] = kubectl
}

func (e *extContenedores) sondear(sp probe.Spec) (any, bool) {
	switch sp.Sonda {
	case mission.SondaDockerContenedor:
		return e.docker.InspectNombre(sp.Nombre), true
	case mission.SondaKubeObjeto:
		return e.kube.ObjetoJSON(sp.Tipo, sp.Namespace, sp.Nombre), true
	}
	return nil, false
}

func (e *extContenedores) preparar(m *mission.Mision) {
	if ns := m.Escenario.Namespace; ns != "" {
		e.kube.AsegurarNamespace(ns, map[string]string{
			"pod-security.kubernetes.io/enforce": m.Escenario.PSA,
			kube.LabelMision:                     m.ID,
		})
	}
}

func (e *extContenedores) limpiar(m *mission.Mision) {
	for _, c := range m.Escenario.Limpiar.Contenedores {
		e.docker.Eliminar(c)
	}
	if ns := m.Escenario.Namespace; ns != "" {
		e.kube.BorrarNamespace(ns)
	}
}

func (e *extContenedores) tick(d time.Duration) { e.kube.Tick(d) }

// Docker da acceso al daemon emulado (pruebas y comparación con golden).
func (s *Sesion) Docker() *docker.Docker {
	for _, e := range s.ext {
		if c, ok := e.(*extContenedores); ok {
			return c.docker
		}
	}
	return nil
}

// Kube da acceso al clúster emulado (pruebas).
func (s *Sesion) Kube() *kube.Cluster {
	for _, e := range s.ext {
		if c, ok := e.(*extContenedores); ok {
			return c.kube
		}
	}
	return nil
}
