//go:build js && wasm

// Puente WebAssembly: expone globalThis.forja.llamar(metodo, argsJSON) -> JSON.
// No importa os/exec ni net: el emulador no puede ejecutar nada real (verificado en CI).
// Se compila una vez por módulo (etiquetas forja_prereq y forja_contenedores, D22). Las misiones
// no van incrustadas: el worker las pasa con el método "cargar" y se validan aquí.
package main

import (
	"syscall/js"
	"time"

	"github.com/mapinedad/forja/internal/api"
)

func main() {
	seed := uint64(time.Now().UnixNano())
	m := api.NuevoSinMisiones(seed, time.Now())
	obj := js.Global().Get("Object").New()
	obj.Set("llamar", js.FuncOf(func(this js.Value, a []js.Value) any {
		if len(a) != 2 || a[0].Type() != js.TypeString || a[1].Type() != js.TypeString {
			return `{"ok":false,"error":"uso: llamar(metodo, argsJSON)"}`
		}
		return m.Llamar(a[0].String(), a[1].String())
	}))
	js.Global().Set("forja", obj)
	// El worker carga las misiones antes de avisar a la página (web/src/worker.ts).
	if f := js.Global().Get("__forjaListo"); f.Type() == js.TypeFunction {
		f.Invoke()
	} else {
		js.Global().Call("postMessage", js.ValueOf(map[string]any{"tipo": "listo"}))
	}
	select {}
}
