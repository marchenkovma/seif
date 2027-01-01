//go:build js && wasm

// seifwasm — ядро Сейфа для автономного расширения Chrome. Работает в Web Worker.
package main

import (
	"encoding/json"
	"syscall/js"

	"seif/internal/bridge"
	"seif/internal/i18n"
)

func main() {
	var file []byte
	// Автоблокировку делает offscreen.js: он завершает Worker целиком,
	// и браузер освобождает всю его память вместе с ключом.
	s := &bridge.Session{Load: func() ([]byte, error) {
		if file == nil {
			return nil, i18n.Error("vault.error.not_chosen")
		}
		return file, nil
	}}

	// seifCall(запрос JSON, Uint8Array с файлом или null) → ответ JSON
	js.Global().Set("seifCall", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !args[1].IsNull() {
			file = make([]byte, args[1].Get("length").Int())
			js.CopyBytesToGo(file, args[1])
		}
		var r bridge.Request
		if err := json.Unmarshal([]byte(args[0].String()), &r); err != nil {
			out, _ := json.Marshal(bridge.Response{Error: "bad request"})
			return string(out)
		}
		out, _ := json.Marshal(s.Handle(r))
		return string(out)
	}))
	js.Global().Call("seifReady")
	select {}
}
