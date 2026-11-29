package main

import "math"

// Vec3 is a 3D vector / RGB color.
type Vec3 struct{ X, Y, Z float64 }

func V(x, y, z float64) Vec3 { return Vec3{X: x, Y: y, Z: z} }

func (a Vec3) Add(b Vec3) Vec3    { return V(a.X+b.X, a.Y+b.Y, a.Z+b.Z) }
func (a Vec3) Sub(b Vec3) Vec3    { return V(a.X-b.X, a.Y-b.Y, a.Z-b.Z) }
func (a Vec3) Mul(s float64) Vec3 { return V(a.X*s, a.Y*s, a.Z*s) }
func (a Vec3) MulV(b Vec3) Vec3   { return V(a.X*b.X, a.Y*b.Y, a.Z*b.Z) }
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return V(a.Y*b.Z-a.Z*b.Y, a.Z*b.X-a.X*b.Z, a.X*b.Y-a.Y*b.X)
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3   { return a.Mul(1 / a.Len()) }
func (a Vec3) Neg() Vec3    { return V(-a.X, -a.Y, -a.Z) }

func comp(v Vec3, i int) float64 {
	switch i {
	case 0:
		return v.X
	case 1:
		return v.Y
	}
	return v.Z
}

// reflectVec mirrors direction d about unit normal n.
func reflectVec(d, n Vec3) Vec3 { return d.Sub(n.Mul(2 * d.Dot(n))) }

type Ray struct{ Orig, Dir Vec3 }

func (r Ray) At(t float64) Vec3 { return r.Orig.Add(r.Dir.Mul(t)) }

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func mixVec(a, b Vec3, t float64) Vec3 { return a.Mul(1 - t).Add(b.Mul(t)) }

// Rng is a deterministic per-scanline xorshift RNG so renders are reproducible.
type Rng struct{ s uint64 }

func NewRng(seed uint64) *Rng {
	if seed == 0 {
		seed = 0x9E3779B97F4A7C15
	}
	return &Rng{s: seed}
}

func (r *Rng) Next() uint64 {
	r.s ^= r.s << 13
	r.s ^= r.s >> 7
	r.s ^= r.s << 17
	return r.s
}

func (r *Rng) Float() float64 { return float64(r.Next()>>11) * (1.0 / (1 << 53)) }
