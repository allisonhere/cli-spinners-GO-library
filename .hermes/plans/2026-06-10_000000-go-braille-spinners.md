# Go braille spinner library from cli-loaders/unicode-animations

## Goal

Create a Go library that provides the 19 Braille-unicode CLI spinners from
`@agilek/cli-loaders` / `unicode-animations`, making it easy to drop animated
spinners into any Go terminal application.

## What exists

The upstream consists of two layers:

1. **`unicode-animations`** (npm, v1.0.3) — pure data. Contains 17 spinner
   definitions (hardcoded braille frame strings + procedural grid→braille
   generators) and three helpers: `gridToBraille()`, `makeGrid()`, plus
   per-spinner `gen*()` functions. Each spinner is `{ frames: string[], interval: number }`.

2. **`cli-loaders`** — a React component library that wraps `unicode-animations`.
   Adds two extra spinners (`line`, improved `scanline`) and 8 React components
   (Spinner, SpinnerInline, SpinnerText, SpinnerBadge, SpinnerTrail,
   SpinnerButton, SpinnerOverlay, SpinnerProvider). The React layer is
   irrelevant for Go — those are DOM/CSS/accessibility concerns.

The 19 spinner names: braille, braillewave, dna, scan, rain, scanline, line,
pulse, snake, sparkle, cascade, columns, orbit, breathe, waverows,
checkerboard, helix, fillsweep, diagswipe.

## Three approaches

### Approach 1: Pure data port (minimal)

Port ONLY the frame data and generation functions from `unicode-animations` +
`cli-loaders` into a Go package. Export `[]string` frames + `time.Duration`
intervals. The caller is responsible for the render loop (`\r`, cursor hiding,
timer, SIGINT cleanup).

- **Pros**: Zero dependencies, smallest surface area, works anywhere Go runs.
- **Cons**: Every caller reinvents the terminal render loop; no batteries.
- **Effort**: ~4 hours. ~300 lines of Go.

### Approach 2: Wrapper around an existing spinner library (e.g. bubbletea spinner model)

Use the existing Bubble Tea `spinner` model and feed it the braille frame
strings from `unicode-animations`. The Bubble Tea runtime handles the event
loop, cursor, and cleanup.

- **Pros**: Leverages a mature, well-tested TUI runtime; model composability.
- **Cons**: Pulls in `bubbletea` + `lipgloss` (~1MB dep tree); only works for
  Bubble Tea apps — useless for plain terminal scripts.
- **Effort**: ~2 hours. ~100 lines of Go. But limited audience.

### Approach 3: Standalone Go package with terminal helpers (recommended)

Port the frame data AND ship a lightweight `Spinner` type that runs in a
goroutine. The caller calls `s := spinner.New(spinner.Braille)` then
`s.Start()` / `s.Stop()`. The library handles the render loop, cursor hiding,
SIGINT cleanup, and `\r` line management. Also export the raw frame data for
callers who want to drive their own loop.

- **Pros**: One import, works in any terminal Go program (not just Bubble Tea),
  idiomatic Go (goroutine + channel stop), no external dependencies beyond stdlib.
- **Cons**: Slightly more code to maintain (~600 lines). Must handle edge cases
  (non-TTY stdout, concurrent Starts, custom writers).
- **Effort**: ~6–8 hours.

## Recommendation: Approach 3

It hits the sweet spot. Approach 1 leaves every caller to reinvent the wheel.
Approach 2 ties you to Bubble Tea. Approach 3 gives you both the raw data
and a turnkey spinner — like Python's `yaspin` or Node's `ora`, but for Go.

## Step-by-step plan (Approach 3)

### Phase 1: Port the braille grid helpers + frame data

Files: `braille.go`, `spinners.go`, `generators.go`

- `braille.go`: `gridToBraille(grid [][]bool) string` and `makeGrid(rows, cols int) [][]bool`
- `spinners.go`: hardcoded frame data for braille, braillewave, dna (the
  three that use literal braille codepoint strings)
- `generators.go`: port all 15 procedural `gen*()` functions from
  `unicode-animations` JS to Go, plus the two extra generators (`genLine`,
  `genScanLineImproved`) from `cli-loaders`
- `spinner.go`: `type SpinnerDef struct { Frames []string; Interval time.Duration }`
- Export a `var All = map[string]SpinnerDef{...}` with all 19 spinners

### Phase 2: Build the runtime spinner type

File: `run.go`

- `type Spinner struct` with:
  - `mu sync.Mutex`
  - `frames []string`, `interval time.Duration`
  - `Prefix string`, `Suffix string` (text around spinner)
  - `Writer io.Writer` (defaults to `os.Stdout`)
  - internal: `stopCh chan struct{}`, `active bool`, ticker
- `New(def SpinnerDef) *Spinner`
- `Start()` — hides cursor, launches goroutine that writes `\r{prefix}{frame}{suffix}` on each tick
- `Stop()` — clears the line, shows cursor, stops goroutine
- Auto-cleanup on SIGINT/SIGTERM via signal.Notify
- Guard against double-Start, Start-after-Stop
- `Success(message string)` / `Fail(message string)` convenience methods
  that stop and print a final line with ✓/✗

### Phase 3: Polish + tests

- `go.mod` at repo root: `module github.com/allisonhere/cli-spinners` (or whatever the user names it)
- Unit tests for `gridToBraille` / `makeGrid` / generator output sanity
- Test that all 19 spinners produce non-empty frames
- `go doc` friendly comments on all exported symbols
- README with usage examples
- Example in `examples/` directory

### Phase 4 (optional): Custom spinners

- Export `MakeSpinner(frames []string, interval time.Duration)` for ad-hoc spinners
- Export the grid helpers so callers can build their own procedural animations

## Files likely to change (greenfield — all new)

```
cli-spinners/
  go.mod
  braille.go         # gridToBraille, makeGrid, BRAILLE_DOT_MAP
  spinners.go        # SpinnerDef type, All map, hardcoded braille/dna/braillewave
  generators.go      # genScan, genRain, genPulse, genSnake, genSparkle,
                      # genCascade, genColumns, genOrbit, genBreathe,
                      # genWaveRows, genCheckerboard, genHelix, genFillSweep,
                      # genDiagonalSwipe, genScanLine, genLine
  run.go             # Spinner type, Start/Stop/Success/Fail
  braille_test.go
  spinners_test.go
  run_test.go
  README.md
  examples/simple/main.go
```

## Risks / tradeoffs

- **Licensing**: `unicode-animations` and `cli-loaders` are both MIT. Clean to port.
- **Non-TTY**: Need to detect `os.Stdout` is not a terminal (e.g. piped to
  file) and skip cursor escape codes + `\r`. `golang.org/x/term` or a build
  tag for this — or just check `term.IsTerminal()` from x/term (stdlib-like,
  minimal).
- **Concurrency**: Go's goroutine model makes the render loop natural, but
  `Start`/`Stop` must be safe to call from any goroutine. A mutex + channel
  pattern handles this cleanly.
- **Windows terminal**: Windows conhost supports VT100 since Win10 1511.
  Should work, but cursor hiding (`\033[?25l`) needs testing.
