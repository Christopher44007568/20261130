package main

import "math"

// Vec3 is a 3D vector used for geometry, rays and camera frames.
type Vec3 struct {
	X, Y, Z float64
}

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3      { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		v.Y*o.Z - v.Z*o.Y,
		v.Z*o.X - v.X*o.Z,
		v.X*o.Y - v.Y*o.X,
	}
}
func (v Vec3) Length() float64 { return math.Sqrt(v.Dot(v)) }
func (v Vec3) Normalize() Vec3 {
	n := v.Length()
	if n < 1e-12 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

// AABB is an axis-aligned bounding box used for ray acceleration.
type AABB struct {
	Min, Max Vec3
}

func (b AABB) Expand(p Vec3) AABB {
	return AABB{
		Min: Vec3{math.Min(b.Min.X, p.X), math.Min(b.Min.Y, p.Y), math.Min(b.Min.Z, p.Z)},
		Max: Vec3{math.Max(b.Max.X, p.X), math.Max(b.Max.Y, p.Y), math.Max(b.Max.Z, p.Z)},
	}
}

// Intersect reports the entry/exit parametric distances of ray r (slab test).
func (b AABB) Intersect(origin, invDir Vec3) (tmin, tmax float64, ok bool) {
	tmin, tmax = 0, math.Inf(1)
	check := func(o, d, lo, hi float64) bool {
		if math.Abs(d) < 1e-12 {
			return o >= lo && o <= hi
		}
		t1 := (lo - o) * d
		t2 := (hi - o) * d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tmin {
			tmin = t1
		}
		if t2 < tmax {
			tmax = t2
		}
		return tmax >= tmin
	}
	if !check(origin.X, invDir.X, b.Min.X, b.Max.X) ||
		!check(origin.Y, invDir.Y, b.Min.Y, b.Max.Y) ||
		!check(origin.Z, invDir.Z, b.Min.Z, b.Max.Z) {
		return 0, 0, false
	}
	return tmin, tmax, true
}

func clampf(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
