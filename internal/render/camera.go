package render

import (
	"math"

	"terrainrelief/internal/terrain"
)

type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3    { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3    { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) Length() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Normalize() Vec3 {
	l := a.Length()
	if l == 0 {
		return a
	}
	return a.Mul(1 / l)
}
func (a Vec3) Lerp(b Vec3, t float64) Vec3 { return a.Add(b.Sub(a).Mul(t)) }

type Camera struct {
	Eye, Target, Up Vec3
	FovY            float64
	OrthoHeight     float64
	Orthographic    bool
}

func TopCamera() Camera {
	return Camera{
		Eye:          Vec3{0, 18000, 0},
		Target:       Vec3{0, 0, 0},
		Up:           Vec3{0, 0, 1},
		OrthoHeight:  terrain.WorldDepth,
		Orthographic: true,
	}
}

func ObliqueCamera() Camera {
	return Camera{
		Eye:    Vec3{0, 4300, -12300},
		Target: Vec3{0, 540, 700},
		Up:     Vec3{0, 0, 1},
		FovY:   40 * math.Pi / 180,
	}
}

func (c Camera) basis() (right, up, front Vec3) {
	front = c.Target.Sub(c.Eye).Normalize()
	right = c.Up.Cross(front).Normalize()
	up = front.Cross(right).Normalize()
	return
}

func (c Camera) Ray(px, py, width, height float64) (origin, direction Vec3) {
	right, up, front := c.basis()
	ndcX := (px+0.5)/width*2 - 1
	ndcY := 1 - (py+0.5)/height*2
	aspect := width / height
	if c.Orthographic {
		halfH := c.OrthoHeight / 2
		halfW := halfH * aspect
		origin = c.Eye.Add(right.Mul(ndcX * halfW)).Add(up.Mul(ndcY * halfH))
		return origin, front
	}
	t := math.Tan(c.FovY / 2)
	dir := front.Add(right.Mul(ndcX * t * aspect)).Add(up.Mul(ndcY * t)).Normalize()
	return c.Eye, dir
}

func (c Camera) PlanePoint(x, y, width, height float64) (Vec3, bool) {
	o, d := c.Ray(x, y, width, height)
	if math.Abs(d.Y) < 1e-9 {
		return Vec3{}, false
	}
	t := -o.Y / d.Y
	if t <= 0 {
		return Vec3{}, false
	}
	return o.Add(d.Mul(t)), true
}

type projectedVertex struct {
	sx, sy float64
	z      float64
	ok     bool
	v      terrain.Vertex
}

func (c Camera) project(v terrain.Vertex, width, height int) projectedVertex {
	right, up, front := c.basis()
	rel := Vec3{v.X, v.Y, v.Z}.Sub(c.Eye)
	cx := rel.Dot(right)
	cy := rel.Dot(up)
	cz := rel.Dot(front)
	p := projectedVertex{z: cz, v: v}
	if cz <= 0.05 {
		return p
	}
	aspect := float64(width) / float64(height)
	if c.Orthographic {
		halfH := c.OrthoHeight / 2
		halfW := halfH * aspect
		p.sx = (cx/halfW*0.5 + 0.5) * float64(width)
		p.sy = (0.5 - cy/halfH*0.5) * float64(height)
		p.ok = true
		return p
	}
	t := math.Tan(c.FovY / 2)
	p.sx = (cx/(cz*t*aspect)*0.5 + 0.5) * float64(width)
	p.sy = (0.5 - cy/(cz*t)*0.5) * float64(height)
	p.ok = true
	return p
}
