package clispinners

import "time"

// SpinnerDef holds the frame data and timing for one spinner animation.
type SpinnerDef struct {
	Frames   []string
	Interval time.Duration
}

// All contains all 19 spinner definitions, keyed by name.
var All map[string]SpinnerDef

func init() {
	All = map[string]SpinnerDef{
		// === Classic braille single-char spinners ===
		"braille": {
			Frames: []string{
				"\u280B", "\u2819", "\u2839", "\u2838",
				"\u283C", "\u2834", "\u2826", "\u2827",
				"\u2807", "\u280F",
			},
			Interval: 80 * time.Millisecond,
		},
		"braillewave": {
			Frames: []string{
				"\u2801\u2802\u2804\u2840",
				"\u2802\u2804\u2840\u2880",
				"\u2804\u2840\u2880\u2820",
				"\u2840\u2880\u2820\u2810",
				"\u2880\u2820\u2810\u2808",
				"\u2820\u2810\u2808\u2801",
				"\u2810\u2808\u2801\u2802",
				"\u2808\u2801\u2802\u2804",
			},
			Interval: 100 * time.Millisecond,
		},
		"dna": {
			Frames: []string{
				"\u280B\u2809\u2819\u281A",
				"\u2809\u2819\u281A\u2812",
				"\u2819\u281A\u2812\u2802",
				"\u281A\u2812\u2802\u2802",
				"\u2812\u2802\u2802\u2812",
				"\u2802\u2802\u2812\u2832",
				"\u2802\u2812\u2832\u2834",
				"\u2812\u2832\u2834\u2824",
				"\u2832\u2834\u2824\u2804",
				"\u2834\u2824\u2804\u280B",
				"\u2824\u2804\u280B\u2809",
				"\u2804\u280B\u2809\u2819",
			},
			Interval: 80 * time.Millisecond,
		},

		// === Generated braille grid animations ===
		"scan":         {Frames: genScan(), Interval: 70 * time.Millisecond},
		"rain":         {Frames: genRain(), Interval: 100 * time.Millisecond},
		"scanline":     {Frames: genScanLine(), Interval: 120 * time.Millisecond},
		"line":         {Frames: genLine(), Interval: 70 * time.Millisecond},
		"pulse":        {Frames: genPulse(), Interval: 180 * time.Millisecond},
		"snake":        {Frames: genSnake(), Interval: 80 * time.Millisecond},
		"sparkle":      {Frames: genSparkle(), Interval: 150 * time.Millisecond},
		"cascade":      {Frames: genCascade(), Interval: 60 * time.Millisecond},
		"columns":      {Frames: genColumns(), Interval: 60 * time.Millisecond},
		"orbit":        {Frames: genOrbit(), Interval: 100 * time.Millisecond},
		"breathe":      {Frames: genBreathe(), Interval: 100 * time.Millisecond},
		"waverows":     {Frames: genWaveRows(), Interval: 90 * time.Millisecond},
		"checkerboard": {Frames: genCheckerboard(), Interval: 250 * time.Millisecond},
		"helix":        {Frames: genHelix(), Interval: 80 * time.Millisecond},
		"fillsweep":    {Frames: genFillSweep(), Interval: 100 * time.Millisecond},
		"diagswipe":    {Frames: genDiagSwipe(), Interval: 60 * time.Millisecond},
	}
}

// Names returns the sorted list of all spinner names.
func Names() []string {
	names := make([]string, 0, len(All))
	// Deterministic order matching the init map insertion order.
	ordered := []string{
		"braille", "braillewave", "dna",
		"scan", "rain", "scanline", "line",
		"pulse", "snake", "sparkle", "cascade",
		"columns", "orbit", "breathe", "waverows",
		"checkerboard", "helix", "fillsweep", "diagswipe",
	}
	for _, n := range ordered {
		if _, ok := All[n]; ok {
			names = append(names, n)
		}
	}
	return names
}
