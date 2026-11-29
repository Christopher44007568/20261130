package main

import "math"

// Vec3 is a 3D vector used for points, directions and colors' spatial math.
type Vec3 struct {
	X, Y, Z float64
}

func V(x, y, z float64) Vec3 { return Vec3{x, y, z} }

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }

func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return a.Scale(1 / l)
}

func (a Vec3) Dist(b Vec3) float64 { return a.Sub(b).Len() }

// OrthoBasis builds two unit vectors perpendicular to axis w.
func OrthoBasis(w Vec3) (u, v Vec3) {
	w = w.Norm()
	ref := Vec3{0, 0, 1}
	if math.Abs(w.Z) > 0.9 {
		ref = Vec3{1, 0, 0}
	}
	u = w.Cross(ref).Norm()
	v = w.Cross(u).Norm()
	return u, v
}

// Color is an RGBA color with float components in [0,1].
type Color struct {
	R, G, B, A float64
}

func RGB(r, g, b float64) Color { return Color{r, g, b, 1} }

func (c Color) Scale(s float64) Color { return Color{c.R * s, c.G * s, c.B * s, c.A} }

func (c Color) Mul(o Color) Color {
	return Color{c.R * o.R, c.G * o.G, c.B * o.B, c.A * o.A}
}

// Lerp blends c toward o by t (0 keeps c, 1 gives o).
func (c Color) Lerp(o Color, t float64) Color {
	return Color{
		c.R + (o.R-c.R)*t,
		c.G + (o.G-c.G)*t,
		c.B + (o.B-c.B)*t,
		c.A + (o.A-c.A)*t,
	}
}

// Over composites c over dst ("source over" with precomputed alpha).
func (c Color) Over(dst Color) Color {
	outA := c.A + dst.A*(1-c.A)
	if outA < 1e-9 {
		return Color{}
	}
	return Color{
		(c.R*c.A + dst.R*dst.A*(1-c.A)) / outA,
		(c.G*c.A + dst.G*dst.A*(1-c.A)) / outA,
		(c.B*c.A + dst.B*dst.A*(1-c.A)) / outA,
		outA,
	}
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
