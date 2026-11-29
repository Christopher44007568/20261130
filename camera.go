package main

// Camera maps ceiling-plan world coordinates (meters) to screen pixels.
//
// BottomUp selects the reflected ("looking up at the ceiling") projection:
// compared with a top view the X axis is mirrored, so a fixture that is on
// the left in plan appears on the right when viewed from below. All views
// (overall / local / wireframe) share the same world space, so switching
// cameras never moves a device in world coordinates.
type Camera struct {
	Center   Vec2    // world point at screen center
	Scale    float64 // pixels per meter
	W, H     int     // screen size in pixels
	BottomUp bool    // true = mirrored (仰视), false = plan (顶视)
}

// Project converts a world point to screen pixel coordinates.
func (c Camera) Project(p Vec2) (float64, float64) {
	dx := (p.X - c.Center.X) * c.Scale
	if c.BottomUp {
		dx = -dx
	}
	sx := float64(c.W)/2 + dx
	sy := float64(c.H)/2 + (p.Y-c.Center.Y)*c.Scale
	return sx, sy
}

// Unproject converts screen pixel coordinates back to world coordinates.
func (c Camera) Unproject(sx, sy float64) Vec2 {
	dx := (sx - float64(c.W)/2) / c.Scale
	if c.BottomUp {
		dx = -dx
	}
	return Vec2{c.Center.X + dx, c.Center.Y + (sy-float64(c.H)/2)/c.Scale}
}

// Fit returns a camera that frames r with a margin, preserving aspect.
func Fit(r Rect, w, h int, marginFrac float64, bottomUp bool) Camera {
	sx := float64(w) * (1 - 2*marginFrac) / r.W()
	sy := float64(h) * (1 - 2*marginFrac) / r.H()
	s := sx
	if sy < s {
		s = sy
	}
	return Camera{Center: r.Center(), Scale: s, W: w, H: h, BottomUp: bottomUp}
}

// Zoom returns a camera centered on a world point at an explicit scale,
// keeping the same orientation (bottom-up flag) as the receiver.
func (c Camera) Zoom(center Vec2, scale float64) Camera {
	return Camera{Center: center, Scale: scale, W: c.W, H: c.H, BottomUp: c.BottomUp}
}

// LOD derives the adaptive detail level from the camera scale
// (pixels per meter): 0 = markers, 1 = glyphs, 2 = full detail + labels.
func (c Camera) LOD() int {
	switch {
	case c.Scale < 28:
		return 0
	case c.Scale < 85:
		return 1
	default:
		return 2
	}
}
