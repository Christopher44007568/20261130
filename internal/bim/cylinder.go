package bim

import (
	"math"

	"regtool/internal/geom"
)

func (p *Primitive) closestCylinder(q geom.Vec3) SurfacePoint {
	axis := geom.Vec3{}
	axis = axis.Set(p.Axis, 1)

	// Offset along the axis, clamped to the finite cylinder length.
	along := q.Sub(p.Center).Dot(axis)
	alongClamped := geom.Clamp(along, -p.HalfLen, p.HalfLen)
	axialPoint := p.Center.Add(axis.Scale(alongClamped))

	// Pure radial component: strip any axial overshoot so that cap queries
	// do not leak the beyond-cap distance into the in-plane offset.
	radial := q.Sub(p.Center)
	radial = radial.Sub(axis.Scale(radial.Dot(axis)))
	radialDist := radial.Norm()

	sign := 1.0
	if along < 0 {
		sign = -1
	}

	if math.Abs(along) <= p.HalfLen {
		// Within the finite length the side wall is the nearest feature,
		// including for interior points (project radially outward).
		if radialDist == 0 {
			return SurfacePoint{Point: axialPoint, Normal: axis.Scale(sign)}
		}
		radialN := radial.Scale(1 / radialDist)
		return SurfacePoint{
			Point:  axialPoint.Add(radialN.Scale(p.Radius)),
			Normal: radialN,
		}
	}

	// Beyond one of the end caps.
	capCenter := p.Center.Add(axis.Scale(alongClamped))
	if radialDist <= p.Radius {
		// Projects inside the cap disk: nearest point on the cap face.
		sign := 1.0
		if along < 0 {
			sign = -1
		}
		return SurfacePoint{Point: capCenter.Add(radial), Normal: axis.Scale(sign)}
	}

	// Outside the cap disk: snap to the rim circle.
	radialN := radial.Scale(1 / radialDist)
	rim := capCenter.Add(radialN.Scale(p.Radius))
	n := radialN.Add(axis.Scale(sign)).Normalized()
	return SurfacePoint{Point: rim, Normal: n}
}

// Model is the full BIM reference model.
type Model struct {
	Primitives []*Primitive
}

// ClosestPoint queries every solid and keeps the nearest result.
func (m *Model) ClosestPoint(q geom.Vec3) SurfacePoint {
	best := SurfacePoint{}
	bestDist := math.Inf(1)
	for _, pr := range m.Primitives {
		s := pr.ClosestPoint(q)
		if d := geom.Dist(q, s.Point); d < bestDist {
			bestDist, best = d, s
		}
	}
	return best
}

// Bounds returns the union bounding box of all solids.
func (m *Model) Bounds() (geom.Vec3, geom.Vec3) {
	min := geom.Vec3{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	max := geom.Vec3{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}
	grow := func(p geom.Vec3) {
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.Z < min.Z {
			min.Z = p.Z
		}
		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
		if p.Z > max.Z {
			max.Z = p.Z
		}
	}
	for _, pr := range m.Primitives {
		if pr.Kind == KindBox {
			grow(pr.Min)
			grow(pr.Max)
			continue
		}
		axis := geom.Vec3{}
		axis = axis.Set(pr.Axis, 1)
		for _, s := range []float64{-1, 1} {
			c := pr.Center.Add(axis.Scale(s * pr.HalfLen))
			for _, dx := range []float64{-pr.Radius, pr.Radius} {
				for _, dy := range []float64{-pr.Radius, pr.Radius} {
					o := geom.Vec3{}
					o = o.Set((pr.Axis+1)%3, dx)
					o = o.Set((pr.Axis+2)%3, dy)
					grow(c.Add(o))
				}
			}
		}
	}
	return min, max
}
