//go:build js && wasm

package main

import "fmt"

// cellAt is the standard memory-cell constructor used across the levels.
func cellAt(id int, label string, x, y float64, value int, kind cellKind) *cell {
	return &cell{id: id, label: label, x: x, y: y, w: 120, h: 84, value: value, hasValue: true, kind: kind}
}

func level1Rooms() []*room {
	return []*room{
		roomCopy(),
		roomStale(),
		roomMutate(),
		roomNil(),
		roomReceiver(),
	}
}

// ROOM 1 — COPY A VALUE: meet the grab/slam verbs. A coin carries a number.
func roomCopy() *room {
	a := cellAt(1, "a", 150, 270, 7, kindPlain)
	a.note = "press J here to copy"
	b := cellAt(2, "b", 460, 270, 0, kindTarget)
	b.note = "press K here to write"
	r := &room{
		level: 1, name: "COPY A VALUE",
		lesson: "A value is just a number. Carry a copy and write it.",
		want:   "b == 7",
		cells:  []*cell{a, b},
		hint:   "Walk onto a · J to grab a COPY · walk to b · K to write it · goal: make b == 7",
	}
	r.code = func(r *room) string {
		return "a := 7\n" +
			"b := 0\n\n" +
			"b = a   // copy a's value into b\n\n" +
			"// want: b == 7"
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != b.id {
			return
		}
		switch g.carry.kind {
		case carryCoin:
			b.value = g.carry.frozen
		case carryArrow:
			if s := r.cell(g.carry.srcID); s != nil {
				b.value = s.value
			}
		default:
			return
		}
		b.flash = 0.5
		g.carry = carried{}
	}
	r.won = func(g *game, r *room) bool { return b.value == a.value }
	return r
}

// ROOM 2 — STALE SNAPSHOT SPRINT (the aha): the source ticks upward. A frozen
// copy goes stale; only a live pointer keeps up.
func roomStale() *room {
	price := cellAt(1, "price", 150, 270, 7, kindPlain)
	price.note = "ticks up over time"
	invoice := cellAt(2, "invoice", 460, 270, 0, kindTarget)
	invoice.note = "must equal the LIVE price"
	tick := 0.0
	delivered := false // stop the tick after a successful live delivery

	r := &room{
		level: 1, name: "STALE SNAPSHOT SPRINT",
		lesson: "A copy freezes the instant you take it. A pointer re-reads live memory.",
		want:   "invoice == price",
		cells:  []*cell{price, invoice},
		hint:   "price keeps ticking! A frozen COPY (J) arrives stale. Grab a live POINTER with Shift+J, then K.",
	}
	r.enter = func(g *game, r *room) { price.value = 7; invoice.value = 0; tick = 0; delivered = false }
	r.update = func(g *game, r *room, dt float64) {
		if delivered {
			return
		}
		tick += dt
		if tick >= 1.1 {
			tick = 0
			price.value++
			price.flash = 0.3
		}
	}
	r.code = func(r *room) string {
		return "price := 7            // the world keeps changing this\n\n" +
			"snapshot := price     // J: a COPY — frozen forever\n" +
			"deliver(snapshot)     // ... and already out of date\n\n" +
			"deliver(&price)       // Shift+J: a POINTER — reads price live\n\n" +
			"// want: invoice == price"
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != invoice.id {
			return
		}
		switch g.carry.kind {
		case carryCoin:
			invoice.value = g.carry.frozen
			invoice.flash = 0.5
			g.carry = carried{}
			g.toastMsg("STALE COPY: you wrote a frozen snapshot; price has already moved on.")
		case carryArrow:
			if s := r.cell(g.carry.srcID); s != nil && s.id == price.id {
				invoice.value = price.value // dereference: read live, now
				invoice.flash = 0.5
				delivered = true
				g.toastMsg("Delivered the LIVE value through the pointer — locked in.")
			}
		}
	}
	r.won = func(g *game, r *room) bool { return invoice.value == price.value }
	return r
}

// ROOM 3 — MUTATE IN PLACE: pass by value (a copy that evaporates) vs pass by
// pointer (mutate the caller's variable). Driven by the code pill.
func roomMutate() *room {
	slot := &cell{id: 9, label: "stack frame: n", x: 150, y: 110, w: 200, h: 70, kind: kindSlot}
	x := cellAt(1, "x", 250, 290, 10, kindTarget)
	x.note = "press K here to run main()"
	pointer := true

	r := &room{
		level: 1, name: "MUTATE IN PLACE",
		lesson: "Passing an int copies it. Passing *int lets the func change your variable.",
		want:    "x == 11",
		cells:   []*cell{slot, x},
		pills:   []string{"bumpVal(x)", "bumpPtr(&x)"},
		pillIdx: 1,
		hint:    "Pick which call main() makes (the pill), then press K on x to run it. Only the pointer call moves x.",
	}
	r.setpil = func(g *game, r *room, idx int) { pointer = idx == 1 }
	r.enter = func(g *game, r *room) { x.value = 10; pointer = r.pillIdx == 1 }
	r.code = func(r *room) string {
		return "func bumpVal(n int)  { n++ }   // bumps a COPY — caller untouched\n" +
			"func bumpPtr(n *int) { *n++ }  // bumps through the ADDRESS\n\n" +
			"x := 10\n" +
			"«PILL»          // bumpVal(x)  ⇄  bumpPtr(&x)\n\n" +
			"// want: x == 11"
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != x.id {
			return
		}
		x.value = 10 // re-run main() from the initial state
		if pointer {
			x.value++ // *n++ writes through the address into the real x
			x.flash = 0.5
			g.toastMsg("bumpPtr(&x): *n++ changed the caller's x in place → 11")
		} else {
			g.spawnGhost(x, slot, x.value+1, "n (copy)")
			g.toastMsg("bumpVal(x): the COPY was bumped to 11, then evaporated — x stayed 10")
		}
	}
	r.won = func(g *game, r *room) bool { return x.value == 11 }
	return r
}

// ROOM 4 — NIL TRAP: a nil *int. Writing through it panics. Point it at real
// memory first (grab &x); the pill adds a defensive nil-check.
func roomNil() *room {
	x := cellAt(1, "x", 150, 270, 5, kindPlain)
	x.note = "real memory · Shift+J for &x"
	p := &cell{id: 2, label: "p  *int", x: 460, y: 270, w: 120, h: 84, kind: kindNil}
	p.note = "nil — points at nothing"
	guard := false

	r := &room{
		level: 1, name: "NIL TRAP",
		lesson: "A nil pointer points at nothing. Dereferencing it panics.",
		want:    "p != nil  &&  *p == 5",
		cells:   []*cell{x, p},
		pills:   []string{"(no nil-check)", "if p == nil { return }"},
		pillIdx: 0,
		hint:    "Don't write through nil p (it panics!). Grab &x with Shift+J, K onto p to point it at real memory.",
	}
	r.setpil = func(g *game, r *room, idx int) { guard = idx == 1 }
	r.enter = func(g *game, r *room) {
		x.value = 5
		p.kind = kindNil
		p.hasValue = false
		p.value = 0
		p.note = "nil — points at nothing"
		guard = r.pillIdx == 1
	}
	r.code = func(r *room) string {
		return "var p *int        // nil: points at nothing\n" +
			"x := 5\n\n" +
			"«PILL»            // optional defensive guard\n" +
			"p = &x            // point p at real memory (Shift+J, then K on p)\n" +
			"fmt.Println(*p)   // now safe to dereference\n\n" +
			"// want: p != nil  &&  *p == 5"
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != p.id {
			return
		}
		if p.kind == kindNil { // still nil
			switch g.carry.kind {
			case carryArrow:
				if s := r.cell(g.carry.srcID); s != nil && s.id == x.id {
					p.kind = kindPlain
					p.hasValue = true
					p.value = x.value
					p.label = "p → &x"
					p.note = "non-nil: aliases x"
					g.toastMsg("p = &x — p now holds the address of real memory. *p is safe.")
				}
			case carryCoin:
				if guard {
					g.toastMsg("if p == nil { return } — the guard saved you, but nothing was written.")
				} else {
					g.nilPanic("nil pointer dereference (wrote through a nil *int)")
				}
			default:
				if guard {
					g.toastMsg("if p == nil { return } — guard avoided the panic; p is still nil.")
				} else {
					g.nilPanic("nil pointer dereference (read *p while p == nil)")
				}
			}
			return
		}
		// p is now non-nil: a coin writes through it to x as well.
		if g.carry.kind == carryCoin {
			p.value = g.carry.frozen
			x.value = g.carry.frozen
			p.flash, x.flash = 0.5, 0.5
			g.carry = carried{}
		}
	}
	r.won = func(g *game, r *room) bool { return p.hasValue && p.value == x.value }
	return r
}

// ROOM 5 — VALUE vs POINTER RECEIVER: the same method either mutates a copy that
// evaporates, or the real struct. The pill picks the receiver.
func roomReceiver() *room {
	slot := &cell{id: 9, label: "stack frame: c (copy)", x: 150, y: 110, w: 220, h: 70, kind: kindSlot}
	c := cellAt(1, "c", 220, 290, 0, kindStruct)
	c.label = "c  Counter{n:0}"
	inc := cellAt(2, "Inc()", 470, 290, 0, kindPlain)
	inc.hasValue = false
	inc.note = "press K to call Inc()"
	ptrRecv := true

	r := &room{
		level: 1, name: "VALUE vs POINTER RECEIVER",
		lesson: "A value receiver mutates a copy. A pointer receiver mutates the real struct.",
		want:    "c.n == 1",
		cells:   []*cell{slot, c, inc},
		pills:   []string{"func (c Counter) Inc()", "func (c *Counter) Inc()"},
		pillIdx: 1,
		hint:    "Pick the receiver (the pill), then press K on Inc(). Only the *Counter receiver moves c.n.",
	}
	r.setpil = func(g *game, r *room, idx int) { ptrRecv = idx == 1 }
	r.enter = func(g *game, r *room) { c.value = 0; ptrRecv = r.pillIdx == 1 }
	r.code = func(r *room) string {
		return "type Counter struct{ n int }\n\n" +
			"«PILL» { c.n++ }   // value receiver ⇄ pointer receiver\n\n" +
			"c := Counter{}\n" +
			"c.Inc()            // press K on the Inc() button\n\n" +
			"// want: c.n == 1"
	}
	r.draw = func(g *game, r *room) {
		// keep the struct label showing the live n
		c.label = fmt.Sprintf("c  Counter{n:%d}", c.value)
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != inc.id {
			return
		}
		c.value = 0 // re-run from a fresh Counter{}
		if ptrRecv {
			c.value++ // pointer receiver mutates the real struct
			c.flash = 0.5
			g.toastMsg("(c *Counter) Inc(): mutated the real struct → n = 1")
		} else {
			g.spawnGhost(c, slot, 1, "c (copy)")
			g.toastMsg("(c Counter) Inc(): bumped a COPY that evaporated — n stayed 0")
		}
	}
	r.won = func(g *game, r *room) bool { return c.value == 1 }
	return r
}
