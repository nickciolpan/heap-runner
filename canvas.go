//go:build js && wasm

package main

import (
	"math"
	"syscall/js"
)

// Color palette — kept in one place so the visual language stays consistent.
const (
	colBG       = "#0d1117"
	colGrid     = "#161b22"
	colCell     = "#1f2933"
	colCellEdge = "#3b4b5a"
	colCyan     = "#56d4dd"
	colText     = "#e6edf3"
	colDim      = "#8b98a5"
	colCoin     = "#7fb2ff" // value coin (steel blue)
	colCoinIce  = "#bfe0ff"
	colArrow    = "#ffb454" // pointer arrow (amber)
	colGhost    = "#ffffff"
	colNil      = "#f85149" // nil / panic red
	colGreen    = "#3fb950"
	colGold     = "#e3b341" // mutex
	colPipe     = "#39c5bb" // channel teal
	colRace     = "#ff5c5c"
	colTarget   = "#a371f7" // target / struct accent (violet)
)

// canvas wraps the 2D rendering context with small typed helpers so the rest of
// the game never touches syscall/js drawing calls directly.
type canvas struct {
	ctx js.Value
	w   float64
	h   float64
}

func newCanvas(el js.Value) *canvas {
	ctx := el.Call("getContext", "2d")
	return &canvas{
		ctx: ctx,
		w:   el.Get("width").Float(),
		h:   el.Get("height").Float(),
	}
}

func (c *canvas) set(prop, val string) { c.ctx.Set(prop, val) }

func (c *canvas) alpha(a float64) { c.ctx.Set("globalAlpha", a) }

func (c *canvas) clear() {
	c.alpha(1)
	c.set("fillStyle", colBG)
	c.ctx.Call("fillRect", 0, 0, c.w, c.h)
}

func (c *canvas) rect(x, y, w, h float64, fill string) {
	c.set("fillStyle", fill)
	c.ctx.Call("fillRect", x, y, w, h)
}

// roundRect draws a filled rounded rectangle, optionally stroked.
func (c *canvas) roundRect(x, y, w, h, r float64, fill, stroke string, lw float64) {
	ctx := c.ctx
	ctx.Call("beginPath")
	ctx.Call("roundRect", x, y, w, h, r)
	if fill != "" {
		c.set("fillStyle", fill)
		ctx.Call("fill")
	}
	if stroke != "" {
		c.set("strokeStyle", stroke)
		c.set("lineWidth", "")
		ctx.Set("lineWidth", lw)
		ctx.Call("stroke")
	}
}

func (c *canvas) disc(x, y, r float64, fill, stroke string, lw float64) {
	ctx := c.ctx
	ctx.Call("beginPath")
	ctx.Call("arc", x, y, r, 0, 6.2831853)
	if fill != "" {
		c.set("fillStyle", fill)
		ctx.Call("fill")
	}
	if stroke != "" {
		c.set("strokeStyle", stroke)
		ctx.Set("lineWidth", lw)
		ctx.Call("stroke")
	}
}

func (c *canvas) line(x1, y1, x2, y2 float64, color string, lw float64) {
	ctx := c.ctx
	c.set("strokeStyle", color)
	ctx.Set("lineWidth", lw)
	ctx.Call("beginPath")
	ctx.Call("moveTo", x1, y1)
	ctx.Call("lineTo", x2, y2)
	ctx.Call("stroke")
}

// arrow draws a line from (x1,y1) to (x2,y2) with an arrowhead at the end.
func (c *canvas) arrow(x1, y1, x2, y2 float64, color string, lw float64) {
	c.line(x1, y1, x2, y2, color, lw)
	dx, dy := x2-x1, y2-y1
	d := hyp(dx, dy)
	if d < 0.001 {
		return
	}
	ux, uy := dx/d, dy/d
	const head = 12
	// two barbs
	bx, by := x2-ux*head, y2-uy*head
	px, py := -uy, ux // perpendicular
	c.line(x2, y2, bx+px*7, by+py*7, color, lw)
	c.line(x2, y2, bx-px*7, by-py*7, color, lw)
}

// dashedLine is used for rubber-band tethers and pending links.
func (c *canvas) dashedLine(x1, y1, x2, y2 float64, color string, lw float64) {
	ctx := c.ctx
	ctx.Call("setLineDash", sliceToJS([]any{6, 5}))
	c.line(x1, y1, x2, y2, color, lw)
	ctx.Call("setLineDash", sliceToJS([]any{}))
}

func (c *canvas) text(s string, x, y float64, font, color, align string) {
	ctx := c.ctx
	c.set("font", font)
	c.set("fillStyle", color)
	c.set("textAlign", align)
	c.set("textBaseline", "middle")
	ctx.Call("fillText", s, x, y)
}

func sliceToJS(items []any) js.Value {
	arr := js.Global().Get("Array").New()
	for _, it := range items {
		arr.Call("push", it)
	}
	return arr
}

func hyp(a, b float64) float64 {
	return math.Hypot(a, b)
}
