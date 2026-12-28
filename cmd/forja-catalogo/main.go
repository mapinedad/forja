// forja-catalogo genera web/gen/misiones.json: el contenido estático de las misiones para que la
// interfaz muestre el texto sin esperar al motor WASM, con el módulo de cada una y el índice que
// valida el progreso. No incluye las pistas: se revelan una a una desde el motor.
//
// Con -paquetes DIR escribe además DIR/misiones-<módulo>.json: los archivos que el motor de cada
// módulo carga y valida con el método "cargar" (D22).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func main() {
	paquetes := flag.String("paquetes", "", "directorio donde escribir misiones-<módulo>.json")
	flag.Parse()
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
		Modulo      string             `json:"modulo"`
	}
	var out struct {
		Misiones []item         `json:"misiones"`
		Indice   mission.Indice `json:"indice"`
	}
	for _, m := range cat.Todas() {
		out.Misiones = append(out.Misiones, item{m.ID, m.Ruta, m.Nivel, m.Titulo, m.Resumen, m.XP, m.DuracionMin, m.Modos, m.Conceptos, m.Requisitos, m.Secciones, len(m.Pistas), m.Modulo()})
	}
	out.Indice = mission.IndiceDe(cat)
	if *paquetes != "" {
		for _, mod := range mission.Modulos {
			paq, err := mission.Paquete(missions.FS, cat, mod)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			b, err := json.Marshal(map[string]any{"archivos": paq})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(*paquetes, "misiones-"+mod+".json"), b, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
