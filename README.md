# cli-spinners

> 19 animated braille-unicode CLI spinners for Go. Zero runtime dependencies. MIT.

A Go port of the frame data and generation algorithms from
[unicode-animations](https://www.npmjs.com/package/unicode-animations) plus two
extra spinners from [cli-loaders](https://github.com/agilek/cli-loaders).

Think [ora](https://github.com/sindresorhus/ora) or
[yaspin](https://github.com/pavdmyt/yaspin) — but for Go.

---

## Install

```
go get github.com/allisonhere/cli-spinners
```

## Quick start

```go
package main

import (
	"time"
	sp "github.com/allisonhere/cli-spinners"
)

func main() {
	s := sp.New(sp.All["helix"])
	s.Prefix("Crunching numbers ")
	s.Start()

	time.Sleep(2 * time.Second)
	s.Success("Done in 2.1s")
}
```

Output: `✓ Done in 2.1s`

## Examples

### Basic spinner with prefix

```go
s := sp.New(sp.All["braille"])
s.Prefix("Loading ")
s.Suffix(" please wait")
s.Start()
defer s.Stop()
// ... do work ...
```

### Success / fail patterns

```go
s := sp.New(sp.All["orbit"])
s.Start()

resp, err := http.Get("https://api.example.com/health")
if err != nil {
	s.Fail("Health check failed: " + err.Error())
	return
}
defer resp.Body.Close()

if resp.StatusCode != 200 {
	s.Fail(fmt.Sprintf("Unexpected status: %d", resp.StatusCode))
	return
}
s.Success("Service is healthy")
```

### Processing items with progress suffix

```go
s := sp.New(sp.All["snake"])
s.Prefix("Processing ")
s.Start()

items := []string{"config", "database", "cache", "assets", "templates"}
for i, item := range items {
	s.Suffix(fmt.Sprintf(" %d/%d %s", i+1, len(items), item))
	process(item) // your work here
}
s.Success(fmt.Sprintf("Processed %d items", len(items)))
```

### Raw frames — drive your own render loop

```go
def := sp.All["dna"]
for i := 0; i < 30; i++ {
	frame := def.Frames[i%len(def.Frames)]
	fmt.Printf("\r  %s  thinking...", frame)
	time.Sleep(def.Interval)
}
fmt.Print("\r\033[2K") // clear line when done
```

### Custom interval

```go
s := sp.New(sp.All["pulse"])
s.Interval(100 * time.Millisecond) // override default 180ms
s.Prefix("Waiting ")
s.Start()
```

### Redirect output to a buffer (testing)

```go
var buf bytes.Buffer
s := sp.New(sp.All["braille"]).Writer(&buf)
s.Start()
time.Sleep(200 * time.Millisecond)
s.Success("ok")

// buf now contains the escape sequences + frames + final message
fmt.Println(buf.String())
```

### List all available spinners

```go
for _, name := range sp.Names() {
	fmt.Println(name)
}
// braille
// braillewave
// dna
// scan
// ... 19 total
```

### Build your own spinner from scratch

```go
// Create a custom grid animation
g := sp.MakeGrid(4, 8)
for c := 0; c < 8; c++ {
	g[2][c] = true // fill middle row
}
frame := sp.GridToBraille(g) // single braille string

// Or just supply raw frames
custom := sp.SpinnerDef{
	Frames:   []string{"⠋", "⠙", "⠹", "⠸"},
	Interval: 100 * time.Millisecond,
}
s := sp.New(custom)
```

## All 19 spinners

| Name | Frames | Interval | Preview (first frame) |
|------|--------|----------|----------------------|
| braille | 10 | 80ms | ⠋ |
| braillewave | 8 | 100ms | ⠁⠂⠄⡀ |
| dna | 12 | 80ms | ⠋⠉⠙⠚ |
| scan | 10 | 70ms | (bar sweep) |
| rain | 12 | 100ms | (droplets) |
| scanline | 8 | 120ms | (fill sweep) |
| line | 10 | 70ms | (horizontal line) |
| pulse | 5 | 180ms | (expanding ring) |
| snake | 16 | 80ms | (trailing dot) |
| sparkle | 6 | 150ms | (random twinkle) |
| cascade | 14 | 60ms | (diagonal wave) |
| columns | 32 | 60ms | (column fill) |
| orbit | 8 | 100ms | (orbiting dot) |
| breathe | 15 | 100ms | (expand/contract) |
| waverows | 16 | 90ms | (sine wave) |
| checkerboard | 4 | 250ms | (alternating grid) |
| helix | 16 | 80ms | (double helix) |
| fillsweep | 12 | 100ms | (fill up/down) |
| diagswipe | 16 | 60ms | (diagonal fill) |

## API reference

### `SpinnerDef`

```go
type SpinnerDef struct {
	Frames   []string      // braille-unicode frame strings
	Interval time.Duration // time between frames
}
```

### `New(def SpinnerDef) *Spinner`

Creates a spinner. Chain `.Prefix()`, `.Suffix()`, `.Writer()`, `.Interval()` to configure.

### `(*Spinner).Start()`

Starts the animation goroutine. Hides the cursor. No-op if already running.
Installs a SIGINT handler that calls `Stop()`.

### `(*Spinner).Stop()`

Stops the animation, clears the line, shows the cursor. Safe to call when not running.

### `(*Spinner).Success(message string)`

Calls `Stop()`, then prints `✓ message`.

### `(*Spinner).Fail(message string)`

Calls `Stop()`, then prints `✗ message`.

### `(*Spinner).Prefix(s string) *Spinner`

Text rendered before the spinner frame. Chainable.

### `(*Spinner).Suffix(s string) *Spinner`

Text rendered after the spinner frame. Chainable. Prefix and suffix can be updated
at any time from any goroutine — the render loop reads them on each tick.

### `(*Spinner).Writer(w io.Writer) *Spinner`

Output destination. Defaults to `os.Stdout`.

### `(*Spinner).Interval(d time.Duration) *Spinner`

Override the default frame interval from the `SpinnerDef`.

### `Names() []string`

Returns all 19 spinner names in a deterministic order.

### `All`

```go
var All map[string]SpinnerDef
```

All spinner definitions, keyed by name.

## Differences from cli-loaders

cli-loaders is a React component library with DOM rendering, accessibility
(`aria-*`, `prefers-reduced-motion`), SVG dot shapes, and context providers.
This Go library is the terminal-appropriate subset:

- **Kept**: all 19 spinner frame definitions and generation algorithms
- **Added**: goroutine-based `Spinner` type with cursor management and signal handling
- **Omitted**: React components, SVG rendering, accessibility markup, React context

## License

MIT — same as upstream [unicode-animations](https://www.npmjs.com/package/unicode-animations)
and [cli-loaders](https://github.com/agilek/cli-loaders).
