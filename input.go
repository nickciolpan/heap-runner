//go:build js && wasm

package main

import (
	"strings"
	"sync"
	"syscall/js"
)

// input tracks the keyboard. keydown/keyup fire as JS callbacks; the game loop
// reads a per-frame snapshot, so we guard the maps with a small mutex.
type input struct {
	mu      sync.Mutex
	down    map[string]bool // currently held
	pressed map[string]bool // went down since last snapshot (live, set by callbacks)
	frame   map[string]bool // keys that went down during the last interval (stable per-frame)
}

func newInput() *input {
	return &input{
		down:    map[string]bool{},
		pressed: map[string]bool{},
		frame:   map[string]bool{},
	}
}

func normKey(k string) string {
	switch k {
	case "ArrowUp":
		return "up"
	case "ArrowDown":
		return "down"
	case "ArrowLeft":
		return "left"
	case "ArrowRight":
		return "right"
	case " ":
		return "space"
	}
	return strings.ToLower(k)
}

func (in *input) attach() {
	doc := js.Global().Get("document")
	keydown := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		k := normKey(ev.Get("key").String())
		// Keep arrows/space from scrolling the page.
		switch k {
		case "up", "down", "left", "right", "space":
			ev.Call("preventDefault")
		}
		in.mu.Lock()
		if !in.down[k] {
			in.pressed[k] = true
		}
		in.down[k] = true
		in.mu.Unlock()
		return nil
	})
	keyup := js.FuncOf(func(this js.Value, args []js.Value) any {
		k := normKey(args[0].Get("key").String())
		in.mu.Lock()
		in.down[k] = false
		in.mu.Unlock()
		return nil
	})
	doc.Call("addEventListener", "keydown", keydown)
	doc.Call("addEventListener", "keyup", keyup)
}

// snapshot must be called once at the start of each frame. After it, held() and
// justPressed() reflect a stable view of the frame.
func (in *input) snapshot() {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.frame = in.pressed
	in.pressed = map[string]bool{}
}

func (in *input) held(k string) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.down[k]
}

func (in *input) justPressed(k string) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.frame[k]
}

func (in *input) shift() bool { return in.held("shift") }
