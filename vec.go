package main

import "math"

const radiansPerDegree = math.Pi / 180

type Vec3 struct {
	X, Y, Z float64
}

func V(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (a Vec3) Add(b Vec3) Vec3 {
	return V(a.X+b.X, a.Y+b.Y, a.Z+b.Z)
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return V(a.X-b.X, a.Y-b.Y, a.Z-b.Z)
}

func (a Vec3) Scale(s float64) Vec3 {
	return V(a.X*s, a.Y*s, a.Z*s)
}

func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func (a Vec3) Cross(b Vec3) Vec3 {
	return V(
		a.Y*b.Z-a.Z*b.Y,
		a.Z*b.X-a.X*b.Z,
		a.X*b.Y-a.Y*b.X,
	)
}

func (a Vec3) Len() float64 {
	return math.Sqrt(a.Dot(a))
}

func (a Vec3) Unit() Vec3 {
	n := a.Len()
	if n == 0 {
		return Vec3{}
	}
	return a.Scale(1 / n)
}

func mix(a, b Vec3, t float64) Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

type Color struct {
	R, G, B float64
}

func C(r, g, b float64) Color {
	return Color{R: r, G: g, B: b}
}

func (c Color) Add(d Color) Color {
	return C(c.R+d.R, c.G+d.G, c.B+d.B)
}

func (c Color) Scale(s float64) Color {
	return C(c.R*s, c.G*s, c.B*s)
}

func (c Color) Mul(d Color) Color {
	return C(c.R*d.R, c.G*d.G, c.B*d.B)
}

func (c Color) Mix(d Color, t float64) Color {
	return C(
		c.R+(d.R-c.R)*t,
		c.G+(d.G-c.G)*t,
		c.B+(d.B-c.B)*t,
	)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
