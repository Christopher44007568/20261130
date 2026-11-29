package main

import "math"

type Vec2 struct{ X, Y float64 }

func (a Vec2) Add(b Vec2) Vec2      { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Dot(b Vec2) float64   { return a.X*b.X + a.Y*b.Y }
func (a Vec2) Len() float64         { return math.Hypot(a.X, a.Y) }
func (a Vec2) Norm() Vec2 {
	l := a.Len()
	if l == 0 {
		return Vec2{}
	}
	return a.Scale(1 / l)
}
func (a Vec2) Perp() Vec2 { return Vec2{-a.Y, a.X} }

type SegKind int

const (
	KindWall SegKind = iota
	KindFloor
	KindCeil
	KindTread
	KindRiser
	KindSoffit
	KindWindow
)

type Segment struct {
	A, B Vec2
	Rho  float64
	Emit float64
	Kind SegKind
}

func (s Segment) Dir() Vec2    { return s.B.Sub(s.A).Norm() }
func (s Segment) Normal() Vec2 { return s.Dir().Perp() }
func (s Segment) Mid() Vec2    { return s.A.Add(s.B).Scale(0.5) }
func (s Segment) Len() float64 { return s.B.Sub(s.A).Len() }

// newSeg builds a segment whose normal points toward want.
func newSeg(a, b Vec2, want Vec2, rho, emit float64, kind SegKind) Segment {
	s := Segment{A: a, B: b, Rho: rho, Emit: emit, Kind: kind}
	if s.Normal().Dot(want) < 0 {
		s.A, s.B = s.B, s.A
	}
	return s
}

// raySeg intersects ray p+t*d (d normalized) with segment, returns t.
func raySeg(p, d Vec2, s Segment) (float64, bool) {
	e := s.B.Sub(s.A)
	den := d.X*e.Y - d.Y*e.X
	if math.Abs(den) < 1e-12 {
		return 0, false
	}
	f := s.A.Sub(p)
	t := (f.X*e.Y - f.Y*e.X) / den
	u := (f.X*d.Y - f.Y*d.X) / den
	if t > 1e-9 && u >= 0 && u <= 1 {
		return t, true
	}
	return 0, false
}

// occluded reports whether the open segment p->q is blocked by segs,
// ignoring the two parent segment indices.
func occluded(p, q Vec2, segs []Segment, ignoreA, ignoreB int) bool {
	d := q.Sub(p)
	dist := d.Len()
	if dist < 1e-9 {
		return true
	}
	dir := d.Scale(1 / dist)
	for i, s := range segs {
		if i == ignoreA || i == ignoreB {
			continue
		}
		if t, ok := raySeg(p, dir, s); ok && t < dist-1e-6 {
			return true
		}
	}
	return false
}
