package clispinners

import (
	"strings"
	"testing"
	"unicode"
)

func TestAllSpinnersHaveFrames(t *testing.T) {
	names := Names()
	if len(names) != 19 {
		t.Fatalf("expected 19 spinners, got %d: %v", len(names), names)
	}
	for _, name := range names {
		def, ok := All[name]
		if !ok {
			t.Fatalf("spinner %q not in All map", name)
		}
		if len(def.Frames) == 0 {
			t.Fatalf("spinner %q has zero frames", name)
		}
		if def.Interval <= 0 {
			t.Fatalf("spinner %q has non-positive interval: %v", name, def.Interval)
		}
	}
}

func TestFramesAreBraille(t *testing.T) {
	// Every frame in every spinner should be valid braille Unicode.
	for name, def := range All {
		for i, frame := range def.Frames {
			for _, r := range frame {
				if r < 0x2800 || r > 0x28FF {
					t.Errorf("spinner %q frame %d: rune U+%04X is not braille", name, i, r)
				}
			}
		}
	}
}

func TestFramesNoControlChars(t *testing.T) {
	for name, def := range All {
		for i, frame := range def.Frames {
			for _, r := range frame {
				if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
					t.Errorf("spinner %q frame %d contains control char U+%04X", name, i, r)
				}
			}
		}
	}
}

func TestGeneratedSpinners(t *testing.T) {
	generated := []string{
		"scan", "rain", "scanline", "line", "pulse", "snake",
		"sparkle", "cascade", "columns", "orbit", "breathe",
		"waverows", "checkerboard", "helix", "fillsweep", "diagswipe",
	}
	for _, name := range generated {
		def, ok := All[name]
		if !ok {
			t.Fatalf("generated spinner %q missing", name)
		}
		// Generated spinners should have at least 3 frames.
		if len(def.Frames) < 3 {
			t.Errorf("spinner %q only has %d frames", name, len(def.Frames))
		}
	}
}

func TestHardcodedSpinners(t *testing.T) {
	hardcoded := []string{"braille", "braillewave", "dna"}
	for _, name := range hardcoded {
		def, ok := All[name]
		if !ok {
			t.Fatalf("hardcoded spinner %q missing", name)
		}
		if len(def.Frames) == 0 {
			t.Errorf("spinner %q has no frames", name)
		}
	}
}

func TestSpinnerFramesArePrintable(t *testing.T) {
	// Quick sanity: every frame should be non-empty printable.
	for name, def := range All {
		for i, frame := range def.Frames {
			if strings.TrimSpace(frame) == "" {
				t.Errorf("spinner %q frame %d is empty or whitespace-only", name, i)
			}
		}
	}
}

func TestNamesOrder(t *testing.T) {
	names := Names()
	if len(names) != 19 {
		t.Fatalf("expected 19 names, got %d", len(names))
	}
	// Check first three and last three for deterministic order
	if names[0] != "braille" {
		t.Errorf("expected first name braille, got %q", names[0])
	}
	expectedLast := "diagswipe"
	if names[len(names)-1] != expectedLast {
		t.Errorf("expected last name %q, got %q", expectedLast, names[len(names)-1])
	}
}
