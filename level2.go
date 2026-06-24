//go:build js && wasm

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

var hues = []string{"#56d4dd", "#ffb454", "#a371f7", "#3fb950", "#ff7b9c", "#7fb2ff", "#e3b341", "#ff5c5c"}

func level2Rooms() []*room {
	return []*room{
		roomSpawn(),
		roomHandshake(),
		roomBuffered(),
		roomRace(),
		roomWaitGroup(),
		roomSelect(),
	}
}

// ---- shared concurrency-room draw helpers ----------------------------------

func (g *game) drawWorkerDot(x, y float64, hue, label string, parked bool) {
	cv := g.cv
	cv.disc(x, y, 13, hue, "#0d1117", 2)
	cv.disc(x-4, y-2, 2, "#0d1117", "", 0)
	cv.disc(x+4, y-2, 2, "#0d1117", "", 0)
	if label != "" {
		cv.text(label, x, y+25, fontTiny, colDim, "center")
	}
	if parked {
		cv.text("z z z", x+16, y-16, fontTiny, colDim, "left")
	}
}

// drawPipe renders a channel. capN<=1 draws a thin unbuffered tube; capN>1 draws
// fat buffered slots, fillN of them filled.
func (g *game) drawPipe(x, y, w, h float64, capN, fillN int, label string) {
	cv := g.cv
	if capN <= 1 {
		cv.roundRect(x, y, w, h, h/2, "#0c1b1a", colPipe, 2)
	} else {
		slotw := w / float64(capN)
		cv.roundRect(x, y, w, h, 8, "#0c1b1a", colPipe, 2)
		for i := 0; i < capN; i++ {
			f := "#0c1b1a"
			if i < fillN {
				f = colPipe
			}
			cv.roundRect(x+float64(i)*slotw+3, y+3, slotw-6, h-6, 4, f, "#1f3b39", 1)
		}
	}
	if label != "" {
		cv.text(label, x+w/2, y+h+12, fontTiny, colDim, "center")
	}
}

func (g *game) drawKlaxon(line string) {
	cv := g.cv
	pulse := 0.35 + 0.15*sin(g.lastTS/120)
	cv.alpha(pulse)
	cv.rect(0, hudTop, canvasW, canvasH-hudTop-hudBot, colNil)
	cv.alpha(1)
	cv.text("⚠ DEADLOCK", canvasW/2, g.ay+g.ah/2-18, "bold 30px ui-monospace, monospace", "#ffffff", "center")
	cv.text("all goroutines are asleep — no one can make progress", canvasW/2, g.ay+g.ah/2+12, fontSmall, "#ffe0e0", "center")
	cv.text(line, canvasW/2, g.ay+g.ah/2+36, fontTiny, "#ffd0d0", "center")
}

// ---- ROOM 1 — SPAWN --------------------------------------------------------

func roomSpawn() *room {
	var mu sync.Mutex
	var stop chan struct{}
	cycles := map[int]int{}
	anim := 0.0
	ns := []int{1, 2, 4, 8}
	n := 4

	r := &room{
		level: 2, name: "SPAWN GOROUTINES",
		lesson:  "go worker() launches a real, concurrent goroutine.",
		want:    "≥ 4 goroutines running at once",
		pills:   []string{"for i<1 { go worker() }", "for i<2", "for i<4", "for i<8"},
		pillIdx: 2,
		hint:    "Set N with the pill — N real goroutines spawn and each runs its own loop simultaneously. Reach 4+.",
	}
	start := func() {
		if stop != nil {
			close(stop)
		}
		stop = make(chan struct{})
		st := stop
		mu.Lock()
		cycles = map[int]int{}
		mu.Unlock()
		for i := 0; i < n; i++ {
			id := i
			go func() {
				for {
					select {
					case <-st:
						return
					default:
					}
					time.Sleep(time.Duration(280+(id*53)%240) * time.Millisecond)
					mu.Lock()
					cycles[id]++
					mu.Unlock()
				}
			}()
		}
	}
	r.enter = func(g *game, r *room) { n = ns[r.pillIdx]; start() }
	r.setpil = func(g *game, r *room, idx int) { n = ns[idx]; start() }
	r.leave = func(g *game, r *room) {
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	r.update = func(g *game, r *room, dt float64) { anim += dt }
	r.code = func(r *room) string {
		return "func worker(id int) {\n" +
			"	for { work(id) }   // its own loop, running concurrently\n" +
			"}\n\n" +
			"«PILL» {   // N\n" +
			"	go worker(i)       // 'go' = start a new goroutine\n" +
			"}\n\n" +
			"// want: N goroutines all running at the same time"
	}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		nn := n
		cyc := make([]int, nn)
		for i := 0; i < nn; i++ {
			cyc[i] = cycles[i]
		}
		mu.Unlock()
		cols := 4
		for i := 0; i < nn; i++ {
			col := i % cols
			row := i / cols
			x := g.ax + 120 + float64(col)*140
			y := g.ay + 150 + float64(row)*170 + 10*sin(anim*3+float64(i))
			g.drawWorkerDot(x, y, hues[i%len(hues)], fmt.Sprintf("g%d  (%d cycles)", i, cyc[i]), false)
		}
		g.cv.text(fmt.Sprintf("%d goroutines spawned with `go`", nn), canvasW/2, g.ay+30, fontMid, colCyan, "center")
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		if n < 4 {
			return false
		}
		for i := 0; i < n; i++ {
			if cycles[i] < 1 {
				return false
			}
		}
		return true
	}
	return r
}

// ---- ROOM 2 — UNBUFFERED HANDSHAKE -----------------------------------------

func roomHandshake() *room {
	var mu sync.Mutex
	var stop, consStop chan struct{}
	ch := make(chan int)
	parked := false
	sent := 0
	received := 0
	consumerOn := true
	jobID := 0

	pipe := &cell{id: 1, label: "jobs", x: 300, y: 280, w: 130, h: 44, kind: kindPlain}
	pipe.hasValue = false
	pipe.note = "make(chan int) — unbuffered"

	r := &room{
		level: 2, name: "UNBUFFERED HANDSHAKE",
		lesson:  "An unbuffered send blocks until a receiver is ready — a rendezvous.",
		want:    "3 jobs delivered (each a send⇄recv handshake)",
		cells:   []*cell{pipe},
		pills:   []string{"go consumer() (receiver ON)", "// no consumer (receiver OFF)"},
		pillIdx: 0,
		hint:    "Stand on the jobs pipe, press K to SEND. With no receiver your send PARKS forever — toggle the pill!",
	}
	startConsumer := func() {
		if consStop != nil {
			close(consStop)
		}
		consStop = make(chan struct{})
		if !consumerOn {
			return
		}
		cs := consStop
		go func() {
			for {
				select {
				case <-ch:
					time.Sleep(350 * time.Millisecond)
					mu.Lock()
					received++
					mu.Unlock()
				case <-cs:
					return
				case <-stop:
					return
				}
			}
		}()
	}
	r.enter = func(g *game, r *room) {
		stop = make(chan struct{})
		ch = make(chan int)
		parked, sent, received, jobID = false, 0, 0, 0
		consumerOn = r.pillIdx == 0
		startConsumer()
	}
	r.setpil = func(g *game, r *room, idx int) {
		consumerOn = idx == 0
		startConsumer()
	}
	r.leave = func(g *game, r *room) {
		if stop != nil {
			close(stop)
			stop = nil
		}
		if consStop != nil {
			close(consStop)
			consStop = nil
		}
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != pipe.id {
			return
		}
		mu.Lock()
		if parked {
			mu.Unlock()
			return
		}
		parked = true
		jobID++
		id := jobID
		st := stop
		mu.Unlock()
		go func() {
			select {
			case ch <- id: // blocks until a receiver takes it (rendezvous)
				mu.Lock()
				sent++
				parked = false
				mu.Unlock()
			case <-st:
				mu.Lock()
				parked = false
				mu.Unlock()
			}
		}()
	}
	r.code = func(r *room) string {
		return "ch := make(chan int)   // unbuffered\n\n" +
			"«PILL»\n\n" +
			"ch <- job   // SEND — blocks here until someone receives\n" +
			"job := <-ch // RECEIVE — the rendezvous completes together\n\n" +
			"// want: jobs flow only when sender AND receiver meet"
	}
	r.update = func(g *game, r *room, dt float64) {}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		pk, s, rc, on := parked, sent, received, consumerOn
		mu.Unlock()
		g.drawPipe(pipe.x, pipe.y, pipe.w, pipe.h, 1, 0, "make(chan int)")
		// consumer gopher to the right
		if on {
			g.drawWorkerDot(pipe.x+pipe.w+90, pipe.cy(), hues[3], "consumer", false)
		} else {
			g.cv.text("(no consumer)", pipe.x+pipe.w+90, pipe.cy(), fontTiny, colNil, "center")
		}
		g.cv.text(fmt.Sprintf("sent %d   ·   received %d", s, rc), canvasW/2, g.ay+30, fontMid, colCyan, "center")
		if pk {
			g.cv.text("your send is PARKED — blocked until a receiver arrives", canvasW/2, g.ay+56, fontSmall, colArrow, "center")
		}
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		return sent >= 3
	}
	return r
}

// ---- ROOM 3 — BUFFERED CHANNEL ---------------------------------------------

func roomBuffered() *room {
	var mu sync.Mutex
	var stop chan struct{}
	ch := make(chan int)
	capN := 4
	high := 0 // high-water mark of buffer fill
	parked := false
	jobID := 0

	pipe := &cell{id: 1, label: "jobs", x: 250, y: 280, w: 230, h: 50, kind: kindPlain}
	pipe.hasValue = false

	r := &room{
		level: 2, name: "BUFFERED CHANNEL",
		lesson:  "A buffered send blocks only when the buffer is full.",
		want:    "fill the buffer: 4 sends without a receiver",
		cells:   []*cell{pipe},
		pills:   []string{"make(chan int)  (cap 0)", "make(chan int, 4)"},
		pillIdx: 1,
		hint:    "No consumer here. Press K to send. cap-0 parks on the 1st send; cap-4 takes 4 before it parks.",
	}
	rebuild := func() {
		if stop != nil {
			close(stop)
		}
		stop = make(chan struct{})
		if capN <= 0 {
			ch = make(chan int)
		} else {
			ch = make(chan int, capN)
		}
		mu.Lock()
		high = 0
		parked = false
		jobID = 0
		mu.Unlock()
	}
	r.enter = func(g *game, r *room) {
		if r.pillIdx == 0 {
			capN = 0
		} else {
			capN = 4
		}
		rebuild()
	}
	r.setpil = func(g *game, r *room, idx int) {
		if idx == 0 {
			capN = 0
		} else {
			capN = 4
		}
		rebuild()
	}
	r.leave = func(g *game, r *room) {
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != pipe.id {
			return
		}
		mu.Lock()
		if parked {
			mu.Unlock()
			return
		}
		jobID++
		id := jobID
		st := stop
		mu.Unlock()
		// Try a non-blocking send first so a buffered slot fills instantly.
		select {
		case ch <- id:
			mu.Lock()
			if len(ch) > high {
				high = len(ch)
			}
			mu.Unlock()
			return
		default:
		}
		// Buffer full (or unbuffered with no receiver): this send parks.
		mu.Lock()
		parked = true
		mu.Unlock()
		go func() {
			select {
			case ch <- id:
				mu.Lock()
				if len(ch) > high {
					high = len(ch)
				}
				parked = false
				mu.Unlock()
			case <-st:
				mu.Lock()
				parked = false
				mu.Unlock()
			}
		}()
	}
	r.code = func(r *room) string {
		return "«PILL»\n\n" +
			"ch <- job   // returns immediately while a slot is free;\n" +
			"            // blocks only when the buffer is FULL\n\n" +
			"// want: 4 sends succeed before the channel parks you"
	}
	r.update = func(g *game, r *room, dt float64) {}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		fill := len(ch)
		hi, pk, cn := high, parked, capN
		mu.Unlock()
		shownCap := cn
		if shownCap < 1 {
			shownCap = 1
		}
		g.drawPipe(pipe.x, pipe.y, pipe.w, pipe.h, shownCap, fill, fmt.Sprintf("len=%d  cap=%d", fill, cn))
		g.cv.text(fmt.Sprintf("buffer high-water: %d / 4", hi), canvasW/2, g.ay+30, fontMid, colCyan, "center")
		if pk {
			g.cv.text("PARKED — the buffer is full (or cap 0), so this send blocks", canvasW/2, g.ay+56, fontSmall, colArrow, "center")
		}
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		return high >= 4
	}
	return r
}

// ---- ROOM 4 — THE RACE (centerpiece) ---------------------------------------

func roomRace() *room {
	var mu sync.Mutex   // guards render-visible fields
	var stop chan struct{}
	const target = 40
	mode := 2
	running := false
	hasRun := false

	counter := &cell{id: 1, label: "counter (shared)", x: 280, y: 270, w: 150, h: 100, kind: kindCounter}
	counter.value = 0
	lockCell := &cell{id: 2, label: "sync.Mutex", x: 520, y: 290, w: 120, h: 60, kind: kindPlain}
	lockCell.hasValue = false
	lockCell.note = "the lock"

	r := &room{
		level: 2, name: "THE RACE",
		lesson:  "Unsynchronised read-modify-write loses updates. A Mutex must guard the WHOLE thing.",
		want:    "counter == 40 (only the full lock gets there)",
		cells:   []*cell{counter, lockCell},
		pills:   []string{"no lock", "lock WRITE only", "lock FULL read-modify-write"},
		pillIdx: 0,
		hint:    "Press K on the counter to launch 4 workers ×10. no-lock & write-only lose updates; only the FULL lock hits 40.",
	}
	r.enter = func(g *game, r *room) {
		mode = r.pillIdx
		mu.Lock()
		stop = make(chan struct{})
		counter.value = 0
		counter.tear = 0
		running = false
		hasRun = false
		mu.Unlock()
	}
	r.setpil = func(g *game, r *room, idx int) {
		mode = idx
		mu.Lock()
		// cancel any in-flight run so it stops scribbling the counter, then reset
		if stop != nil {
			close(stop)
			stop = make(chan struct{})
		}
		running = false
		counter.value = 0
		counter.tear = 0
		hasRun = false
		mu.Unlock()
	}
	r.leave = func(g *game, r *room) {
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	runRace := func() {
		mu.Lock()
		if running {
			mu.Unlock()
			return
		}
		running = true
		hasRun = true
		counter.value = 0
		counter.tear = 0
		m := mode
		st := stop
		mu.Unlock()

		shared := 0          // the genuinely contended variable
		cp := &shared        // a *int the workers race on
		var clk sync.Mutex   // the in-game sync.Mutex the pill toggles
		var wg sync.WaitGroup
		for w := 0; w < 4; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < target/4; i++ {
					select {
					case <-st:
						return
					default:
					}
					switch m {
					case 0: // DATA RACE: read, yield, write — no lock
						v := *cp
						runtime.Gosched()
						time.Sleep(8 * time.Millisecond)
						*cp = v + 1
					case 1: // lock only the write — STILL races (read is unguarded)
						v := *cp
						runtime.Gosched()
						time.Sleep(8 * time.Millisecond)
						clk.Lock()
						*cp = v + 1
						clk.Unlock()
					case 2: // lock the FULL critical section — correct
						clk.Lock()
						v := *cp
						runtime.Gosched()
						time.Sleep(8 * time.Millisecond)
						*cp = v + 1
						clk.Unlock()
					}
					mu.Lock()
					if st == stop { // ignore writes from a superseded run
						counter.value = *cp
						if m != 2 {
							counter.tear = 1
						}
					}
					mu.Unlock()
				}
			}()
		}
		go func() {
			wg.Wait()
			mu.Lock()
			if st == stop {
				counter.value = *cp
				running = false
				if *cp < target {
					counter.tear = 1
				} else {
					counter.tear = 0
				}
			}
			mu.Unlock()
		}()
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id == counter.id {
			runRace()
			g.toastMsg("launched 4 goroutines, each doing counter++ ten times…")
		}
	}
	r.code = func(r *room) string {
		return "// 4 goroutines each do counter++ ten times. Expected: 40.\n" +
			"for w := 0; w < 4; w++ {\n" +
			"	go func() {\n" +
			"		for i := 0; i < 10; i++ {\n" +
			"			«PILL»\n" +
			"		}\n" +
			"	}()\n" +
			"}\n" +
			"// want: counter == 40"
	}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		val, run, hr := counter.value, running, hasRun
		mu.Unlock()
		// four workers orbiting the counter
		for i := 0; i < 4; i++ {
			ang := g.lastTS/300 + float64(i)*1.5708
			x := counter.cx() + 92*cos(ang)
			y := counter.cy() + 64*sin(ang)
			g.drawWorkerDot(x, y, hues[i%len(hues)], "", false)
		}
		g.cv.text(fmt.Sprintf("EXPECTED  %d", target), g.ax+120, g.ay+30, fontMid, colDim, "center")
		col := colGreen
		if hr && val != target {
			col = colRace
		}
		g.cv.text(fmt.Sprintf("ACTUAL  %d", val), g.ax+120, g.ay+54, fontMid, col, "center")
		if r.pillIdx == 2 {
			g.cv.text("🔒 full lock held during read+write", lockCell.cx(), lockCell.y-14, fontTiny, colGold, "center")
		}
		_ = run
		if hr && !run && val != target {
			g.cv.text(fmt.Sprintf("DATA RACE = UNDEFINED BEHAVIOUR · %d updates lost (a real bug, not a safe shortfall)", target-val),
				canvasW/2, g.ay+g.ah-12, fontTiny, colRace, "center")
		}
		if r.pillIdx == 1 {
			g.cv.text("locking only the write still races: the READ is unguarded", canvasW/2, g.ay+g.ah-30, fontTiny, colArrow, "center")
		}
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		return hasRun && !running && counter.value == target
	}
	return r
}

// ---- ROOM 5 — WORKER POOL + WAITGROUP --------------------------------------

func roomWaitGroup() *room {
	var mu sync.Mutex
	var stop chan struct{}
	const nWorkers = 4
	const nJobs = 12
	remaining := nWorkers
	processed := 0
	gateOpen := false
	doClose := true

	r := &room{
		level: 2, name: "WORKER POOL + WAITGROUP",
		lesson:  "Workers range over a channel; close it so range ends and WaitGroup hits zero.",
		want:    "WaitGroup reaches 0 and the gate opens",
		pills:   []string{"close(jobs) when done", "// forgot to close(jobs)"},
		pillIdx: 0,
		hint:    "4 workers drain 12 jobs. If jobs is never closed, range never ends → WaitGroup sticks → gate stays shut.",
	}
	start := func() {
		if stop != nil {
			close(stop)
		}
		stop = make(chan struct{})
		st := stop
		mu.Lock()
		remaining = nWorkers
		processed = 0
		gateOpen = false
		mu.Unlock()

		// Per-run primitives. A superseded run's goroutines must only ever touch
		// their OWN WaitGroup/channel — otherwise a stale worker's wg.Done()
		// panics the next run's WaitGroup ("negative counter") and a stale feeder
		// sends on a closed channel. The `st == stop` guard then keeps any stale
		// goroutine from writing the new run's display/gate state.
		myJobs := make(chan int, nJobs)
		myWG := &sync.WaitGroup{}
		var once sync.Once
		closeJobs := func() { once.Do(func() { close(myJobs) }) }
		myDoClose := doClose

		for w := 0; w < nWorkers; w++ {
			myWG.Add(1)
			go func() {
				defer func() {
					myWG.Done()
					mu.Lock()
					if st == stop {
						remaining--
					}
					mu.Unlock()
				}()
				for {
					select {
					case _, ok := <-myJobs:
						if !ok {
							return // channel closed and drained: range ends
						}
						time.Sleep(120 * time.Millisecond)
						mu.Lock()
						if st == stop {
							processed++
						}
						mu.Unlock()
					case <-st:
						return
					}
				}
			}()
		}
		// feeder
		go func() {
			for j := 0; j < nJobs; j++ {
				select {
				case myJobs <- j:
				case <-st:
					return
				}
			}
			if myDoClose {
				closeJobs()
			}
		}()
		// coordinator: opens the gate when THIS run's WaitGroup turnstile hits zero
		go func() {
			myWG.Wait()
			mu.Lock()
			if st == stop {
				gateOpen = true
			}
			mu.Unlock()
		}()
		// teardown: release everyone even if jobs was never closed
		go func() {
			<-st
			closeJobs()
		}()
	}
	r.enter = func(g *game, r *room) { doClose = r.pillIdx == 0; start() }
	r.setpil = func(g *game, r *room, idx int) { doClose = idx == 0; start() }
	r.leave = func(g *game, r *room) {
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	r.code = func(r *room) string {
		return "jobs := make(chan int, 12)\n" +
			"var wg sync.WaitGroup\n" +
			"for w := 0; w < 4; w++ {\n" +
			"	wg.Add(1)\n" +
			"	go func() { defer wg.Done(); for j := range jobs { do(j) } }()\n" +
			"}\n" +
			"for j := 0; j < 12; j++ { jobs <- j }\n" +
			"«PILL»\n" +
			"wg.Wait()   // unblocks only when all workers return\n\n" +
			"// want: range ends, wg.Wait() returns, gate opens"
	}
	r.update = func(g *game, r *room, dt float64) {}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		rem, proc, open := remaining, processed, gateOpen
		mu.Unlock()
		cv := g.cv
		// jobs queue
		g.drawPipe(g.ax+60, g.ay+90, 230, 46, 6, clampInt(nJobs-proc, 0, 6), fmt.Sprintf("jobs left: %d", maxInt(nJobs-proc, 0)))
		// workers
		for i := 0; i < nWorkers; i++ {
			x := g.ax + 90 + float64(i)*90
			y := g.ay + 230
			done := i >= rem
			lbl := "working"
			if done {
				lbl = "done ✓"
			}
			g.drawWorkerDot(x, y, hues[i%len(hues)], lbl, false)
		}
		// WaitGroup turnstile
		tx, ty := g.ax+g.aw-180, g.ay+200
		cv.roundRect(tx, ty, 150, 90, 10, "#14202c", colCyan, 2)
		cv.text("WaitGroup", tx+75, ty+20, fontSmall, colDim, "center")
		cv.text(fmt.Sprintf("%d", rem), tx+75, ty+52, fontBig, colCyan, "center")
		gateCol := colNil
		gateMsg := "GATE: shut"
		if open {
			gateCol = colGreen
			gateMsg = "GATE: open ✓"
		}
		cv.text(gateMsg, tx+75, ty+108, fontSmall, gateCol, "center")
		cv.text(fmt.Sprintf("processed %d / %d", proc, nJobs), canvasW/2, g.ay+30, fontMid, colCyan, "center")
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		return gateOpen
	}
	return r
}

// ---- ROOM 6 — SELECT + DEADLOCK --------------------------------------------

func roomSelect() *room {
	var mu sync.Mutex
	var stop, consStop chan struct{}
	var ch chan int
	picksJobs, picksTick := 0, 0
	delivered := 0
	parkedSenders := 0
	consumerOn := true
	jobID := 0
	noProgress := 0.0
	deadlock := false
	wasDeadlocked := false

	pipe := &cell{id: 1, label: "jobs", x: 250, y: 290, w: 130, h: 44, kind: kindPlain}
	pipe.hasValue = false

	r := &room{
		level: 2, name: "SELECT + DEADLOCK",
		lesson:  "select waits on many channels at once (random when several are ready). All-parked = deadlock.",
		want:    "trigger a deadlock, then fix it and deliver jobs",
		cells:   []*cell{pipe},
		pills:   []string{"receiver running", "receiver stopped → DEADLOCK"},
		pillIdx: 0,
		hint:    "Stop the receiver (pill), send a job (K) → it parks → all asleep → DEADLOCK. Restart the receiver to clear it.",
	}
	startConsumer := func() {
		if consStop != nil {
			close(consStop)
			consStop = nil
		}
		if !consumerOn {
			return
		}
		consStop = make(chan struct{})
		cs := consStop
		// a metronome so the consumer's select sometimes has two ready cases
		tick := make(chan struct{})
		go func() {
			for {
				select {
				case <-time.After(450 * time.Millisecond):
					select {
					case tick <- struct{}{}:
					case <-cs:
						return
					case <-stop:
						return
					}
				case <-cs:
					return
				case <-stop:
					return
				}
			}
		}()
		go func() {
			for {
				// real select: when both jobs and tick are ready, Go picks at random
				select {
				case <-ch:
					mu.Lock()
					picksJobs++
					delivered++
					noProgress = 0
					mu.Unlock()
					time.Sleep(150 * time.Millisecond)
				case <-tick:
					mu.Lock()
					picksTick++
					mu.Unlock()
				case <-cs:
					return
				case <-stop:
					return
				}
			}
		}()
	}
	r.enter = func(g *game, r *room) {
		stop = make(chan struct{})
		ch = make(chan int)
		picksJobs, picksTick, delivered, parkedSenders, jobID = 0, 0, 0, 0, 0
		noProgress, deadlock, wasDeadlocked = 0, false, false
		consumerOn = r.pillIdx == 0
		startConsumer()
	}
	r.setpil = func(g *game, r *room, idx int) {
		consumerOn = idx == 0
		startConsumer()
	}
	r.leave = func(g *game, r *room) {
		if consStop != nil {
			close(consStop)
			consStop = nil
		}
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	r.onSlam = func(g *game, r *room, t *cell) {
		if t.id != pipe.id {
			return
		}
		mu.Lock()
		jobID++
		id := jobID
		parkedSenders++
		st := stop
		mu.Unlock()
		go func() {
			select {
			case ch <- id:
				mu.Lock()
				parkedSenders--
				mu.Unlock()
			case <-st:
				mu.Lock()
				parkedSenders--
				mu.Unlock()
			}
		}()
	}
	r.code = func(r *room) string {
		return "«PILL»\n\n" +
			"select {\n" +
			"case j := <-jobs:   // a job arrived\n" +
			"case <-tick:        // the metronome fired\n" +
			"}\n" +
			"// when several cases are ready, Go picks one at RANDOM (not first)\n\n" +
			"// want: cause all goroutines to park (deadlock), then recover"
	}
	r.update = func(g *game, r *room, dt float64) {
		mu.Lock()
		// deadlock bookkeeping: a parked sender and nobody able to make progress
		if parkedSenders > 0 && !consumerOn {
			noProgress += dt
			if noProgress > 1.0 {
				deadlock = true
				wasDeadlocked = true
			}
		} else {
			noProgress = 0
			deadlock = false
		}
		mu.Unlock()
	}
	r.draw = func(g *game, r *room) {
		mu.Lock()
		pj, pt, dlv, pk, on, dl := picksJobs, picksTick, delivered, parkedSenders, consumerOn, deadlock
		mu.Unlock()
		g.drawPipe(pipe.x, pipe.y, pipe.w, pipe.h, 1, 0, "make(chan int)")
		if on {
			g.drawWorkerDot(pipe.x+pipe.w+90, pipe.cy(), hues[3], "select{}", false)
		} else {
			g.cv.text("(receiver stopped)", pipe.x+pipe.w+90, pipe.cy(), fontTiny, colNil, "center")
		}
		g.cv.text(fmt.Sprintf("delivered %d   ·   select picks — jobs:%d  tick:%d", dlv, pj, pt), canvasW/2, g.ay+30, fontMid, colCyan, "center")
		if pk > 0 {
			g.cv.text(fmt.Sprintf("%d sender(s) PARKED on  ch <- job", pk), canvasW/2, g.ay+56, fontSmall, colArrow, "center")
		}
		if dl {
			g.drawKlaxon("the send  ch <- job  has no receiver — restart the receiver (pill) to recover")
		}
	}
	r.won = func(g *game, r *room) bool {
		mu.Lock()
		defer mu.Unlock()
		return wasDeadlocked && !deadlock && delivered >= 2
	}
	return r
}

// ---- small int helpers -----------------------------------------------------

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
