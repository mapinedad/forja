// Package yamlseguro valida la estructura de un YAML no confiable ANTES de decodificarlo.
// Decodificar directamente un YAML adversario pequeño (p. ej. 60 KB con miles de claves) puede
// agotar la memoria en go-yaml: lo encontró el fuzzing de la fase 1 (modelo de amenazas T3, T8).
package yamlseguro

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

// Limites estructurales.
type Limites struct {
	Nodos       int  // nodos totales en todos los documentos
	Profundidad int  // anidación máxima
	Claves      int  // claves por mapa
	Documentos  int  // documentos por archivo (1 = uno solo)
	Etiquetas   bool // permitir etiquetas explícitas (!!str...)
	Alias       bool // permitir anclas y alias (se cuentan los nodos expandidos: sin "billion laughs")
}

// Documentos valida como Validar y devuelve los documentos analizados.
func Documentos(data []byte, l Limites) ([]*yaml.Node, error) {
	var out []*yaml.Node
	err := validar(data, l, func(n *yaml.Node) { out = append(out, n) })
	return out, err
}

// Validar analiza el árbol de nodos (sin resolver tipos ni campos) y aplica los límites. Rechaza
// anclas y alias, claves duplicadas y, salvo que se permitan, etiquetas explícitas.
func Validar(data []byte, l Limites) error { return validar(data, l, nil) }

func validar(data []byte, l Limites, guardar func(*yaml.Node)) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	nodos, docs := 0, 0
	var walk func(*yaml.Node, int) error
	walk = func(x *yaml.Node, prof int) error {
		nodos++
		if nodos > l.Nodos {
			return fmt.Errorf("demasiados nodos YAML (máximo %d)", l.Nodos)
		}
		if prof > l.Profundidad {
			return fmt.Errorf("anidación YAML demasiado profunda (máximo %d)", l.Profundidad)
		}
		if !l.Alias && (x.Kind == yaml.AliasNode || x.Anchor != "") {
			return errors.New("anclas y alias YAML no están permitidos")
		}
		if x.Kind == yaml.AliasNode && x.Alias != nil {
			return walk(x.Alias, prof+1)
		}
		if !l.Etiquetas && x.Style&yaml.TaggedStyle != 0 {
			return fmt.Errorf("etiquetas YAML explícitas no están permitidas (%s)", x.Tag)
		}
		if x.Kind == yaml.MappingNode {
			if len(x.Content)/2 > l.Claves {
				return fmt.Errorf("un mapa YAML tiene demasiadas claves (máximo %d)", l.Claves)
			}
			vistas := make(map[string]bool, len(x.Content)/2)
			for i := 0; i+1 < len(x.Content); i += 2 {
				k := x.Content[i].Value
				if vistas[k] {
					return fmt.Errorf("clave YAML duplicada %q (línea %d)", k, x.Content[i].Line)
				}
				vistas[k] = true
			}
		}
		for _, c := range x.Content {
			if err := walk(c, prof+1); err != nil {
				return err
			}
		}
		return nil
	}
	for {
		var n yaml.Node
		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		docs++
		if docs > l.Documentos {
			if l.Documentos == 1 {
				return errors.New("el YAML debe contener un único documento")
			}
			return fmt.Errorf("demasiados documentos YAML (máximo %d)", l.Documentos)
		}
		if err := walk(&n, 0); err != nil {
			return err
		}
		if guardar != nil {
			nn := n
			guardar(&nn)
		}
	}
	return nil
}
