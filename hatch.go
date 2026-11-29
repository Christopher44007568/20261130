package main

import "math"

// hatchSpacing is the distance between adjacent section lines.
const hatchSpacing = 7.0

// hatchRect draws 45-degree section lines clipped to an axis-aligned rect.
func hatchRect(c *Canvas, x, y, w, h float64) {
	// Lines of the form py = px + k, clipped against the rect.
	kMin := y - (x + w)
	kMax := (y + h) - x
	start := math.Ceil(kMin/hatchSpacing) * hatchSpacing
	for k := start; k <= kMax; k += hatchSpacing {
		// Intersect with left/right edges: px in [x, x+w], py = px + k.
		px1 := math.Max(x, y-k)
		px2 := math.Min(x+w, y+h-k)
		if px2 <= px1 {
			continue
		}
		c.Line(px1, px1+k, px2, px2+k,
			`stroke="#333333" stroke-width="0.8" opacity="0.6"`)
	}
}

// hatchAnnulus draws 45-degree section lines clipped to an annulus.
func hatchAnnulus(c *Canvas, cx, cy, rOuter, rInner float64) {
	// Lines perpendicular to direction (1,1): px + py = s, in local coords.
	diag := rOuter * math.Sqrt2
	start := math.Ceil(-diag/hatchSpacing) * hatchSpacing
	for s := start; s <= diag; s += hatchSpacing {
		drawChord(c, cx, cy, s, rOuter, rInner)
	}
}

// drawChord draws the part of the line ux+uy=s (local coords) that lies
// inside the outer circle but outside the inner circle.
func drawChord(c *Canvas, cx, cy, s, rOuter, rInner float64) {
	// Foot of perpendicular from origin to the line, direction d=(-1,1)/sqrt2.
	hx, hy := s/2, s/2
	d := math.Abs(s) / math.Sqrt2
	if d >= rOuter {
		return
	}
	tOut := math.Sqrt(rOuter*rOuter - d*d)
	dx, dy := -math.Sqrt2/2, math.Sqrt2/2
	segments := [][2]float64{{-tOut, tOut}}
	if d < rInner {
		tIn := math.Sqrt(rInner*rInner - d*d)
		segments = [][2]float64{{-tOut, -tIn}, {tIn, tOut}}
	}
	for _, seg := range segments {
		if seg[1]-seg[0] < 0.5 {
			continue
		}
		c.Line(cx+hx+seg[0]*dx, cy+hy+seg[0]*dy,
			cx+hx+seg[1]*dx, cy+hy+seg[1]*dy,
			`stroke="#333333" stroke-width="0.8" opacity="0.6"`)
	}
}
