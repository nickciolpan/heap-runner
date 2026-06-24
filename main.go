//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"
)

func main() {
	doc := js.Global().Get("document")
	canvasEl := doc.Call("getElementById", "game")
	panelEl := doc.Call("getElementById", "codepanel")

	cv := newCanvas(canvasEl)
	in := newInput()
	in.attach()
	g := newGame(cv, in, panelEl)

	// Optional ?room=N deep-link (handy for testing a specific room directly).
	startRoom := 0
	if params := js.Global().Get("URLSearchParams"); params.Truthy() {
		q := params.New(js.Global().Get("location").Get("search"))
		if rv := q.Call("get", "room"); rv.Truthy() {
			if n, err := strconv.Atoi(rv.String()); err == nil {
				startRoom = n
			}
		}
	}

	// The code-panel <select> calls window.golearnPill(idx) on change.
	js.Global().Set("golearnPill", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			g.setPill(args[0].Int())
		}
		return nil
	}))

	g.start() // enter room 0 cleanly
	if startRoom != 0 {
		g.enterRoom(startRoom) // then jump (leaves room 0 properly)
	}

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
