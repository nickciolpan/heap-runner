//go:build js && wasm

package main

import "syscall/js"

func main() {
	doc := js.Global().Get("document")
	canvasEl := doc.Call("getElementById", "game")
	panelEl := doc.Call("getElementById", "codepanel")

	cv := newCanvas(canvasEl)
	in := newInput()
	in.attach()
	g := newGame(cv, in, panelEl)

	// The code-panel <select> calls window.golearnPill(idx) on change.
	js.Global().Set("golearnPill", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			g.setPill(args[0].Int())
		}
		return nil
	}))

	g.start()

	var raf js.Func
	raf = js.FuncOf(func(this js.Value, args []js.Value) any {
		ts := 0.0
		if len(args) > 0 {
			ts = args[0].Float()
		}
		g.frame(ts)
		js.Global().Call("requestAnimationFrame", raf)
		return nil
	})
	g.raf = raf
	js.Global().Call("requestAnimationFrame", raf)

	select {} // keep the Go runtime alive
}
