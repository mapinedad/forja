package mission

import (
	"fmt"
	"io/fs"
	"path"
)

// Módulos del motor emulado (D22): el navegador descarga solo el WASM del módulo de la misión.
// El módulo se deduce de lo que la misión observa y prepara, no se declara a mano.
const (
	// ModuloPrereq: shell, Git, jq y red del taller.
	ModuloPrereq = "prereq"
	// ModuloContenedores: Docker y Kubernetes emulados (con el mismo shell).
	ModuloContenedores = "contenedores"
)

// Modulos es la lista cerrada de módulos, en el orden en que se construyen.
var Modulos = []string{ModuloPrereq, ModuloContenedores}

// Modulo devuelve el módulo del motor emulado que necesita la misión.
func (m *Mision) Modulo() string {
	mod, _ := m.modulo()
	return mod
}

func (m *Mision) modulo() (string, error) {
	cont := m.Escenario.Namespace != "" || len(m.Escenario.Limpiar.Contenedores) > 0
	pre := m.Requisitos.Taller
	for _, v := range m.Validacion {
		switch {
		case v.Sonda == SondaDockerContenedor || v.Sonda == SondaKubeObjeto:
			cont = true
		case SondaTaller(v.Sonda):
			pre = true
		}
	}
	switch {
	case cont && pre:
		return "", fmt.Errorf("mezcla el taller con Docker o Kubernetes: todavía no hay un módulo emulado con ambos (D22)")
	case cont:
		return ModuloContenedores, nil
	default:
		return ModuloPrereq, nil
	}
}

// Paquete devuelve los archivos que el motor WASM de un módulo necesita para cargar sus misiones
// con LoadFS: mision.yaml y es.md de cada misión del módulo y la política de imágenes.
func Paquete(fsys fs.FS, cat *Catalogo, modulo string) (map[string]string, error) {
	out := map[string]string{}
	leer := func(ruta string) error {
		b, err := fs.ReadFile(fsys, ruta)
		if err != nil {
			return err
		}
		out[ruta] = string(b)
		return nil
	}
	if err := leer("policy/imagenes.yaml"); err != nil {
		return nil, err
	}
	for _, m := range cat.Todas() {
		if m.Modulo() != modulo {
			continue
		}
		for _, f := range []string{"mision.yaml", "es.md"} {
			if err := leer(path.Join(m.Ruta, m.ID, f)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
