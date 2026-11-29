package main

// KeyParams controls the chroma keyer.
type KeyParams struct {
	Screen   [3]float64 // estimated screen color
	Lo, Hi   float64    // alpha remap band (edge shrink)
	ErodePx  int        // smart erosion passes on the fringe
	SpillK   float64    // fringe spill as fraction of screen color (backing model)
	SpillMix float64    // strength of residual spill suppression
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// estimateScreen samples the four corners and averages them.
func estimateScreen(im *FImage) [3]float64 {
	var acc [3]float64
	n := 0
	for _, cy := range []int{4, im.H - 5} {
		for _, cx := range []int{4, im.W - 5} {
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 4; dx++ {
					r, g, b := im.At(cx+dx, cy+dy)
					acc[0] += r
					acc[1] += g
					acc[2] += b
					n++
				}
			}
		}
	}
	fn := float64(n)
	return [3]float64{acc[0] / fn, acc[1] / fn, acc[2] / fn}
}

// keyField computes the normalized green-difference key per pixel:
// key = (g - max(r,b)) / (Sg - max(Sr,Sb)). Background ~1, foreground < 1.
func keyField(im *FImage, local []float64) []float64 {
	w, h := im.W, im.H
	key := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			si := (y*w + x) * 3
			denom := local[si+1] - maxf(local[si], local[si+2])
			if denom < 1e-4 {
				denom = 1e-4
			}
			r, g, b := im.At(x, y)
			key[y*w+x] = (g - maxf(r, b)) / denom
		}
	}
	return key
}

// fgKeyOffset estimates the foreground's intrinsic key offset (its own
// g - max(r,b), <= 0 for most natural colors) from opaque core pixels and
// inpaints it across the fringe via masked box blur. This removes the alpha
// bias that saturated foregrounds (e.g. blue cloth) cause in difference keys.
func fgKeyOffset(key []float64, w, h int) []float64 {
	iw, ih := w+1, h+1
	iM := make([]float64, iw*ih)
	iK := make([]float64, iw*ih)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			k := key[y*w+x]
			m := 0.0
			if k < 0.05 { // opaque core: key ~ fg's own offset
				m = 1
			}
			i := (y+1)*iw + x + 1
			up := i - iw
			iM[i] = iM[up] + iM[i-1] - iM[up-1] + m
			iK[i] = iK[up] + iK[i-1] - iK[up-1] + k*m
		}
	}
	rad := (w + h) / 32
	box := func(ii []float64, x0, y0, x1, y1 int) float64 {
		return ii[y1*iw+x1] - ii[y0*iw+x1] - ii[y1*iw+x0] + ii[y0*iw+x0]
	}
	off := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0 := x - rad
			if x0 < 0 {
				x0 = 0
			}
			y0 := y - rad
			if y0 < 0 {
				y0 = 0
			}
			x1 := x + rad + 1
			if x1 > w {
				x1 = w
			}
			y1 := y + rad + 1
			if y1 > h {
				y1 = h
			}
			msum := box(iM, x0, y0, x1, y1)
			if msum > 4 {
				off[y*w+x] = box(iK, x0, y0, x1, y1) / msum
			}
		}
	}
	return off
}

// alphaFromKey solves alpha per pixel assuming the fringe pixel is a clean
// composite against an effective backing S' = (1+SpillK)*S (spill light is
// modelled as part of the backing) and the foreground keeps its intrinsic
// key offset: a = (keyBG - key) / (keyBG - keyFG).
func alphaFromKey(key, off []float64, spillK float64) []float64 {
	keyBG := 1 + spillK
	alpha := make([]float64, len(key))
	for i, k := range key {
		den := keyBG - off[i]
		if den < 0.05 {
			den = 0.05
		}
		alpha[i] = clamp01((keyBG - k) / den)
	}
	return alpha
}

// cutVeil removes the background veil: with the spill-backing model, pure
// backing pixels (key=1) map to a small nonzero alpha aBG = k/(1+k-off),
// which is indistinguishable from very faint fringe by color alone. We keep
// only pixels above a per-pixel threshold that are connected (8-way) to a
// definite-foreground core, so faint hair tips survive but the veil does not.
func cutVeil(alpha, off []float64, w, h int, spillK, margin, coreTh float64) {
	keyBG := 1 + spillK
	keep := make([]bool, len(alpha))
	var stack []int
	for i, a := range alpha {
		aBG := spillK / (keyBG - off[i])
		if a > aBG+margin && a > coreTh {
			keep[i] = true
			stack = append(stack, i)
		}
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := i%w, i/w
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				ni := ny*w + nx
				if keep[ni] {
					continue
				}
				aBG := spillK / (keyBG - off[ni])
				if alpha[ni] > aBG+margin {
					keep[ni] = true
					stack = append(stack, ni)
				}
			}
		}
	}
	for i := range alpha {
		if !keep[i] {
			alpha[i] = 0
		}
	}
}

// localScreen estimates a per-pixel screen color by heavily blurring pixels
// classified as definite background, falling back to the global estimate.
// This models uneven green-screen lighting so both keying and un-compositing
// use the correct local backing color.
func localScreen(im *FImage, scr [3]float64) []float64 {
	w, h := im.W, im.H
	denom := scr[1] - maxf(scr[0], scr[2])
	if denom < 1e-4 {
		denom = 1e-4
	}
	// integral images: mask, r*m, g*m, b*m
	iw, ih := w+1, h+1
	iM := make([]float64, iw*ih)
	iR := make([]float64, iw*ih)
	iG := make([]float64, iw*ih)
	iB := make([]float64, iw*ih)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b := im.At(x, y)
			key := (g - maxf(r, b)) / denom
			m := smoothstep(0.75, 0.95, key)
			i := (y+1)*iw + x + 1
			up := i - iw
			iM[i] = iM[up] + iM[i-1] - iM[up-1] + m
			iR[i] = iR[up] + iR[i-1] - iR[up-1] + r*m
			iG[i] = iG[up] + iG[i-1] - iG[up-1] + g*m
			iB[i] = iB[up] + iB[i-1] - iB[up-1] + b*m
		}
	}
	rad := (w + h) / 24
	box := func(ii []float64, x0, y0, x1, y1 int) float64 {
		return ii[y1*iw+x1] - ii[y0*iw+x1] - ii[y1*iw+x0] + ii[y0*iw+x0]
	}
	local := make([]float64, w*h*3)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0 := x - rad
			if x0 < 0 {
				x0 = 0
			}
			y0 := y - rad
			if y0 < 0 {
				y0 = 0
			}
			x1 := x + rad + 1
			if x1 > w {
				x1 = w
			}
			y1 := y + rad + 1
			if y1 > h {
				y1 = h
			}
			msum := box(iM, x0, y0, x1, y1)
			si := (y*w + x) * 3
			if msum > 4 {
				local[si] = box(iR, x0, y0, x1, y1) / msum
				local[si+1] = box(iG, x0, y0, x1, y1) / msum
				local[si+2] = box(iB, x0, y0, x1, y1) / msum
			} else {
				local[si], local[si+1], local[si+2] = scr[0], scr[1], scr[2]
			}
		}
	}
	return local
}

// shrinkAlpha pulls the soft band toward the foreground (matte contraction)
// and applies smart erosion that protects thin structures like hair strands.
func shrinkAlpha(alpha []float64, w, h int, p KeyParams) []float64 {
	out := make([]float64, len(alpha))
	for i, a := range alpha {
		out[i] = clamp01((a - p.Lo) / (p.Hi - p.Lo))
	}
	at := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return out[y*w+x]
	}
	// opposite neighbor pairs used to detect thin strands passing through
	pairs := [4][2][2]int{
		{{-1, 0}, {1, 0}},
		{{0, -1}, {0, 1}},
		{{-1, -1}, {1, 1}},
		{{-1, 1}, {1, -1}},
	}
	for pass := 0; pass < p.ErodePx; pass++ {
		next := make([]float64, len(out))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				a := out[y*w+x]
				// only touch the fringe: semi-transparent pixel near background
				if a <= 0 || a >= 1 {
					next[y*w+x] = a
					continue
				}
				nearBG := at(x-1, y) == 0 || at(x+1, y) == 0 ||
					at(x, y-1) == 0 || at(x, y+1) == 0
				if !nearBG {
					next[y*w+x] = a
					continue
				}
				// thin-structure test: opaque neighbors on opposite sides
				thin := false
				for _, pr := range pairs {
					if at(x+pr[0][0], y+pr[0][1]) >= 0.5 &&
						at(x+pr[1][0], y+pr[1][1]) >= 0.5 {
						thin = true
						break
					}
				}
				if thin {
					next[y*w+x] = a
					continue
				}
				// erode: 3x3 min, blended to stay gentle
				m := a
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if v := at(x+dx, y+dy); v < m {
							m = v
						}
					}
				}
				next[y*w+x] = a*0.35 + m*0.65
			}
		}
		out = next
	}
	return out
}

// Despill recovers foreground colors: un-composites the known screen color at
// semi-transparent pixels, then suppresses residual green spill everywhere.
func Despill(im *FImage, alpha []float64, local []float64, p KeyParams) *FImage {
	w, h := im.W, im.H
	fg := NewFImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := alpha[y*w+x]
			si := (y*w + x) * 3
			r, g, b := im.At(x, y)
			if a > 0.001 && a < 0.999 {
				// composite against effective backing S' = (1+SpillK)*S:
				// C = a*F + (1-a)*S'  =>  F = (C - (1-a)*S') / a
				k := 1 + p.SpillK
				r = (r - (1-a)*local[si]*k) / a
				g = (g - (1-a)*local[si+1]*k) / a
				b = (b - (1-a)*local[si+2]*k) / a
			}
			// residual spill suppression: limit green to a blend of max and
			// mean of the other channels (keeps skin/hair hue, kills fringe)
			lim := (maxf(r, b) + (r+b)*0.5) * 0.5
			excess := g - lim
			if excess > 0 {
				g -= excess * p.SpillMix
			}
			fg.Set(x, y, clamp01(r), clamp01(g), clamp01(b))
		}
	}
	return fg
}

// Key runs the full pipeline and returns foreground, final alpha.
func Key(plate *FImage, p KeyParams) (*FImage, []float64) {
	local := localScreen(plate, p.Screen)
	key := keyField(plate, local)
	off := fgKeyOffset(key, plate.W, plate.H)
	raw := alphaFromKey(key, off, p.SpillK)
	cutVeil(raw, off, plate.W, plate.H, p.SpillK, 0.04, 0.6)
	alpha := shrinkAlpha(raw, plate.W, plate.H, p)
	fg := Despill(plate, alpha, local, p)
	return fg, alpha
}
