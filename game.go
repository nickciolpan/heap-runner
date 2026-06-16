//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"
)

// ---- cells -----------------------------------------------------------------

type cellKind int

const (
	kindPlain   cellKind = iota
	kindTarget           // the cell an assertion is about
	kindNil              // a nil *int: cracked, dereferencing panics
	kindCounter          // shared counter for the race room
	kindStruct           // a struct cell (drawn as a grouped box)
	kindSlot             // a stack-frame slot where ghost copies land
)

type cell struct {
	id       int
	label    string
	x, y     float64
	w, h     float64
	value    int
	hasValue bool // a nil cell has no value
	kind     cellKind
	note     string  // small caption under the cell
	flash    float64 // write-flash timer
	tear     float64 // race-tear intensity 0..1
}

func (c *cell) cx() float64 { return c.x + c.w/2 }
func (c *cell) cy() float64 { return c.y + c.h/2 }
func (c *cell) contains(px, py float64) bool {
	return px >= c.x && px <= c.x+c.w && py >= c.y && py <= c.y+c.h
}

// ---- carried item ----------------------------------------------------------

type carryKind int

const (
	carryNone carryKind = iota
	carryCoin
	carryArrow
	carryLock // the mutex padlock token (level 2)
)

type carried struct {
	kind   carryKind
	frozen int // value coin: a frozen snapshot
	srcID  int // pointer arrow: id of the cell it points at (&cell)
}

// ---- ghost copy (value-semantics animation) --------------------------------

type ghost struct {
	x, y   float64
	tx, ty float64
	num    int
	bumpTo int // value the copy is mutated to during the bump phase
	label  string
	phase  int // 0 travel-in, 1 bump, 2 fade-out
	t      float64
	alpha  float64
}

// ---- shard (nil-panic effect) ----------------------------------------------

type shard struct {
	x, y, vx, vy float64
	life         float64
}

// ---- room ------------------------------------------------------------------

// Room is a struct of closures rather than an interface: each room factory in
// level1.go / level2.go captures its own local state and wires up these hooks.
type room struct {
	level   int
	name    string
	lesson  string
	want    string
	cells   []*cell
	pills   []string
	pillIdx int
	hint    string

	code   func(r *room) string
	enter  func(g *game, r *room)
	update func(g *game, r *room, dt float64)
	draw   func(g *game, r *room) // extra room drawing (pipes, workers, ...)
	onSlam func(g *game, r *room, target *cell)
	won    func(g *game, r *room) bool
	leave  func(g *game, r *room)
	setpil func(g *game, r *room, idx int)
}

func (r *room) cell(id int) *cell {
	for _, c := range r.cells {
		if c.id == id {
			return c
		}
	}
	return nil
}

// ---- game ------------------------------------------------------------------

const (
	canvasW = 720.0
	canvasH = 640.0
	hudTop  = 76.0
	hudBot  = 44.0
)

type game struct {
	cv    *canvas
	in    *input
	panel js.Value // #codepanel DOM element

	gx, gy float64
	carry  carried
	ghosts []*ghost
	shards []*shard

	rooms []*room
	cur   int

	toast   string
	toastT  float64
	flash   float64 // green win-flash
	lastWon bool

	panelKey string

	// play rectangle
	ax, ay, aw, ah float64
	spawnX, spawnY float64

	lastTS float64
	raf    js.Func
}

// enableLevel2 gates the goroutine level. It is built and ready (see PLAN.md)
// but parked until Level 1 has been play-tested. Flip to true to ship Level 2.
const enableLevel2 = false

func newGame(cv *canvas, in *input, panel js.Value) *game {
	g := &game{cv: cv, in: in, panel: panel}
	g.ax, g.ay = 16, hudTop
	g.aw, g.ah = canvasW-32, canvasH-hudTop-hudBot
	g.spawnX, g.spawnY = g.ax+40, g.ay+g.ah-40
	g.rooms = append(g.rooms, level1Rooms()...)
	if enableLevel2 {
		g.rooms = append(g.rooms, level2Rooms()...)
	}
	return g
}

func (g *game) room() *room { return g.rooms[g.cur] }

func (g *game) start() {
	g.enterRoom(0)
}

func (g *game) enterRoom(i int) {
	if i < 0 || i >= len(g.rooms) {
		return
	}
	if old := g.rooms[g.cur]; old.leave != nil && g.cur != i {
		old.leave(g, old)
	} else if g.cur == i && g.room().leave != nil {
		// re-entering same room (reset)
		g.room().leave(g, g.room())
	}
	g.cur = i
	g.carry = carried{}
	g.ghosts = nil
	g.shards = nil
	g.gx, g.gy = g.spawnX, g.spawnY
	r := g.room()
	if r.enter != nil {
		r.enter(g, r)
	}
	g.lastWon = false
	g.panelKey = "" // force code-panel rebuild
}

// roomIndexInLevel returns (n, total) for the HUD, e.g. room 2 of 5.
func (g *game) roomIndexInLevel() (int, int) {
	lvl := g.room().level
	n, total, idx := 0, 0, 0
	for _, r := range g.rooms {
		if r.level == lvl {
			total++
			if r == g.room() {
				idx = total
			}
		}
	}
	n = idx
	return n, total
}

// ---- per-frame -------------------------------------------------------------

func (g *game) frame(ts float64) {
	dt := 0.016
	if g.lastTS > 0 {
		dt = (ts - g.lastTS) / 1000
		if dt > 0.05 {
			dt = 0.05
		}
	}
	g.lastTS = ts
	g.in.snapshot()
	g.update(dt)
	g.draw()
}

func (g *game) update(dt float64) {
	r := g.room()

	// --- navigation / reset keys ---
	if g.in.justPressed("n") {
		g.enterRoom(g.cur + 1)
		return
	}
	if g.in.justPressed("p") {
		g.enterRoom(g.cur - 1)
		return
	}
	if g.in.justPressed("r") {
		g.enterRoom(g.cur)
		return
	}

	// --- movement ---
	speed := 230.0
	if g.in.held("space") {
		speed = 380.0
	}
	var dx, dy float64
	if g.in.held("a") || g.in.held("left") {
		dx -= 1
	}
	if g.in.held("d") || g.in.held("right") {
		dx += 1
	}
	if g.in.held("w") || g.in.held("up") {
		dy -= 1
	}
	if g.in.held("s") || g.in.held("down") {
		dy += 1
	}
	if dx != 0 && dy != 0 {
		dx *= 0.7071
		dy *= 0.7071
	}
	g.gx += dx * speed * dt
	g.gy += dy * speed * dt
	const rad = 15
	g.gx = clamp(g.gx, g.ax+rad, g.ax+g.aw-rad)
	g.gy = clamp(g.gy, g.ay+rad, g.ay+g.ah-rad)

	// --- grab / slam / drop / peek ---
	under := g.cellUnder()
	if g.in.justPressed("j") {
		if under != nil {
			if g.in.shift() {
				g.carry = carried{kind: carryArrow, srcID: under.id}
				g.toastMsg(fmt.Sprintf("grabbed  &%s   (a live pointer — *p re-reads memory)", under.label))
			} else if under.hasValue {
				g.carry = carried{kind: carryCoin, frozen: under.value}
				g.toastMsg(fmt.Sprintf("grabbed copy of %s = %d   (frozen; unrelated to the original now)", under.label, under.value))
			}
		}
	}
	if g.in.justPressed("q") {
		g.carry = carried{}
	}
	if g.in.justPressed("l") && g.carry.kind == carryArrow {
		if src := r.cell(g.carry.srcID); src != nil {
			src.flash = 0.5
			g.toastMsg(fmt.Sprintf("*p  ==  %d   (dereference: read the live value at the address)", src.value))
		}
	}
	// K runs the room's action on the cell underfoot. Some rooms need a carried
	// item (slam a coin/arrow); others are "call this method" buttons with empty
	// hands — each room's onSlam decides.
	if g.in.justPressed("k") && under != nil && r.onSlam != nil {
		r.onSlam(g, r, under)
	}

	// --- room logic ---
	if r.update != nil {
		r.update(g, r, dt)
	}

	// --- effects ---
	g.updateGhosts(dt)
	g.updateShards(dt)
	for _, c := range r.cells {
		if c.flash > 0 {
			c.flash -= dt
		}
	}
	if g.toastT > 0 {
		g.toastT -= dt
	}
	if g.flash > 0 {
		g.flash -= dt
	}

	// --- win celebration: fire once on the false->true transition ---
	nowWon := r.won != nil && r.won(g, r)
	if nowWon && !g.lastWon {
		g.flash = 1.2
		g.toastMsg("✓ SOLVED — " + r.want + "   ·   press N for the next room")
	}
	g.lastWon = nowWon
}

func (g *game) cellUnder() *cell {
	for _, c := range g.room().cells {
		if c.contains(g.gx, g.gy) {
			return c
		}
	}
	return nil
}

func (g *game) toastMsg(s string) {
	g.toast = s
	g.toastT = 3.2
}

// nilPanic shatters the gopher and respawns it at the room entrance.
func (g *game) nilPanic(msg string) {
	for i := 0; i < 14; i++ {
		ang := float64(i) / 14 * 6.2831853
		g.shards = append(g.shards, &shard{
			x: g.gx, y: g.gy,
			vx: cos(ang) * 160, vy: sin(ang) * 160,
			life: 0.7,
		})
	}
	g.gx, g.gy = g.spawnX, g.spawnY
	g.carry = carried{}
	g.toastMsg("PANIC: " + msg + "  — respawned at the entrance")
}

// spawnGhost animates a copy drifting into a stack slot, being bumped, and
// evaporating — the visual proof that a value copy never touched the original.
func (g *game) spawnGhost(from *cell, slot *cell, bumpedTo int, label string) {
	gh := &ghost{
		x: from.cx(), y: from.cy(),
		tx: slot.cx(), ty: slot.cy(),
		num: from.value, label: label, alpha: 0.5,
	}
	// stash the post-bump value on the ghost via num after phase 1
	gh.phase = 0
	gh.t = 0
	gh.bumpTo = bumpedTo
	g.ghosts = append(g.ghosts, gh)
}

func (g *game) updateGhosts(dt float64) {
	keep := g.ghosts[:0]
	for _, gh := range g.ghosts {
		gh.t += dt
		switch gh.phase {
		case 0: // travel in
			gh.x = lerp(gh.x, gh.tx, dt*8)
			gh.y = lerp(gh.y, gh.ty, dt*8)
			if gh.t > 0.45 {
				gh.phase, gh.t = 1, 0
			}
		case 1: // bump
			gh.num = gh.bumpTo
			if gh.t > 0.5 {
				gh.phase, gh.t = 2, 0
			}
		case 2: // fade
			gh.alpha = 0.5 * (1 - gh.t/0.6)
			if gh.t > 0.6 {
				continue // drop
			}
		}
		keep = append(keep, gh)
	}
	g.ghosts = keep
}

func (g *game) updateShards(dt float64) {
	keep := g.shards[:0]
	for _, s := range g.shards {
		s.x += s.vx * dt
		s.y += s.vy * dt
		s.vy += 380 * dt
		s.life -= dt
		if s.life > 0 {
			keep = append(keep, s)
		}
	}
	g.shards = keep
}

// ---- pill handling (called from JS) ----------------------------------------

func (g *game) setPill(idx int) {
	r := g.room()
	if idx < 0 || idx >= len(r.pills) {
		return
	}
	r.pillIdx = idx
	if r.setpil != nil {
		r.setpil(g, r, idx)
	}
	g.panelKey = "" // force rebuild
}

// ---- ghost extra field -----------------------------------------------------

// (kept on the ghost type)
