package bim

import (
	"math"

	"regtool/internal/geom"
)

// PrimitiveKind identifies a BIM solid type.
type PrimitiveKind int

const (
	KindBox PrimitiveKind = iota
	KindCylinder
)

// Primitive is an axis-aligned BIM solid. Cylinders are axis-aligned with
// the X, Y or Z axis; boxes are axis-aligned as well. The demo BIM model is
// built from such parametric solids, which is enough to describe slabs,
// walls, equipment housings and straight pipe segments.
type Primitive struct {
	Name  string
	Kind  PrimitiveKind
	Color [3]float64 // linear RGB in 0..1

	// Box data.
	Min geom.Vec3
	Max geom.Vec3

	// Cylinder data.
	Axis    int       // 0=X, 1=Y, 2=Z
	Center  geom.Vec3 // center of the cylinder
	Radius  float64
	HalfLen float64 // half length along Axis
}

// SurfacePoint is the result of a closest-point query on a solid.
type SurfacePoint struct {
	Point  geom.Vec3
	Normal geom.Vec3
}

func clampVec(v, lo, hi geom.Vec3) geom.Vec3 {
	return geom.Vec3{
		X: geom.Clamp(v.X, lo.X, hi.X),
		Y: geom.Clamp(v.Y, lo.Y, hi.Y),
		Z: geom.Clamp(v.Z, lo.Z, hi.Z),
	}
}

// ClosestPoint returns the nearest point on the solid surface and its
// outward unit normal.
func (p *Primitive) ClosestPoint(q geom.Vec3) SurfacePoint {
	if p.Kind == KindBox {
		return p.closestBox(q)
	}
	return p.closestCylinder(q)
}

func (p *Primitive) closestBox(q geom.Vec3) SurfacePoint {
	c := clampVec(q, p.Min, p.Max)
	if c != q {
		// q is outside the box: the clamped point is on the surface.
		d := q.Sub(c)
		n := d.Normalized()
		if n.Norm2() == 0 {
			n = boxFaceNormal(c, p.Min, p.Max)
		}
		return SurfacePoint{Point: c, Normal: n}
	}
	// q is inside: nearest surface is the closest face.
	d := geom.Vec3{
		X: math.Min(q.X-p.Min.X, p.Max.X-q.X),
		Y: math.Min(q.Y-p.Min.Y, p.Max.Y-q.Y),
		Z: math.Min(q.Z-p.Min.Z, p.Max.Z-q.Z),
	}
	switch {
	case d.X <= d.Y && d.X <= d.Z:
		if q.X-p.Min.X < p.Max.X-q.X {
			return SurfacePoint{geom.Vec3{X: p.Min.X, Y: q.Y, Z: q.Z}, geom.Vec3{X: -1}}
		}
		return SurfacePoint{geom.Vec3{X: p.Max.X, Y: q.Y, Z: q.Z}, geom.Vec3{X: 1}}
	case d.Y <= d.Z:
		if q.Y-p.Min.Y < p.Max.Y-q.Y {
			return SurfacePoint{geom.Vec3{X: q.X, Y: p.Min.Y, Z: q.Z}, geom.Vec3{Y: -1}}
		}
		return SurfacePoint{geom.Vec3{X: q.X, Y: p.Max.Y, Z: q.Z}, geom.Vec3{Y: 1}}
	default:
		if q.Z-p.Min.Z < p.Max.Z-q.Z {
			return SurfacePoint{geom.Vec3{X: q.X, Y: q.Y, Z: p.Min.Z}, geom.Vec3{Z: -1}}
		}
		return SurfacePoint{geom.Vec3{X: q.X, Y: q.Y, Z: p.Max.Z}, geom.Vec3{Z: 1}}
	}
}

func boxFaceNormal(c, min, max geom.Vec3) geom.Vec3 {
	eps := 1e-9
	if math.Abs(c.X-min.X) < eps {
		return geom.Vec3{X: -1}
	}
	if math.Abs(c.X-max.X) < eps {
		return geom.Vec3{X: 1}
	}
	if math.Abs(c.Y-min.Y) < eps {
		return geom.Vec3{Y: -1}
	}
	if math.Abs(c.Y-max.Y) < eps {
		return geom.Vec3{Y: 1}
	}
	if math.Abs(c.Z-min.Z) < eps {
		return geom.Vec3{Z: -1}
	}
	return geom.Vec3{Z: 1}
}
