//go:build js && wasm

// Puente WebAssembly: expone globalThis.forja.llamar(metodo, argsJSON) -> JSON.
// No importa os/exec ni net: el emulador no puede ejecutar nada real (verificado en CI).
package main

import (
	"syscall/js"
	"time"

	"github.com/mapinedad/forja/internal/api"
	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

func main() {
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		js.Global().Set("forjaError", err.Error())
		return
	}
	seed := uint64(time.Now().UnixNano())
	m := api.Nuevo(cat, seed, time.Now())
	obj := js.Global().Get("Object").New()
	obj.Set("llamar", js.FuncOf(func(this js.Value, a []js.Value) any {
		if len(a) != 2 || a[0].Type() != js.TypeString || a[1].Type() != js.TypeString {
			return `{"ok":false,"error":"uso: llamar(metodo, argsJSON)"}`
		}
		return m.Llamar(a[0].String(), a[1].String())
	}))
	js.Global().Set("forja", obj)
	js.Global().Call("postMessage", js.ValueOf(map[string]any{"tipo": "listo"}))
	select {}
}
