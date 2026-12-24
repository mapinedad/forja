// forja-catalogo genera web/gen/misiones.json: el contenido estático de las misiones para que la
// interfaz muestre el texto antes de que termine de cargar el motor WASM (presupuesto de carga).
// No incluye las pistas: se revelan una a una desde el motor.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func main() {
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	type item struct {
		ID          string             `json:"id"`
		Ruta        string             `json:"ruta"`
		Nivel       int                `json:"nivel"`
		Titulo      string             `json:"titulo"`
		Resumen     string             `json:"resumen"`
		XP          int                `json:"xp"`
		DuracionMin int                `json:"duracion_min"`
		Modos       []string           `json:"modos"`
		Conceptos   []string           `json:"conceptos"`
		Requisitos  mission.Requisitos `json:"requisitos"`
		Secciones   map[string]string  `json:"secciones"`
		PistasTotal int                `json:"pistas_total"`
	}
	var out struct {
		Misiones []item `json:"misiones"`
	}
	for _, m := range cat.Todas() {
		out.Misiones = append(out.Misiones, item{m.ID, m.Ruta, m.Nivel, m.Titulo, m.Resumen, m.XP, m.DuracionMin, m.Modos, m.Conceptos, m.Requisitos, m.Secciones, len(m.Pistas)})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
