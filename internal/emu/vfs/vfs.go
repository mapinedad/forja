// Package vfs es un sistema de archivos virtual, plano y acotado, para el emulador.
package vfs

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/mapinedad/forja/internal/limits"
)

// Home es el directorio de trabajo del jugador en el emulador.
const Home = "/home/forja"

// FS guarda archivos en memoria (sin directorios reales: los directorios son prefijos).
type FS struct {
	files map[string][]byte
	total int
}

func New() *FS { return &FS{files: map[string][]byte{}} }

// Resolver convierte una ruta relativa al home en absoluta y limpia, sin salir de Home.
func Resolver(p string) (string, error) {
	if p == "" {
		return "", errors.New("ruta vacía")
	}
	if !strings.HasPrefix(p, "/") {
		p = Home + "/" + p
	}
	p = path.Clean(p)
	if p != Home && !strings.HasPrefix(p, Home+"/") {
		return "", fmt.Errorf("%s: en el emulador solo puedes usar archivos dentro de %s", p, Home)
	}
	if strings.ContainsRune(p, 0) {
		return "", errors.New("ruta inválida")
	}
	return p, nil
}

// Write crea o reemplaza un archivo respetando los límites.
func (f *FS) Write(p string, data []byte) error {
	abs, err := Resolver(p)
	if err != nil {
		return err
	}
	if abs == Home {
		return errors.New("no se puede escribir sobre el directorio home")
	}
	if len(data) > limits.MaxArchivoVirtual {
		return fmt.Errorf("archivo demasiado grande (máximo %d KiB)", limits.MaxArchivoVirtual>>10)
	}
	nuevo := f.total - len(f.files[abs]) + len(data)
	if nuevo > limits.MaxFSVirtual {
		return fmt.Errorf("el sistema de archivos virtual está lleno (máximo %d MiB)", limits.MaxFSVirtual>>20)
	}
	f.files[abs] = append([]byte(nil), data...)
	f.total = nuevo
	return nil
}

// Read lee un archivo.
func (f *FS) Read(p string) ([]byte, error) {
	abs, err := Resolver(p)
	if err != nil {
		return nil, err
	}
	b, ok := f.files[abs]
	if !ok {
		return nil, fmt.Errorf("%s: No existe el archivo o el directorio", p)
	}
	return append([]byte(nil), b...), nil
}

// Remove borra un archivo.
func (f *FS) Remove(p string) error {
	abs, err := Resolver(p)
	if err != nil {
		return err
	}
	b, ok := f.files[abs]
	if !ok {
		return fmt.Errorf("%s: No existe el archivo o el directorio", p)
	}
	f.total -= len(b)
	delete(f.files, abs)
	return nil
}

// List devuelve los nombres directamente bajo dir.
func (f *FS) List(dir string) ([]string, error) {
	abs, err := Resolver(dir)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for p := range f.files {
		if strings.HasPrefix(p, abs+"/") {
			rest := strings.TrimPrefix(p, abs+"/")
			if i := strings.IndexByte(rest, '/'); i >= 0 {
				set[rest[:i]+"/"] = true
			} else {
				set[rest] = true
			}
		}
	}
	if _, isFile := f.files[abs]; isFile {
		return []string{path.Base(abs)}, nil
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}
