# GoLearn — HEAP RUNNER · build plan & status

A canvas game written in **real Go, compiled to WebAssembly**, that teaches Go by
letting you read and edit real Go to clear rooms. Theme: you are GOPHER‑1, a
courier inside a running Go program's memory. Motto: **THE CANVAS NEVER LIES —
if the picture and the code disagree, the code is the bug.**

- **Engine:** `main.go` (wasm/RAF wiring), `canvas.go` (draw helpers),
  `input.go` (keyboard), `game.go` (game loop, cells, gopher, carried item,
  rooms), `draw.go` (rendering + HUD), `panel.go` (code‑panel DOM + syntax
  highlight + the editable "pill" `<select>`), `util.go`.
- **Build/serve:** `./build.sh` → `web/main.wasm`; `./serve.sh [port]` (defaults
  to **8088**; 8080 is taken by Docker on this machine).
- Toolchain verified: **Go 1.26.4**, `GOOS=js GOARCH=wasm`.

---

## ✅ Level 1 — Pointers & references  (LIVE, ready to test)

`level1.go`. Five rooms, each isolating one idea. Grab verbs carry values where
copy‑vs‑reference matters; the code "pill" swaps a token where the signature
matters.

| Room | Teaches | Win |
|---|---|---|
| 1 COPY A VALUE | a coin carries a number; slam writes it | `b == 7` |
| 2 STALE SNAPSHOT SPRINT (the aha) | a copy freezes; a pointer re‑reads live | `invoice == price` (only a live pointer keeps up as `price` ticks) |
| 3 MUTATE IN PLACE | pass `int` (copy evaporates) vs `*int` (`*n++` mutates caller) | `x == 11` |
| 4 NIL TRAP | nil `*int` panics on deref; point it at real memory first; defensive `if p == nil` | `p != nil && *p == 5` |
| 5 VALUE vs POINTER RECEIVER | `(c Counter)` mutates a copy; `(c *Counter)` mutates the struct | `c.n == 1` |

Mechanics: ghost‑copy animation (a translucent copy drifts into a stack frame,
gets bumped, then evaporates — the "but I DID change it!" answer); pointer arrow
re‑reads its source cell **every frame**; nil deref shatters the gopher and
respawns it.

---

## ⏸ Level 2 — Goroutines & concurrency  (SHIPPED ✅)

Status: **live** (`enableLevel2 = true`) — reviewed, fixed, browser-verified 2026-06-24.
Previously: written in `level2.go` and gated off via
`const enableLevel2 = false` in `game.go`. To ship it: flip that to `true`,
`./build.sh`, then play‑test (it has not been play‑tested in a browser yet).

Uses **real** goroutines, channels, `sync.Mutex`, `sync.WaitGroup`, `select`.

| Room | Teaches | Win |
|---|---|---|
| 1 SPAWN GOROUTINES | `go worker()` = real concurrency | ≥4 goroutines running, each cycled |
| 2 UNBUFFERED HANDSHAKE | send blocks until a receiver meets it (rendezvous); pill toggles the receiver | 3 jobs delivered |
| 3 BUFFERED CHANNEL | `make(chan int, 4)` lets 4 sends through before parking | buffer high‑water ≥ 4 |
| 4 THE RACE (centerpiece) | unsynchronised read‑modify‑write loses updates; mutex must guard the WHOLE thing | `counter == 40` (only the full‑lock pill reaches it) |
| 5 WORKER POOL + WAITGROUP | workers `range` a channel; **close it** so range ends and the WaitGroup hits 0 | gate opens (wg == 0) |
| 6 SELECT + DEADLOCK | `select` picks randomly among ready cases; all‑parked = deadlock | cause a deadlock, then recover & deliver |

### Empirical findings (verified on this toolchain, 2026‑06‑16) — IMPORTANT

These were tested by actually running WASM under node, and they **correct** the
original design:

1. **The race is DETERMINISTIC under WASM, not a slot machine.** Go WASM is
   single‑threaded (`GOMAXPROCS=1`, cooperative scheduling). With
   `read → runtime.Gosched() → write` across 4 workers × 10, the no‑lock and
   write‑only‑lock paths land on **exactly 10 every run** (30 updates lost); the
   full‑lock path is exactly 40. (On native multicore it varies run‑to‑run.)
   → The game must frame this **honestly**: "deterministic under WASM's single
   thread, but still a real lost‑update bug" — do NOT fake nondeterminism (the
   motto forbids lying). Adding `time.Sleep` to animate the climb does not change
   the result (still 10 / 10 / 40).
2. **`select` with multiple ready cases picks pseudo‑randomly** under WASM
   (measured ~53/47 over 100) — the "random, not first" caption is honest.
   `default` works for non‑blocking selects.
3. **A true deadlock** prints Go's `fatal error: all goroutines are asleep` and
   crashes under bare node — but in the browser the RAF/event goroutine keeps Go
   alive, so we **detect deadlock via sim bookkeeping** (all tracked workers
   parked + no progress for ~1s) and raise our own klaxon, rather than relying on
   the runtime. All blocking channel ops use `select { case …: case <-stop: }`
   so rooms can tear workers down cleanly on exit (no leaked goroutines).

### Level 2 review — DONE (2026-06-24)
Adversarial review found **2 real bugs**, both fixed and re-verified under WASM:
- Room 5 (WaitGroup): shared `wg`/`jobs`/`closeOnce` reassigned per run → a superseded
  worker's `wg.Done()` panicked the new WaitGroup ("negative counter") + send-on-closed-channel.
  Fix: per-run locals captured by value + `st == stop` guards. Proven via a buggy-vs-fixed
  WASM repro (buggy panics, fixed survives 50 supersedes).
- Room 4 (race): pill-switch didn't cancel the in-flight run. Fix: cancel `stop` + reset under
  `mu`, and `st == stop`-guard the worker/coordinator writes.
- Browser-verified all 6 rooms render and goroutines run (spawn cycles, WaitGroup gate opens,
  select tick fires). `?room=N` deep-link added for testing.

Original checklist (all addressed):
- Play‑test every room in a browser; confirm teardown on room switch (`N`/`P`/`R`).
- Tighten the `stop`‑variable reassignment in rooms 2/6 (snapshot per goroutine
  instead of reading the shared `stop` var inside `select`).
- Confirm room 6's deadlock→recover arc is discoverable (hint may need tuning).
- Run the adversarial Go‑correctness review pass (planned) over `level2.go`.

---

## Open polish ideas (both levels)
- Confetti / shatter tweens are minimal; could be juiced.
- Room‑select menu + recap card (design has them; not yet built).
- Optional advanced beats from the design: L1 slice‑header vs backing‑array,
  L2 `context` cancellation.
