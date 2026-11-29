package main

import "math"

// Camera is a pinhole camera. Rays built from pixel coordinates are the
// inverse projection used to "stick" thermal measurements onto the surface.
type Camera struct {
	Origin Vec3
	Front  Vec3    // viewing direction, unit length
	Right  Vec3    // unit length
	Up     Vec3    // unit length
	Focal  float64 // focal length in pixel units
	W, H   int
}

func NewCamera(origin, target Vec3, focal float64, w, h int) Camera {
	front := target.Sub(origin).Normalize()
	right := front.Cross(Vec3{0, 1, 0}).Normalize()
	up := right.Cross(front).Normalize()
	return Camera{Origin: origin, Front: front, Right: right, Up: up, Focal: focal, W: w, H: h}
}

// Ray returns the world-space ray through pixel center (px, py), where
// pixel y grows downward.
func (c Camera) Ray(px, py int) (origin, dir Vec3) {
	return c.rayAt(float64(px), float64(py))
}

// rayAt accepts fractional pixel coordinates for sub-pixel sampling.
func (c Camera) rayAt(px, py float64) (origin, dir Vec3) {
	dx := float64(px) - float64(c.W-1)/2
	dy := float64(py) - float64(c.H-1)/2
	dir = c.Front.Scale(c.Focal).
		Add(c.Right.Scale(dx)).
		Add(c.Up.Scale(-dy)).
		Normalize()
	return c.Origin, dir
}

// Project maps a world point to screen pixels plus a camera-space depth.
func (c Camera) Project(p Vec3) (x, y, depth float64, onScreen bool) {
	rel := p.Sub(c.Origin)
	depth = rel.Dot(c.Front)
	if depth <= 1e-6 {
		return 0, 0, depth, false
	}
	x = float64(c.W-1)/2 + rel.Dot(c.Right)/depth*c.Focal
	y = float64(c.H-1)/2 - rel.Dot(c.Up)/depth*c.Focal
	return x, y, depth, x >= -1 && x <= float64(c.W) && y >= -1 && y <= float64(c.H)
}

// Lambert returns a simple directional lighting factor for a world normal.
func (c Camera) Lambert(n Vec3) float64 {
	lightDir := Vec3{-0.45, 0.75, 0.5}.Normalize()
	return 0.45 + 0.55*math.Max(0, n.Normalize().Dot(lightDir))
}
