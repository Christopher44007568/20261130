package main

import "math"

// Material describes an opaque surface. Reflect is the Fresnel F0 (normal
// incidence reflectivity); Rough drives glossy jitter of reflection rays.
type Material struct {
	Color    Vec3
	Reflect  float64
	Rough    float64
	Emissive Vec3
}

type Hit struct {
	T     float64
	P, N  Vec3
	Mat   Material
	Shape Shape
}

type Shape interface {
	Intersect(r Ray, tMin, tMax float64) (Hit, bool)
}

// ---- Sphere ----

type Sphere struct {
	C   Vec3
	R   float64
	Mat Material
}

func (s Sphere) Intersect(r Ray, tMin, tMax float64) (Hit, bool) {
	oc := r.Orig.Sub(s.C)
	a := r.Dir.Dot(r.Dir)
	halfB := oc.Dot(r.Dir)
	c := oc.Dot(oc) - s.R*s.R
	disc := halfB*halfB - a*c
	if disc < 0 {
		return Hit{}, false
	}
	sq := math.Sqrt(disc)
	t := (-halfB - sq) / a
	if t < tMin || t > tMax {
		t = (-halfB + sq) / a
		if t < tMin || t > tMax {
			return Hit{}, false
		}
	}
	p := r.At(t)
	return Hit{T: t, P: p, N: p.Sub(s.C).Mul(1 / s.R), Mat: s.Mat, Shape: s}, true
}

// ---- Axis-aligned box ----

type Box struct {
	Min, Max Vec3
	Mat      Material
}

func NewBox(center, half Vec3, m Material) Box {
	return Box{Min: center.Sub(half), Max: center.Add(half), Mat: m}
}

func (b Box) Intersect(r Ray, tMin, tMax float64) (Hit, bool) {
	tEnter, tExit := tMin, tMax
	axisIn, axisOut := -1, -1
	signIn, signOut := 0.0, 0.0
	for i := 0; i < 3; i++ {
		o, d := comp(r.Orig, i), comp(r.Dir, i)
		mn, mx := comp(b.Min, i), comp(b.Max, i)
		inv := 1 / d
		ta, tb := (mn-o)*inv, (mx-o)*inv
		sa, sb := -1.0, 1.0
		if ta > tb {
			ta, tb = tb, ta
			sa, sb = 1.0, -1.0
		}
		if ta > tEnter {
			tEnter, axisIn, signIn = ta, i, sa
		}
		if tb < tExit {
			tExit, axisOut, signOut = tb, i, sb
		}
		if tEnter > tExit {
			return Hit{}, false
		}
	}
	t, axis, sign := tEnter, axisIn, signIn
	if t < tMin || axis < 0 { // ray starts inside the box
		t, axis, sign = tExit, axisOut, signOut
	}
	if t < tMin || t > tMax || axis < 0 {
		return Hit{}, false
	}
	n := Vec3{}
	switch axis {
	case 0:
		n.X = sign
	case 1:
		n.Y = sign
	default:
		n.Z = sign
	}
	return Hit{T: t, P: r.At(t), N: n, Mat: b.Mat, Shape: b}, true
}

// ---- Double-sided quad (walls, ceiling, partition) ----

type Quad struct {
	Corner Vec3
	U, V   Vec3
	Mat    Material
	n      Vec3
	uu, uv float64
	vv, dn float64
}

func NewQuad(corner, u, v Vec3, m Material) Quad {
	q := Quad{Corner: corner, U: u, V: v, Mat: m}
	q.n = u.Cross(v).Norm()
	q.uu, q.uv, q.vv = u.Dot(u), u.Dot(v), v.Dot(v)
	q.dn = q.uu*q.vv - q.uv*q.uv
	return q
}

func (q Quad) Intersect(r Ray, tMin, tMax float64) (Hit, bool) {
	dn := r.Dir.Dot(q.n)
	if math.Abs(dn) < 1e-9 {
		return Hit{}, false
	}
	t := q.Corner.Sub(r.Orig).Dot(q.n) / dn
	if t < tMin || t > tMax {
		return Hit{}, false
	}
	w := r.At(t).Sub(q.Corner)
	wu, wv := w.Dot(q.U), w.Dot(q.V)
	a := (wu*q.vv - wv*q.uv) / q.dn
	b := (wv*q.uu - wu*q.uv) / q.dn
	if a < 0 || a > 1 || b < 0 || b > 1 {
		return Hit{}, false
	}
	n := q.n
	if dn > 0 {
		n = n.Neg()
	}
	return Hit{T: t, P: r.At(t), N: n, Mat: q.Mat, Shape: q}, true
}

// ---- Scene ----

type Light struct {
	Pos       Vec3
	Color     Vec3
	Intensity float64
}

type Scene struct {
	Shapes []Shape
	Lights []Light
}

// Intersect returns the nearest hit along the ray. Because reflected rays are
// tested against every shape (walls included), a wall always occludes whatever
// lies behind it: reflections can never leak through geometry.
func (s *Scene) Intersect(r Ray, tMin, tMax float64) (Hit, bool) {
	best := tMax
	var bh Hit
	found := false
	for _, sh := range s.Shapes {
		if h, ok := sh.Intersect(r, tMin, best); ok {
			best, bh, found = h.T, h, true
		}
	}
	return bh, found
}

func (s *Scene) Occluded(r Ray, tMax float64) bool {
	for _, sh := range s.Shapes {
		if _, ok := sh.Intersect(r, 1e-4, tMax); ok {
			return true
		}
	}
	return false
}
