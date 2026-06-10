package clispinners

import "testing"

func TestMakeGrid(t *testing.T) {
	g := makeGrid(4, 6)
	if len(g) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(g))
	}
	for r := range g {
		if len(g[r]) != 6 {
			t.Fatalf("row %d: expected 6 cols, got %d", r, len(g[r]))
		}
		for c := range g[r] {
			if g[r][c] {
				t.Fatalf("cell [%d][%d] should be false", r, c)
			}
		}
	}
}

func TestMakeGridZero(t *testing.T) {
	if g := makeGrid(0, 5); g != nil {
		t.Fatal("expected nil for 0 rows")
	}
	if g := makeGrid(5, 0); g != nil {
		t.Fatal("expected nil for 0 cols")
	}
}

func TestGridToBrailleEmpty(t *testing.T) {
	if s := gridToBraille(nil); s != "" {
		t.Fatalf("expected empty string, got %q", s)
	}
	if s := gridToBraille(makeGrid(0, 0)); s != "" {
		t.Fatalf("expected empty string, got %q", s)
	}
}

func TestGridToBrailleFull(t *testing.T) {
	// All dots on -> should be U+28FF (all 8 dots)
	g := makeGrid(4, 2)
	for r := 0; r < 4; r++ {
		for c := 0; c < 2; c++ {
			g[r][c] = true
		}
	}
	result := gridToBraille(g)
	if len([]rune(result)) != 1 {
		t.Fatalf("expected 1 char, got %q", result)
	}
	if result != "\u28FF" {
		t.Fatalf("expected U+28FF, got U+%04X", []rune(result)[0])
	}
}

func TestGridToBrailleDotPattern(t *testing.T) {
	// Single dot at row 0, col 0 -> dot 1 -> U+2801
	g := makeGrid(4, 2)
	g[0][0] = true
	result := gridToBraille(g)
	if result != "\u2801" {
		t.Fatalf("expected U+2801, got U+%04X", []rune(result)[0])
	}

	// Dot at row 3, col 1 -> dot 8 -> U+2880
	g = makeGrid(4, 2)
	g[3][1] = true
	result = gridToBraille(g)
	if result != "\u2880" {
		t.Fatalf("expected U+2880, got U+%04X", []rune(result)[0])
	}
}

func TestGridToBrailleMultiChar(t *testing.T) {
	g := makeGrid(4, 4)
	g[0][0] = true
	g[0][2] = true
	result := gridToBraille(g)
	runes := []rune(result)
	if len(runes) != 2 {
		t.Fatalf("expected 2 chars, got %d: %q", len(runes), result)
	}
	if runes[0] != '\u2801' {
		t.Fatalf("first char: expected U+2801, got U+%04X", runes[0])
	}
	if runes[1] != '\u2801' {
		t.Fatalf("second char: expected U+2801, got U+%04X", runes[1])
	}
}
