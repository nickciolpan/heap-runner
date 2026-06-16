//go:build js && wasm

package main

import "fmt"

const (
	fontBig   = "bold 30px ui-monospace, SFMono-Regular, Menlo, monospace"
	fontMid   = "600 15px ui-monospace, Menlo, monospace"
	fontSmall = "13px ui-monospace, Menlo, monospace"
	fontTiny  = "11px ui-monospace, Menlo, monospace"
)

func (g *game) draw() {
	cv := g.cv
	cv.clear()

	// faint grid in the play area
	for x := g.ax; x < g.ax+g.aw; x += 40 {
		cv.line(x, g.ay, x, g.ay+g.ah, colGrid, 1)
	}
	for y := g.ay; y < g.ay+g.ah; y += 40 {
		cv.line(g.ax, y, g.ax+g.aw, y, colGrid, 1)
	}

	r := g.room()
	for _, c := range r.cells {
		g.drawCell(c)
	}
	g.drawGhosts()
	if r.draw != nil {
		r.draw(g, r)
	}
	g.drawCarryTether()
	g.drawGopher()
	g.drawShards()

	g.drawHUD()
	g.drawToast()
	if g.flash > 0 {
		a := g.flash / 1.2
		if a > 0.5 {
			a = 0.5
		}
		cv.alpha(a * 0.5)
		cv.roundRect(g.ax, g.ay, g.aw, g.ah, 10, "", colGreen, 6)
		cv.alpha(1)
	}

	g.syncPanel()
}

func (g *game) drawCell(c *cell) {
	cv := g.cv
	edge := colCellEdge
	fill := colCell
	switch c.kind {
	case kindTarget:
		edge = colTarget
	case kindCounter:
		edge = colRace
	case kindStruct:
		edge = colTarget
	case kindSlot:
		// dashed faint stack-frame slot
		cv.alpha(0.6)
		cv.roundRect(c.x, c.y, c.w, c.h, 8, "#12161c", "#2b3440", 1.5)
		cv.alpha(1)
		cv.text(c.label, c.x+8, c.y+12, fontTiny, colDim, "left")
		return
	case kindNil:
		g.drawNilCell(c)
		return
	}
	if c.flash > 0 {
		fill = "#1d3326"
		edge = colGreen
	}
	cv.roundRect(c.x, c.y, c.w, c.h, 8, fill, edge, 2)
	cv.text(c.label, c.x+10, c.y+13, fontSmall, colDim, "left")

	if c.kind == kindCounter && c.tear > 0 {
		g.drawTornNumber(c)
	} else if c.hasValue {
		cv.text(fmt.Sprintf("%d", c.value), c.cx(), c.cy()+6, fontBig, colText, "center")
	}
	if c.note != "" {
		cv.text(c.note, c.cx(), c.y+c.h+12, fontTiny, colDim, "center")
	}
}

func (g *game) drawNilCell(c *cell) {
	cv := g.cv
	cv.roundRect(c.x, c.y, c.w, c.h, 8, "#1a1012", colNil, 2)
	// crack lines
	cv.line(c.x+c.w*0.5, c.y, c.x+c.w*0.35, c.cy(), colNil, 1.5)
	cv.line(c.x+c.w*0.35, c.cy(), c.x+c.w*0.6, c.y+c.h, colNil, 1.5)
	cv.text(c.label, c.x+10, c.y+13, fontSmall, colNil, "left")
	cv.text("nil", c.cx(), c.cy()+6, fontMid, colNil, "center")
	if c.note != "" {
		cv.text(c.note, c.cx(), c.y+c.h+12, fontTiny, colDim, "center")
	}
}

func (g *game) drawTornNumber(c *cell) {
	cv := g.cv
	// two flickering half-glyphs offset apart, strobing red
	s := c.tear
	cv.alpha(0.85)
	cv.text(fmt.Sprintf("%d", c.value), c.cx()-3*s, c.cy()+6-2*s, fontBig, colRace, "center")
	cv.text(fmt.Sprintf("%d", c.value), c.cx()+3*s, c.cy()+6+2*s, fontBig, "#ff9d9d", "center")
	cv.alpha(1)
}

func (g *game) drawGhosts() {
	cv := g.cv
	for _, gh := range g.ghosts {
		cv.alpha(gh.alpha)
		cv.disc(gh.x, gh.y, 22, "#2a2f3a", colGhost, 1.5)
		cv.text(fmt.Sprintf("%d", gh.num), gh.x, gh.y+5, fontMid, colGhost, "center")
		cv.alpha(1)
		if gh.label != "" {
			cv.alpha(gh.alpha)
			cv.text(gh.label, gh.x, gh.y-30, fontTiny, colGhost, "center")
			cv.alpha(1)
		}
	}
}

func (g *game) drawCarryTether() {
	if g.carry.kind != carryArrow {
		return
	}
	src := g.room().cell(g.carry.srcID)
	if src == nil {
		return
	}
	cv := g.cv
	cv.dashedLine(src.cx(), src.cy(), g.gx, g.gy-22, colArrow, 1.5)
	cv.text(fmt.Sprintf("&%s → live=%d", src.label, src.value), (src.cx()+g.gx)/2, (src.cy()+g.gy)/2-10, fontTiny, colArrow, "center")
}

func (g *game) drawGopher() {
	cv := g.cv
	// body
	cv.disc(g.gx, g.gy, 15, colCyan, "#0d1117", 2)
	cv.disc(g.gx-5, g.gy-3, 2.5, "#0d1117", "", 0)
	cv.disc(g.gx+5, g.gy-3, 2.5, "#0d1117", "", 0)
	// carried item above head
	switch g.carry.kind {
	case carryCoin:
		cv.disc(g.gx, g.gy-30, 13, colCoin, colCoinIce, 2.5)
		cv.text(fmt.Sprintf("%d", g.carry.frozen), g.gx, g.gy-27, fontSmall, "#0d1117", "center")
		cv.text("❄", g.gx+11, g.gy-38, fontTiny, colCoinIce, "center")
	case carryArrow:
		cv.arrow(g.gx-12, g.gy-34, g.gx+12, g.gy-26, colArrow, 3)
	case carryLock:
		cv.roundRect(g.gx-9, g.gy-32, 18, 13, 3, colGold, "#0d1117", 1.5)
		cv.disc(g.gx, g.gy-32, 6, "", colGold, 2.5)
	}
}

func (g *game) drawShards() {
	cv := g.cv
	for _, s := range g.shards {
		cv.alpha(clamp(s.life/0.7, 0, 1))
		cv.rect(s.x, s.y, 5, 5, colCyan)
		cv.alpha(1)
	}
}

func (g *game) drawHUD() {
	cv := g.cv
	// top bar
	cv.rect(0, 0, canvasW, hudTop, colGrid)
	r := g.room()
	n, total := g.roomIndexInLevel()
	cv.text(fmt.Sprintf("LEVEL %d  ·  ROOM %d/%d  ·  %s", r.level, n, total, r.name), 16, 24, fontMid, colCyan, "left")
	cv.text(r.lesson, 16, 50, fontSmall, colDim, "left")

	// carried-status chip, right aligned
	chip := "READY"
	chipCol := colDim
	switch g.carry.kind {
	case carryCoin:
		chip = fmt.Sprintf("CARRYING COIN(%d, frozen)", g.carry.frozen)
		chipCol = colCoin
	case carryArrow:
		if src := r.cell(g.carry.srcID); src != nil {
			chip = fmt.Sprintf("CARRYING &%s (live=%d)", src.label, src.value)
		}
		chipCol = colArrow
	case carryLock:
		chip = "CARRYING MUTEX 🔒"
		chipCol = colGold
	}
	cv.text(chip, canvasW-16, 24, fontSmall, chipCol, "right")

	// bottom hint bar
	cv.rect(0, canvasH-hudBot, canvasW, hudBot, colGrid)
	hint := r.hint
	if hint == "" {
		hint = "WASD move · J grab copy · Shift+J grab pointer · K slam · L deref · Q drop · R reset · N next"
	}
	cv.text(hint, 16, canvasH-hudBot/2, fontTiny, colDim, "left")
}

func (g *game) drawToast() {
	if g.toastT <= 0 || g.toast == "" {
		return
	}
	cv := g.cv
	a := clamp(g.toastT/0.6, 0, 1)
	cv.alpha(a)
	y := g.ay + g.ah - 26
	cv.roundRect(g.ax+8, y-16, g.aw-16, 30, 8, "#0b2030", colCyan, 1)
	cv.text(g.toast, canvasW/2, y, fontSmall, colText, "center")
	cv.alpha(1)
}
