package main

import "math"

// Vec3 is a point or direction in the cabinet coordinate system, in metres.
type Vec3 struct {
	X, Y, Z float64
}

func V(x, y, z float64) Vec3 { return Vec3{x, y, z} }

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(s float64) Vec3 {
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
func (a Vec3) Len2() float64 { return a.Dot(a) }
func (a Vec3) Len() float64  { return math.Sqrt(a.Len2()) }
func (a Vec3) Normalize() Vec3 {
	n := a.Len()
	if n < 1e-15 {
		return Vec3{}
	}
	return a.Mul(1 / n)
}
func (a Vec3) Lerp(b Vec3, t float64) Vec3 {
	return Vec3{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t, a.Z + (b.Z-a.Z)*t}
}
func (a Vec3) Distance(b Vec3) float64 { return a.Sub(b).Len() }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float64) float64 { return clamp(v, 0, 1) }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// segmentDistance returns the closest distance between two closed segments.
// It is the core primitive used for centreline-to-harness clearance checks.
func segmentDistance(p0, p1, q0, q1 Vec3) float64 {
	d1 := p1.Sub(p0)
	d2 := q1.Sub(q0)
	r := p0.Sub(q0)
	a := d1.Dot(d1)
	e := d2.Dot(d2)
	f := d2.Dot(r)
	eps := 1e-14

	var s, t float64
	switch {
	case a <= eps && e <= eps:
		return p0.Distance(q0)
	case a <= eps:
		s = 0
		t = clamp(f/e, 0, 1)
	case e <= eps:
		t = 0
		s = clamp(-d1.Dot(r)/a, 0, 1)
	default:
		c := d1.Dot(r)
		b := d1.Dot(d2)
		denom := a*e - b*b
		if math.Abs(denom) > eps {
			s = clamp((b*f-c*e)/denom, 0, 1)
		} else {
			s = 0
		}
		t = (b*s + f) / e
		if t < 0 {
			t = 0
			s = clamp(-c/a, 0, 1)
		} else if t > 1 {
			t = 1
			s = clamp((b-c)/a, 0, 1)
		}
	}
	return p0.Add(d1.Mul(s)).Distance(q0.Add(d2.Mul(t)))
}

func pointSegmentDistance(p, a, b Vec3) float64 {
	ab := b.Sub(a)
	den := ab.Len2()
	if den < 1e-15 {
		return p.Distance(a)
	}
	t := clamp(p.Sub(a).Dot(ab)/den, 0, 1)
	return p.Distance(a.Add(ab.Mul(t)))
}

func pointBoxDistance(p, min, max Vec3) float64 {
	cx := clamp(p.X, min.X, max.X)
	cy := clamp(p.Y, min.Y, max.Y)
	cz := clamp(p.Z, min.Z, max.Z)
	return p.Distance(V(cx, cy, cz))
}

func segmentBoxDistance(a, b, min, max Vec3) float64 {
	// A dense path is already sampled at a few millimetres. This helper keeps
	// box checks robust for a complete segment by subdividing it.
	best := math.Inf(1)
	const n = 16
	for i := 0; i <= n; i++ {
		p := a.Lerp(b, float64(i)/n)
		best = math.Min(best, pointBoxDistance(p, min, max))
	}
	return best
}
