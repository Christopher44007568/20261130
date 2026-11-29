package main

import "math"

// Camera is a pure view transform: orbit geometry lives in the inertial
// frame, so rotating/zooming the camera never alters relative altitude.
type Camera struct {
	Pos            Vec3
	Fwd, Right, Up Vec3
	W, H           int
	scale          float64
}

func NewCamera(pos, target Vec3, fovDeg float64, w, h int) *Camera {
	fwd := target.Sub(pos).Norm()
	worldUp := V(0, 0, 1)
	right := fwd.Cross(worldUp)
	if right.Len() < 1e-9 {
		right = fwd.Cross(V(0, 1, 0))
	}
	right = right.Norm()
	up := right.Cross(fwd).Norm()
	return &Camera{
		Pos: pos, Fwd: fwd, Right: right, Up: up,
		W: w, H: h,
		scale: float64(h) / 2 / math.Tan(rad(fovDeg)/2),
	}
}

// Project maps a world point to screen coords; z is the camera-space depth.
func (c *Camera) Project(p Vec3) (sx, sy, z float64, ok bool) {
	d := p.Sub(c.Pos)
	z = d.Dot(c.Fwd)
	if z < 1e-4 {
		return 0, 0, z, false
	}
	x := d.Dot(c.Right)
	y := d.Dot(c.Up)
	return float64(c.W)/2 + x/z*c.scale, float64(c.H)/2 - y/z*c.scale, z, true
}

// Unproject reconstructs the world point from screen coords and depth.
// Used by the altitude-invariance self-check.
func (c *Camera) Unproject(sx, sy, z float64) Vec3 {
	x := (sx - float64(c.W)/2) / c.scale * z
	y := (float64(c.H)/2 - sy) / c.scale * z
	return c.Pos.Add(c.Right.Mul(x)).Add(c.Up.Mul(y)).Add(c.Fwd.Mul(z))
}

// Occluded reports whether the ray camera->p hits the Earth before p.
func (c *Camera) Occluded(p Vec3) bool {
	v := p.Sub(c.Pos)
	o := c.Pos // Earth centered at origin
	a := v.Dot(v)
	b := 2 * o.Dot(v)
	cc := o.Dot(o) - earthR*earthR
	disc := b*b - 4*a*cc
	if disc <= 0 {
		return false
	}
	t := (-b - math.Sqrt(disc)) / (2 * a)
	return t > 0 && t < 1
}
