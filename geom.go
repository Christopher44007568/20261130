package main

import "math"

// Vec3 is a 3D vector/point.
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return a.Scale(1 / l)
}

// RGB is a linear 0..1 color.
type RGB struct{ R, G, B float64 }

func (c RGB) Scale(s float64) RGB { return RGB{c.R * s, c.G * s, c.B * s} }
func (c RGB) Mix(o RGB, t float64) RGB {
	return RGB{c.R + (o.R-c.R)*t, c.G + (o.G-c.G)*t, c.B + (o.B-c.B)*t}
}
func (c RGB) clamp() RGB {
	cl := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	return RGB{cl(c.R), cl(c.G), cl(c.B)}
}

// Tri is a render triangle. Cut marks a section-cap face (hatched fill).
// CutU/CutV hold the 2D coordinates of the vertices in the cut plane,
// used by the hatching pattern. Flat skips lighting (used for shadows).
type Tri struct {
	A, B, C    Vec3
	Color      RGB
	Cut        bool
	Flat       bool
	CutU, CutV [3]float64
}

// Solid is an axis-aligned box building element.
type Solid struct {
	Min, Max Vec3
	Color    RGB
}

// boxCorners returns the 8 corners of the box.
func (s Solid) boxCorners() [8]Vec3 {
	mn, mx := s.Min, s.Max
	return [8]Vec3{
		{mn.X, mn.Y, mn.Z}, {mx.X, mn.Y, mn.Z}, {mx.X, mx.Y, mn.Z}, {mn.X, mx.Y, mn.Z},
		{mn.X, mn.Y, mx.Z}, {mx.X, mn.Y, mx.Z}, {mx.X, mx.Y, mx.Z}, {mn.X, mx.Y, mx.Z},
	}
}

// boxEdges returns the 12 edges as corner index pairs.
func boxEdges() [12][2]int {
	return [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0}, // bottom
		{4, 5}, {5, 6}, {6, 7}, {7, 4}, // top
		{0, 4}, {1, 5}, {2, 6}, {3, 7}, // verticals
	}
}

// tris triangulates the box with outward-facing winding (CCW from outside).
func (s Solid) tris() []Tri {
	c := s.boxCorners()
	// each face: 4 corner indices, outward normal
	faces := [6][4]int{
		{0, 3, 2, 1}, // -Z
		{4, 5, 6, 7}, // +Z
		{0, 1, 5, 4}, // -Y
		{3, 7, 6, 2}, // +Y
		{0, 4, 7, 3}, // -X
		{1, 2, 6, 5}, // +X
	}
	out := make([]Tri, 0, 12)
	for _, f := range faces {
		out = append(out,
			Tri{A: c[f[0]], B: c[f[1]], C: c[f[2]], Color: s.Color},
			Tri{A: c[f[0]], B: c[f[2]], C: c[f[3]], Color: s.Color},
		)
	}
	return out
}
