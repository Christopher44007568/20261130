package main

import "math"

// buildRelief generates the normalized (0..1) relief heightmap for the slab.
// Local coords: u in [-1,1], v in [-aspect,aspect], y pointing down.
func buildRelief(w, h int) []float64 {
	hm := make([]float64, w*h)
	aspect := float64(h) / float64(w)
	maxH := 0.0
	for y := 0; y < h; y++ {
		v := (float64(y)+0.5)/float64(w)*2 - aspect
		for x := 0; x < w; x++ {
			u := (float64(x)+0.5)/float64(w)*2 - 1
			hv := reliefAt(u, v, aspect)
			hm[y*w+x] = hv
			if hv > maxH {
				maxH = hv
			}
		}
	}
	if maxH > 0 {
		for i := range hm {
			hm[i] /= maxH
		}
	}
	return hm
}

func reliefAt(u, v, aspect float64) float64 {
	h := 0.0

	// Stone grain and large-scale unevenness of the slab face.
	h += 0.020 * (fbm(u*9.0, v*9.0) - 0.5)
	h += 0.010 * (fbm(u*2.2+40.0, v*2.2+7.0) - 0.5)

	// Frame: raised band near the slab edge with a groove on its inner side.
	t := math.Max(math.Abs(u), math.Abs(v)/aspect)
	h += 0.34 * smoothstep(0.845, 0.885, t) * (1 - smoothstep(0.955, 0.995, t))
	h -= 0.05 * ridge(t, 0.828, 0.016)

	// Moon disc with carved crescent and a surrounding ring.
	dm := math.Hypot(u, v+1.12)
	h += 0.44 * smoothstep(0.27, 0.235, dm)
	h += 0.06 * ridge(dm, 0.345, 0.020)
	dc := math.Hypot(u-0.09, v+1.10)
	h -= 0.26 * smoothstep(0.19, 0.165, dc) * smoothstep(0.30, 0.24, dm)

	// Cloud band: a low drift strip with drifting blobs and curled ends.
	h += 0.11 * dome((v+0.745)/0.13) * smoothstep(0.92, 0.70, math.Abs(u))
	type blob struct{ x, y, rx, ry, h float64 }
	clouds := []blob{
		{-0.66, -0.78, 0.20, 0.085, 0.24}, {-0.42, -0.71, 0.22, 0.095, 0.27},
		{-0.15, -0.68, 0.17, 0.080, 0.23}, {0.15, -0.68, 0.17, 0.080, 0.23},
		{0.42, -0.71, 0.22, 0.095, 0.27}, {0.66, -0.78, 0.20, 0.085, 0.24},
	}
	ch := 0.0
	for _, b := range clouds {
		de := math.Hypot((u-b.x)/b.rx, (v-b.y)/b.ry)
		ch = smax(ch, b.h*dome(de), 0.08)
	}
	h += ch
	for _, sx := range []float64{-0.86, 0.86} {
		d := math.Hypot(u-sx, v+0.84)
		h += 0.13 * ridge(d, 0.075, 0.035)
	}

	h += lotusHeight(u, v)
	h += stemHeight(u, v, -1)
	h += stemHeight(u, v, 1)
	h += padHeight(u, v, -0.48, 1.12, -0.30)
	h += padHeight(u, v, 0.48, 1.12, 0.30)

	// Wave arcs rising from the bottom, plus two small curls.
	dw := math.Hypot(u, v-2.90)
	for _, r := range []float64{1.15, 1.35, 1.55, 1.75} {
		h += 0.085 * ridge(dw, r, 0.022)
	}
	for _, sx := range []float64{-0.52, 0.52} {
		d := math.Hypot(u-sx, v-1.46)
		h += 0.045 * ridge(d, 0.075, 0.022)
		h += 0.04 * ridge(d, 0.150, 0.020)
	}

	return math.Max(h, 0)
}

// lotusHeight builds the two petal rings and the seed pod.
func lotusHeight(u, v float64) float64 {
	const cx, cy = 0.0, 0.10
	px, py := u-cx, v-cy
	h := 0.0
	// Raised base disc so petal valleys never drop to the slab floor.
	d0 := math.Hypot(px, py)
	h = 0.16 * smoothstep(0.66, 0.56, d0)
	petalRing := func(n int, offset, b0, pw, pl, ph float64) {
		ring := 0.0
		for i := 0; i < n; i++ {
			th := -math.Pi/2 + offset + float64(i)*2*math.Pi/float64(n)
			dx, dy := math.Cos(th), math.Sin(th)
			a := -dx*py + dy*px // across petal
			b := dx*px + dy*py  // along petal
			de := math.Hypot(a/pw, (b-b0)/pl)
			prof := dome(de)
			petal := ph * prof
			petal -= 0.04 * math.Exp(-a*a/0.0008) * prof // midrib crease
			ring = smax(ring, petal, 0.06)
		}
		h = smax(h, ring, 0.08)
	}
	petalRing(12, 0, 0.40, 0.195, 0.36, 0.34)
	petalRing(8, math.Pi/8, 0.22, 0.160, 0.26, 0.42)

	// Seed pod: low dome with drilled seed holes.
	d := math.Hypot(px, py)
	if d < 0.16 {
		h = smax(h, 0.50*(0.45+0.55*math.Cos(d/0.16*math.Pi/2)), 0.06)
	}
	for i := 0; i < 7; i++ {
		sx, sy := 0.0, 0.0
		if i > 0 {
			ang := float64(i-1) * math.Pi / 3
			sx, sy = 0.075*math.Cos(ang), 0.075*math.Sin(ang)
		}
		ds := math.Hypot(px-sx, py-sy)
		h -= 0.09 * bump(ds/0.024)
	}
	return h
}

// stemHeight is a curved stem from the flower base down to a lily pad.
func stemHeight(u, v, side float64) float64 {
	h := 0.0
	prevX, prevY := 0.0, 0.16
	for i := 1; i <= 60; i++ {
		t := float64(i) / 60
		x := side * 0.44 * t * t
		y := 0.16 + 0.92*t
		d := segDist(u, v, prevX, prevY, x, y)
		h = smax(h, 0.13*dome(d/0.032), 0.02)
		prevX, prevY = x, y
	}
	return h
}

// padHeight builds a lily pad: tilted ellipse with rim, notch and veins.
func padHeight(u, v, cx, cy, rot float64) float64 {
	ca, sa := math.Cos(rot), math.Sin(rot)
	lx := ca*(u-cx) + sa*(v-cy)
	ly := -sa*(u-cx) + ca*(v-cy)
	de := math.Hypot(lx/0.30, ly/0.155)
	if de > 1.3 {
		return 0
	}
	pad := 0.22 * dome(de*0.9)
	pad += 0.05 * ridge(de, 0.93, 0.05)
	// Notch wedge pointing toward the slab centre-bottom.
	ang := math.Atan2(v-cy, u-cx)
	ang0 := math.Atan2(1.45-cy, -cx)
	diff := math.Abs(math.Remainder(ang-ang0, 2*math.Pi))
	pad *= 1 - smoothstep(0.30, 0.10, diff)*smoothstep(0.35, 0.65, de)
	// Radial veins.
	if de < 0.95 {
		for k := 0; k < 7; k++ {
			va := ang0 + 0.60 + float64(k)*0.62
			dx, dy := math.Cos(va), math.Sin(va)
			rx, ry := u-cx, v-cy
			along := rx*dx + ry*dy
			if along < 0.03 || along > 0.30 {
				continue
			}
			perp := math.Abs(-rx*dy + ry*dx)
			pad -= 0.022 * ridge(perp, 0, 0.009) * smoothstep(0.03, 0.08, along)
		}
	}
	return pad
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := clamp(((px-ax)*dx+(py-ay)*dy)/(dx*dx+dy*dy), 0, 1)
	return math.Hypot(px-ax-t*dx, py-ay-t*dy)
}
