package main

import "math"

// rng is a deterministic xorshift generator so every run is reproducible.
type rng struct{ state uint64 }

func newRNG(seed uint64) *rng {
	if seed == 0 {
		seed = 0x9E3779B97F4A7C15
	}
	return &rng{state: seed}
}

func (r *rng) next() uint64 {
	x := r.state
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.state = x
	return x
}

// float returns a value in [0,1).
func (r *rng) float() float64 {
	return float64(r.next()>>11) / float64(1<<53)
}

func (r *rng) rangeF(lo, hi float64) float64 { return lo + (hi-lo)*r.float() }

func (r *rng) intN(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() % uint64(n))
}

// Physical layer thicknesses in micrometres. The stack from the exposed
// surface inward is: varnish, upper pigment, lower pigment, silk support.
const (
	thkVarnish = 30.0
	thkUpper   = 25.0
	thkLower   = 60.0
	thkSupport = 75.0
	thkTotal   = thkVarnish + thkUpper + thkLower + thkSupport
)

// Layer ids, ordered from the outer surface.
const (
	LayerVarnish = iota
	LayerUpper
	LayerLower
	LayerSupport
)

// layerBound returns the cumulative depth at the bottom boundary of layer l.
func layerBottom(l int) float64 {
	switch l {
	case LayerVarnish:
		return thkVarnish
	case LayerUpper:
		return thkVarnish + thkUpper
	case LayerLower:
		return thkVarnish + thkUpper + thkLower
	default:
		return thkTotal
	}
}

// Crack models one craquelure fissure. DepthFrac is measured from the outer
// surface as a fraction of total thickness and always terminates inside the
// upper pigment, so pigment can never reach the support.
type Crack struct {
	ID         string
	WidthPx    int
	DepthFrac  float64
	Jagged     []Point
	SurfaceX   int
	TermLabel  bool
	branchSeed int
}

// Surface geometry of the full-painting view.
const (
	surfW       = 1000
	surfH       = 720
	paintX      = 28
	paintY      = 96
	paintW      = 944
	paintH      = 560
	sectionCutY = paintY + 380
	sampleHalf  = 14
)

// Section crack positions are fixed so the surface markers and the micrograph
// / layer map share the same four fissures C1..C4.
type sectionCrack struct {
	id        string
	xFrac     float64
	depthUM   float64
	widthPx   int
	termLabel bool
}

// All four fissures stop inside the upper pigment (bottom boundary 55 um),
// i.e. depth < 30+25 = 55 um.
var sectionCracks = []sectionCrack{
	{id: "C1", xFrac: 0.15, depthUM: 48, widthPx: 6, termLabel: true},
	{id: "C2", xFrac: 0.38, depthUM: 37, widthPx: 4, termLabel: true},
	{id: "C3", xFrac: 0.62, depthUM: 44, widthPx: 5, termLabel: false},
	{id: "C4", xFrac: 0.85, depthUM: 33, widthPx: 4, termLabel: false},
}

// buildMajorCracks generates the four dominant fissures crossing the cut line.
func buildMajorCracks() []Crack {
	r := newRNG(20261130)
	out := make([]Crack, 0, len(sectionCracks))
	for _, sc := range sectionCracks {
		baseX := paintX + int(sc.xFrac*float64(paintW))
		pts := []Point{{X: baseX + r.intN(7) - 3, Y: paintY - 8}}
		steps := 26
		drift := 0.0
		for i := 1; i <= steps; i++ {
			y := paintY - 8 + (paintH+16)*i/steps
			drift += r.rangeF(-2.2, 2.2)
			drift *= 0.86
			x := baseX + int(math.Round(drift)) + r.intN(3) - 1
			pts = append(pts, Point{X: x, Y: y})
		}
		out = append(out, Crack{
			ID:        sc.id,
			WidthPx:   sc.widthPx,
			DepthFrac: sc.depthUM / thkTotal,
			Jagged:    pts,
			SurfaceX:  baseX,
			TermLabel: sc.termLabel,
		})
	}
	return out
}

// fineCrack is a short secondary fissure confined to the varnish.
type fineCrack struct {
	x, y     int
	length   int
	angle    float64
	segments int
}

func buildFineCracks() []fineCrack {
	r := newRNG(7770052)
	fines := make([]fineCrack, 0, 34)
	for i := 0; i < 34; i++ {
		fines = append(fines, fineCrack{
			x:        paintX + 20 + r.intN(paintW-40),
			y:        paintY + 24 + r.intN(paintH-48),
			length:   r.intN(46) + 26,
			angle:    r.rangeF(-0.9, 0.9) + float64(r.intN(4))*math.Pi/2,
			segments: r.intN(3) + 2,
		})
	}
	return fines
}

// crackIntersections returns the surface-x position where each major crack
// crosses the section cut, preserving C1..C4 order for cross-section mapping.
func crackIntersections(cracks []Crack) []Point {
	pts := make([]Point, len(cracks))
	for i, ck := range cracks {
		for j := 0; j+1 < len(ck.Jagged); j++ {
			a, b := ck.Jagged[j], ck.Jagged[j+1]
			if (a.Y <= sectionCutY && b.Y >= sectionCutY) || (b.Y <= sectionCutY && a.Y >= sectionCutY) {
				t := float64(sectionCutY-a.Y) / float64(b.Y-a.Y)
				pts[i] = Point{X: int(math.Round(float64(a.X) + t*float64(b.X-a.X))), Y: sectionCutY}
				break
			}
		}
	}
	return pts
}
