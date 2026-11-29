package main

import "math"

// Guard is the curved turn guard (转弯护板): an arc plate just outside the
// belt edge, spanning the 90 degrees of the turn. A pallet entering the
// guard band (radius beyond R+Off within the turn's angular span) is
// passing through the guard.
type Guard struct {
	ArcC   Pt // arc centre
	R      float64
	Off    float64 // clearance beyond the arc where the guard plate sits
	A0, A1 float64 // angular span of the turn
}

// Guards returns the four turn guards of a rounded-rect loop.
func (p *Path) Guards(off float64) []Guard {
	gs := []Guard{}
	for _, sg := range p.Segs {
		if sg.Kind != 'A' {
			continue
		}
		gs = append(gs, Guard{ArcC: sg.C, R: sg.R, Off: off, A0: sg.A0, A1: sg.A1})
	}
	return gs
}

// Contains reports whether pt penetrates the guard plate: inside the turn's
// angular span and beyond the guard radius.
func (g Guard) Contains(pt Pt) bool {
	dx, dy := pt.X-g.ArcC.X, pt.Y-g.ArcC.Y
	if math.Hypot(dx, dy) <= g.R+g.Off {
		return false
	}
	a := math.Atan2(dy, dx)
	lo, hi := g.A0, g.A1
	if lo > hi {
		lo, hi = hi, lo
	}
	return a >= lo-1e-9 && a <= hi+1e-9
}

// Clearance returns how far pt is inside the guard radius (negative means
// penetration); only meaningful within the turn's angular span.
func (g Guard) Clearance(pt Pt) float64 {
	return g.R + g.Off - math.Hypot(pt.X-g.ArcC.X, pt.Y-g.ArcC.Y)
}

// InSpan reports whether pt lies within the turn's angular span.
func (g Guard) InSpan(pt Pt) bool {
	a := math.Atan2(pt.Y-g.ArcC.Y, pt.X-g.ArcC.X)
	lo, hi := g.A0, g.A1
	if lo > hi {
		lo, hi = hi, lo
	}
	return a >= lo && a <= hi
}
