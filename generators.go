package clispinners

// Procedural frame generators ported from unicode-animations.
// Each returns a []string of braille-unicode frames.

func genScan() []string {
	const W, H = 8, 4
	var frames []string
	for pos := -1; pos < W+1; pos++ {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if c == pos || c == pos-1 {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genRain() []string {
	const W, H = 8, 4
	const totalFrames = 12
	offsets := []int{0, 3, 1, 5, 2, 7, 4, 6}
	var frames []string
	for f := 0; f < totalFrames; f++ {
		g := makeGrid(H, W)
		for c := 0; c < W; c++ {
			row := (f + offsets[c]) % (H + 2)
			if row < H {
				g[row][c] = true
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genScanLine() []string {
	const W, H = 6, 4
	var frames []string
	// fill: top to bottom
	for row := 0; row < H; row++ {
		g := makeGrid(H, W)
		for r := 0; r <= row; r++ {
			for c := 0; c < W; c++ {
				g[r][c] = true
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	// unfill: top to bottom
	for row := 0; row < H; row++ {
		g := makeGrid(H, W)
		for r := row + 1; r < H; r++ {
			for c := 0; c < W; c++ {
				g[r][c] = true
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genLine() []string {
	const W, H = 8, 4
	positions := []int{-1, 0, 1, 2, 3, 4, 3, 2, 1, 0}
	var frames []string
	for _, pos := range positions {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if r == pos && c%2 == 0 {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genPulse() []string {
	const W, H = 6, 4
	cx := float64(W)/2 - 0.5
	cy := float64(H)/2 - 0.5
	radii := []float64{0.5, 1.2, 2, 3, 3.5}
	var frames []string
	for _, r := range radii {
		g := makeGrid(H, W)
		for row := 0; row < H; row++ {
			for col := 0; col < W; col++ {
				dx := float64(col) - cx
				dy := float64(row) - cy
				dist := dx*dx + dy*dy
				// Original: Math.abs(Math.sqrt(dist) - r) < 0.9
				// Avoid sqrt: check |dist - r²| < 2r*0.9 + 0.81
				r2 := r * r
				d := dist - r2
				if d < 0 {
					d = -d
				}
				band := 2*r*0.9 + 0.81
				if d <= band*band/4 {
					g[row][col] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genSnake() []string {
	const W, H = 4, 4
	type point struct{ r, c int }
	path := make([]point, 0, W*H)
	for r := 0; r < H; r++ {
		if r%2 == 0 {
			for c := 0; c < W; c++ {
				path = append(path, point{r, c})
			}
		} else {
			for c := W - 1; c >= 0; c-- {
				path = append(path, point{r, c})
			}
		}
	}
	var frames []string
	for i := range path {
		g := makeGrid(H, W)
		for t := 0; t < 4; t++ {
			idx := (i - t + len(path)) % len(path)
			g[path[idx].r][path[idx].c] = true
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genSparkle() []string {
	patterns := [][]int{
		{1, 0, 0, 1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 0},
		{0, 1, 0, 0, 1, 0, 0, 1, 1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0},
		{0, 0, 1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0, 0, 1, 0, 0, 1, 0},
		{0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 1},
		{0, 1, 1, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0},
	}
	const W, H = 8, 4
	var frames []string
	for _, pat := range patterns {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if pat[r*W+c] != 0 {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genCascade() []string {
	const W, H = 8, 4
	var frames []string
	for offset := -2; offset < W+H; offset++ {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				diag := c + r
				if diag == offset || diag == offset-1 {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genColumns() []string {
	const W, H = 6, 4
	var frames []string
	for col := 0; col < W; col++ {
		for fillTo := H - 1; fillTo >= 0; fillTo-- {
			g := makeGrid(H, W)
			for pc := 0; pc < col; pc++ {
				for r := 0; r < H; r++ {
					g[r][pc] = true
				}
			}
			for r := fillTo; r < H; r++ {
				g[r][col] = true
			}
			frames = append(frames, gridToBraille(g))
		}
	}
	full := makeGrid(H, W)
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			full[r][c] = true
		}
	}
	frames = append(frames, gridToBraille(full))
	frames = append(frames, gridToBraille(makeGrid(H, W)))
	return frames
}

func genOrbit() []string {
	const W, H = 2, 4
	path := [][2]int{
		{0, 0}, {0, 1}, {1, 1}, {2, 1}, {3, 1},
		{3, 0}, {2, 0}, {1, 0},
	}
	var frames []string
	for i := range path {
		g := makeGrid(H, W)
		g[path[i][0]][path[i][1]] = true
		t1 := (i - 1 + len(path)) % len(path)
		g[path[t1][0]][path[t1][1]] = true
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genBreathe() []string {
	type dot struct{ r, c int }
	stages := [][]dot{
		{},
		{{1, 0}},
		{{0, 1}, {2, 0}},
		{{0, 0}, {1, 1}, {3, 0}},
		{{0, 0}, {1, 1}, {2, 0}, {3, 1}},
		{{0, 0}, {0, 1}, {1, 1}, {2, 0}, {3, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {2, 1}, {3, 0}, {3, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {2, 0}, {3, 0}, {3, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {2, 0}, {2, 1}, {3, 0}, {3, 1}},
	}
	// Build palindrome: forward then reverse without the endpoints
	var sequence [][]dot
	sequence = append(sequence, stages...)
	for i := len(stages) - 2; i >= 0; i-- {
		sequence = append(sequence, stages[i])
	}
	var frames []string
	for _, dots := range sequence {
		g := makeGrid(4, 2)
		for _, d := range dots {
			g[d.r][d.c] = true
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genWaveRows() []string {
	const W, H = 8, 4
	const totalFrames = 16
	var frames []string
	for f := 0; f < totalFrames; f++ {
		g := makeGrid(H, W)
		for c := 0; c < W; c++ {
			phase := float64(f) - float64(c)*0.5
			row := int((sin(phase*0.8) + 1) / 2 * float64(H-1))
			g[row][c] = true
			if row > 0 {
				if (f+c)%3 == 0 {
					g[row-1][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genCheckerboard() []string {
	const W, H = 6, 4
	var frames []string
	for phase := 0; phase < 4; phase++ {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if phase < 2 {
					if (r+c+phase)%2 == 0 {
						g[r][c] = true
					}
				} else {
					if (r+c+phase)%3 == 0 {
						g[r][c] = true
					}
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genHelix() []string {
	const W, H = 8, 4
	const totalFrames = 16
	const pi = 3.141592653589793
	var frames []string
	for f := 0; f < totalFrames; f++ {
		g := makeGrid(H, W)
		for c := 0; c < W; c++ {
			phase := (float64(f) + float64(c)) * (pi / 4)
			y1 := int((sin(phase) + 1) / 2 * float64(H-1))
			y2 := int((sin(phase+pi) + 1) / 2 * float64(H-1))
			g[y1][c] = true
			g[y2][c] = true
		}
		frames = append(frames, gridToBraille(g))
	}
	return frames
}

func genFillSweep() []string {
	const W, H = 4, 4
	var frames []string
	// Build up
	for row := H - 1; row >= 0; row-- {
		g := makeGrid(H, W)
		for r := row; r < H; r++ {
			for c := 0; c < W; c++ {
				g[r][c] = true
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	// Full hold
	full := makeGrid(H, W)
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			full[r][c] = true
		}
	}
	frames = append(frames, gridToBraille(full))
	frames = append(frames, gridToBraille(full))
	// Tear down
	for row := 0; row < H; row++ {
		g := makeGrid(H, W)
		for r := row + 1; r < H; r++ {
			for c := 0; c < W; c++ {
				g[r][c] = true
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	frames = append(frames, gridToBraille(makeGrid(H, W)))
	return frames
}

func genDiagSwipe() []string {
	const W, H = 4, 4
	maxDiag := W + H - 2
	var frames []string
	// Build up
	for d := 0; d <= maxDiag; d++ {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if r+c <= d {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	// Full
	full := makeGrid(H, W)
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			full[r][c] = true
		}
	}
	frames = append(frames, gridToBraille(full))
	// Tear down
	for d := 0; d <= maxDiag; d++ {
		g := makeGrid(H, W)
		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				if r+c > d {
					g[r][c] = true
				}
			}
		}
		frames = append(frames, gridToBraille(g))
	}
	frames = append(frames, gridToBraille(makeGrid(H, W)))
	return frames
}

// sin is a simple Taylor-series sine approximation so we don't need math.Sin.
// Good enough for the low-res grid animations (helix, waverows).
func sin(x float64) float64 {
	// Reduce to [-pi, pi]
	const pi = 3.141592653589793
	const tau = 2 * pi
	for x > pi {
		x -= tau
	}
	for x < -pi {
		x += tau
	}
	// Taylor series: sin(x) ≈ x - x³/3! + x⁵/5! - x⁷/7!
	x2 := x * x
	return x * (1 - x2*(1.0/6-x2*(1.0/120-x2/5040)))
}
