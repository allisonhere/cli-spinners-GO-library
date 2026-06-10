// Package clispinners provides 19 animated braille-unicode CLI spinners.
//
// It ports the frame data and generation algorithms from the
// unicode-animations npm package, plus two extra spinners from cli-loaders.
//
// Quick start:
//
//	s := clispinners.New(clispinners.All["braille"])
//	s.Start()
//	time.Sleep(3 * time.Second)
//	s.Stop()
//
// Or use raw frames in your own render loop:
//
//	def := clispinners.All["helix"]
//	for _, frame := range def.Frames { ... }
package clispinners

// BRAILLE_DOT_MAP maps grid row + column to the Unicode braille dot bit.
// Row 0: dots 1,4; Row 1: dots 2,5; Row 2: dots 3,6; Row 3: dots 7,8.
var BRAILLE_DOT_MAP = [4][2]int{
	{1, 8},    // row 0
	{2, 16},   // row 1
	{4, 32},   // row 2
	{64, 128}, // row 3
}

// BRAILLE_BASE is the Unicode codepoint for U+2800 (blank braille).
const BRAILLE_BASE = 0x2800

// gridToBraille converts a boolean grid (rows × cols) into a braille
// Unicode string. The grid is packed two columns per braille character.
// Rows beyond 4 are ignored (braille glyphs only have 4 rows of dots).
func gridToBraille(grid [][]bool) string {
	rows := len(grid)
	if rows == 0 {
		return ""
	}
	cols := len(grid[0])
	if cols == 0 {
		return ""
	}

	charCount := (cols + 1) / 2
	runes := make([]rune, charCount)
	for c := 0; c < charCount; c++ {
		code := BRAILLE_BASE
		for r := 0; r < 4 && r < rows; r++ {
			for d := 0; d < 2; d++ {
				col := c*2 + d
				if col < cols && grid[r][col] {
					code |= BRAILLE_DOT_MAP[r][d]
				}
			}
		}
		runes[c] = rune(code)
	}
	return string(runes)
}

// makeGrid creates a rows×cols boolean grid, all cells false.
func makeGrid(rows, cols int) [][]bool {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	g := make([][]bool, rows)
	for r := range g {
		g[r] = make([]bool, cols)
	}
	return g
}
