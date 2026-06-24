# HEAP RUNNER 🏃‍♂️

**Learn Go pointers and references by playing.** A small browser game written in
**real Go**, compiled to **WebAssembly**, rendered on an HTML5 canvas. You play
GOPHER‑1, a courier inside a running Go program's memory — you carry *copies* and
*pointers* around a grid of memory cells, and the code panel beside the canvas
shows the real Go you're affecting.

> **THE CANVAS NEVER LIES** — if the picture and the code disagree, the code is the bug.

### ▶ Play it: **https://nickciolpan.github.io/heap-runner/**

---

## Level 1 — Pointers & references

Five rooms, each isolating one idea. The numbers on screen *are* the lesson.

| Room | What it teaches |
|------|-----------------|
| 1 · Copy a value | a copy carries a number; writing it is just `b = a` |
| 2 · Stale Snapshot Sprint ⭐ | a **copy freezes** the instant you take it; a **pointer re‑reads live memory** |
| 3 · Mutate in place | passing `int` copies (the copy evaporates); passing `*int` lets `*n++` change your variable |
| 4 · Nil Trap | dereferencing a `nil *int` **panics** — point it at real memory first |
| 5 · Value vs pointer receiver | `(c Counter)` mutates a copy; `(c *Counter)` mutates the real struct |

The editable **pill** in the code panel swaps a real token (e.g. `bumpVal(x)` ⇄
`bumpPtr(&x)`); the WebAssembly binary genuinely runs your choice and the canvas
obeys it.

### Controls
`WASD`/arrows move · `J` grab a copy · `Shift+J` grab a pointer · `K` slam / run ·
`L` dereference · `Q` drop · `R` reset room · `N` next · `P` previous.

## Level 2 — Goroutines

Six rooms using **real** goroutines, channels, `sync.Mutex`, `sync.WaitGroup` and `select`.

| Room | What it teaches |
|------|-----------------|
| 1 · Spawn | `go worker()` launches a real, concurrent goroutine — watch N run at once |
| 2 · Unbuffered handshake | an unbuffered send blocks until a receiver meets it (a rendezvous) |
| 3 · Buffered channel | `make(chan int, 4)` lets sends through until the buffer is full |
| 4 · The Race ⭐ | unsynchronised read‑modify‑write loses updates; only a mutex around the **whole** thing reaches 40 |
| 5 · Worker pool + WaitGroup | workers `range` a channel — **close it** so range ends and the WaitGroup hits zero |
| 6 · Select + deadlock | `select` picks randomly among ready cases; all‑parked = deadlock — trigger one, then recover |

> Note on honesty: Go WASM is single‑threaded (cooperative scheduling), so the race in Room 4
> is *deterministic* — it loses the **same** updates every run. That's still a real lost‑update
> bug; the game says so rather than faking nondeterminism. (On native multicore you'd get a
> different wrong number each run.)

---

## Run it locally

Requires [Go](https://go.dev/dl/) (1.24+ for the `lib/wasm` layout; built with 1.26).

```bash
./build.sh     # compiles main.go → docs/main.wasm
./serve.sh     # serves docs/ at http://localhost:8088
```

WASM must be served over HTTP (not opened as a `file://`).

## How it's built

- `main.go` — WASM/`requestAnimationFrame` wiring and the pill bridge
- `canvas.go` — typed 2D‑canvas draw helpers
- `input.go` — keyboard state
- `game.go` — game loop, memory cells, the gopher, carried items, rooms
- `draw.go` — rendering + HUD
- `panel.go` — the code‑panel DOM, light Go syntax highlighting, the editable pill
- `level1.go` / `level2.go` — the rooms
- `docs/` — the static site GitHub Pages serves (HTML/CSS + the built `main.wasm`)

After changing any `.go` file, run `./build.sh` and commit the refreshed
`docs/main.wasm` so the live site updates.

## License

MIT — see [LICENSE](LICENSE).
