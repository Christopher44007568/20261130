package main

// DEM is a regular elevation grid in meters.
type DEM struct {
	W, H int
	Elev []float64
}

func (d *DEM) At(x, y int) float64 { return d.Elev[y*d.W+x] }

// xorshift64* PRNG so terrain generation is deterministic and dependency-free.
type xorshift struct{ s uint64 }

func (r *xorshift) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func (r *xorshift) float() float64 { return float64(r.next()>>11) / (1 << 53) }

// noiseLayer produces one octave of smooth value noise via bilinear
// interpolation of a coarse random lattice with smoothstep easing.
func noiseLayer(w, h, cell int, r *xorshift) []float64 {
	gw := w/cell + 2
	gh := h/cell + 2
	g := make([]float64, gw*gh)
	for i := range g {
		g[i] = r.float()
	}
	out := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(cell)
			fy := float64(y) / float64(cell)
			x0, y0 := int(fx), int(fy)
			tx, ty := fx-float64(x0), fy-float64(y0)
			tx = tx * tx * (3 - 2*tx)
			ty = ty * ty * (3 - 2*ty)
			v00 := g[y0*gw+x0]
			v10 := g[y0*gw+x0+1]
			v01 := g[(y0+1)*gw+x0]
			v11 := g[(y0+1)*gw+x0+1]
			top := v00 + (v10-v00)*tx
			bot := v01 + (v11-v01)*tx
			out[y*w+x] = top + (bot-top)*ty
		}
	}
	return out
}

// GenerateDEM builds a fractal terrain with a regional southward gradient so
// the extracted drainage flows toward the map edges. A ridged octave adds
// sharp crest lines so valleys and divides read clearly on the map.
func GenerateDEM(w, h int, seed uint64) *DEM {
	r := &xorshift{s: seed | 1}
	elev := make([]float64, w*h)
	amps := []float64{1.0, 0.45, 0.2, 0.1, 0.05}
	cells := []int{128, 64, 32, 16, 8}
	var total float64
	for i := range amps {
		layer := noiseLayer(w, h, cells[i], r)
		for j := range elev {
			elev[j] += amps[i] * layer[j]
		}
		total += amps[i]
	}
	ridged := noiseLayer(w, h, 48, r)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			crest := 1 - abs64(2*ridged[i]-1) // 1 at crest lines, 0 in troughs
			elev[i] = elev[i]/total*80 + crest*crest*35 + float64(y)/float64(h)*40
		}
	}
	return &DEM{W: w, H: h, Elev: elev}
}

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
