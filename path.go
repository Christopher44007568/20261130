package main

import "math"

// Pt is a 2D point in millimetres, origin at top-left of the layout, y down.
type Pt struct{ X, Y float64 }

// Seg is one path element: either a straight line or a quarter-circle arc.
type Seg struct {
	Kind   rune // 'L' line, 'A' arc
	P0, P1 Pt   // line endpoints; for arc: start/end points on the arc
	C      Pt   // arc centre
	R      float64
	A0, A1 float64 // arc start/end angles (radians)
	Len    float64
}

// Path is a closed conveyor loop with straights and 90-degree turns.
type Path struct {
	Segs  []Seg
	Total float64
}

// roundedRect builds a closed loop: rectangle (x0,y0)-(x1,y1) with corner
// radius r. Travel direction is clockwise (y-down coordinates).
func roundedRect(x0, y0, x1, y1, r float64) *Path {
	segs := []Seg{}
	line := func(a, b Pt) {
		segs = append(segs, Seg{Kind: 'L', P0: a, P1: b, Len: math.Hypot(b.X-a.X, b.Y-a.Y)})
	}
	arc := func(c Pt, r, a0, a1 float64) {
		segs = append(segs, Seg{
			Kind: 'A', C: c, R: r, A0: a0, A1: a1,
			P0:  Pt{c.X + r*math.Cos(a0), c.Y + r*math.Sin(a0)},
			P1:  Pt{c.X + r*math.Cos(a1), c.Y + r*math.Sin(a1)},
			Len: r * math.Abs(a1-a0),
		})
	}
	// top edge left->right, right edge down, bottom right->left, left edge up.
	line(Pt{x0 + r, y0}, Pt{x1 - r, y0})
	arc(Pt{x1 - r, y0 + r}, r, -math.Pi/2, 0)
	line(Pt{x1, y0 + r}, Pt{x1, y1 - r})
	arc(Pt{x1 - r, y1 - r}, r, 0, math.Pi/2)
	line(Pt{x1 - r, y1}, Pt{x0 + r, y1})
	arc(Pt{x0 + r, y1 - r}, r, math.Pi/2, math.Pi)
	line(Pt{x0, y1 - r}, Pt{x0, y0 + r})
	arc(Pt{x0 + r, y0 + r}, r, math.Pi, 3*math.Pi/2)
	p := &Path{Segs: segs}
	for _, s := range segs {
		p.Total += s.Len
	}
	return p
}

// At returns the point and heading angle at arc distance s (wraps around).
func (p *Path) At(s float64) (Pt, float64) {
	s = math.Mod(s, p.Total)
	if s < 0 {
		s += p.Total
	}
	for _, sg := range p.Segs {
		if s <= sg.Len {
			if sg.Kind == 'L' {
				t := s / sg.Len
				pt := Pt{sg.P0.X + (sg.P1.X-sg.P0.X)*t, sg.P0.Y + (sg.P1.Y-sg.P0.Y)*t}
				return pt, math.Atan2(sg.P1.Y-sg.P0.Y, sg.P1.X-sg.P0.X)
			}
			a := sg.A0 + (sg.A1-sg.A0)*(s/sg.Len)
			pt := Pt{sg.C.X + sg.R*math.Cos(a), sg.C.Y + sg.R*math.Sin(a)}
			return pt, a + math.Pi/2 // tangent, clockwise travel
		}
		s -= sg.Len
	}
	last := p.Segs[len(p.Segs)-1]
	return last.P1, 0
}
