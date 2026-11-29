package main

import "math"

// hole is a roughly elliptical missing region with a ragged boundary.
type hole struct {
	cx, cy float64
	rx, ry float64
	rot    float64
	seed   float64
	frayR  float64 // halo thickness beyond the hole edge, px
}

// crack is a thin tear following one of the weave directions.
type crack struct {
	x, y     float64 // start point in image coordinates
	length   float64
	angle    float64 // +/- 45 degrees, aligned to a yarn system
	width    float64
	segments []crackSeg
}

type crackSeg struct {
	dx, dy float64
	width  float64
}

// edgeWear marks small abrasions close to the fragment border.
type edgeWear struct {
	x, y   float64
	radius float64
}

// damageModel groups every defect used both by the renderer and by the
// independently computed damage mask.
type damageModel struct {
	holes  []hole
	cracks []crack
	wear   []edgeWear
}

func buildDamage(r *rng) *damageModel {
	d := &damageModel{}
	d.holes = []hole{
		{cx: 135, cy: 154, rx: 21, ry: 16, rot: 0.5, seed: 1.7, frayR: 7},
		{cx: 267, cy: 260, rx: 13, ry: 22, rot: -0.35, seed: 4.2, frayR: 6},
	}

	// Cracks radiate along the two weave diagonals. Jagged segmented
	// centre lines keep them tied to the yarn direction.
	angles := []float64{math.Pi / 4, -math.Pi / 4, 3 * math.Pi / 4, -3 * math.Pi / 4}
	for _, h := range d.holes {
		n := 3 + r.intN(2)
		for i := 0; i < n; i++ {
			a := angles[r.intN(len(angles))]
			length := 14 + r.float()*34
			start := r.rangeF(0.4, 1.0) * math.Min(h.rx, h.ry)
			sx := h.cx + math.Cos(a)*start
			sy := h.cy + math.Sin(a)*start
			segs := make([]crackSeg, 3+r.intN(3))
			used := 0.0
			for j := range segs {
				rest := length - used
				segLen := rest / float64(len(segs)-j) * r.rangeF(0.7, 1.3)
				jitter := r.rangeF(-0.22, 0.22)
				segs[j] = crackSeg{
					dx:    math.Cos(a+jitter) * segLen,
					dy:    math.Sin(a+jitter) * segLen,
					width: r.rangeF(0.7, 1.2),
				}
				used += segLen
			}
			d.cracks = append(d.cracks, crack{
				x: sx, y: sy, length: length, angle: a,
				width: r.rangeF(0.8, 1.3), segments: segs,
			})
		}
	}

	// Isolated cracks and abrasions away from the holes, including edge wear.
	for i := 0; i < 7; i++ {
		a := angles[r.intN(len(angles))]
		length := 8 + r.float()*20
		sx := r.float() * fragmentSize
		sy := r.float() * fragmentSize
		segs := make([]crackSeg, 3+r.intN(3))
		for j := range segs {
			segLen := length / float64(len(segs)) * r.rangeF(0.8, 1.2)
			segs[j] = crackSeg{
				dx:    math.Cos(a+r.rangeF(-0.15, 0.15)) * segLen,
				dy:    math.Sin(a+r.rangeF(-0.15, 0.15)) * segLen,
				width: r.rangeF(0.6, 1.0),
			}
		}
		d.cracks = append(d.cracks, crack{
			x: sx, y: sy, length: length, angle: a,
			width: 0.9, segments: segs,
		})
	}
	for i := 0; i < 9; i++ {
		side := r.intN(4)
		var x, y float64
		switch side {
		case 0:
			x, y = r.float()*fragmentSize, r.float()*10
		case 1:
			x, y = r.float()*fragmentSize, fragmentSize-r.float()*10
		case 2:
			x, y = r.float()*10, r.float()*fragmentSize
		default:
			x, y = fragmentSize-r.float()*10, r.float()*fragmentSize
		}
		d.wear = append(d.wear, edgeWear{x: x, y: y, radius: r.rangeF(1.5, 3.2)})
	}
	return d
}

// boundaryNoise gives each hole an irregular, frayed outline.
func boundaryNoise(angle, seed float64) float64 {
	return 0.16*math.Sin(angle*3.0+seed*2.1) +
		0.10*math.Sin(angle*7.0-seed*1.3) +
		0.06*math.Sin(angle*13.0+seed*4.7)
}

// holeMetric returns the normalised radius of a point inside a hole:
// 0 at the centre, 1 on the ragged edge, >1 outside.
func holeMetric(h hole, x, y float64) float64 {
	dx, dy := x-h.cx, y-h.cy
	cos, sin := math.Cos(h.rot), math.Sin(h.rot)
	px := (dx*cos + dy*sin) / h.rx
	py := (-dx*sin + dy*cos) / h.ry
	r := math.Hypot(px, py)
	a := math.Atan2(py, px)
	return r / (1 + boundaryNoise(a, h.seed))
}

// crackDistance returns the distance to the nearest crack centre line and
// whether the point is within any crack's extent.
func crackDistance(c crack, x, y float64) (float64, bool) {
	px, py := c.x, c.y
	best := math.Inf(1)
	for _, s := range c.segments {
		vx, vy := s.dx, s.dy
		len2 := vx*vx + vy*vy
		t := ((x-px)*vx + (y-py)*vy) / len2
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		qx, qy := px+vx*t, py+vy*t
		dist := math.Hypot(x-qx, y-qy)
		if dist < best {
			best = dist
		}
		px += vx
		py += vy
	}
	return best, best < c.width+2
}
