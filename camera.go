package main

import "math"

type Camera struct {
	Eye, Target, WorldUp Vec3
	FovY                 float64
	Width, Height        int
	right, up, forward   Vec3
	focal                float64
}

func NewCamera(eye, target, worldUp Vec3, fovYDeg float64, width, height int) Camera {
	c := Camera{
		Eye:     eye,
		Target:  target,
		WorldUp: worldUp,
		FovY:    fovYDeg,
		Width:   width,
		Height:  height,
	}
	c.forward = target.Sub(eye).Normalize()
	c.right = c.forward.Cross(worldUp).Normalize()
	c.up = c.right.Cross(c.forward)
	c.focal = float64(height) / (2 * math.Tan(fovYDeg*math.Pi/360))
	return c
}

func (c Camera) WithSize(width, height int) Camera {
	out := c
	out.Width = width
	out.Height = height
	out.focal = float64(height) / (2 * math.Tan(c.FovY*math.Pi/360))
	return out
}

type viewVertex struct {
	P, N Vec3
	U, V float64
	X, Y float64
	Z    float64
}

func (c Camera) toView(p Vec3) Vec3 {
	d := p.Sub(c.Eye)
	return Vec3{
		X: d.Dot(c.right),
		Y: d.Dot(c.up),
		Z: d.Dot(c.forward),
	}
}

func (c Camera) toScreen(v Vec3) (float64, float64) {
	return float64(c.Width)/2 + c.focal*v.X/v.Z,
		float64(c.Height)/2 - c.focal*v.Y/v.Z
}
