package main

import "math"

type Camera struct {
	Eye      Vec3
	Target   Vec3
	Up       Vec3
	FOVY     float64
	Width    float64
	Height   float64
	CenterX  float64
	CenterY  float64
	Forward  Vec3
	Right    Vec3
	TrueUp   Vec3
	FocalLen float64
}

type Projected struct {
	X, Y  float64
	Depth float64
	OK    bool
}

func NewCamera(eye, target, up Vec3, fovDeg, width, height, cx, cy float64) Camera {
	forward := target.Sub(eye).Normalize()
	right := forward.Cross(up).Normalize()
	trueUp := right.Cross(forward).Normalize()
	return Camera{
		Eye: eye, Target: target, Up: up, FOVY: fovDeg * math.Pi / 180,
		Width: width, Height: height, CenterX: cx, CenterY: cy,
		Forward: forward, Right: right, TrueUp: trueUp,
		FocalLen: (height / 2) / math.Tan(fovDeg*math.Pi/360),
	}
}

func (c Camera) Project(p Vec3) Projected {
	d := p.Sub(c.Eye)
	z := d.Dot(c.Forward)
	if z <= 0.01 {
		return Projected{OK: false}
	}
	x := d.Dot(c.Right)
	y := d.Dot(c.TrueUp)
	scale := c.FocalLen / z
	return Projected{
		X:     c.CenterX + x*scale,
		Y:     c.CenterY - y*scale,
		Depth: z,
		OK:    true,
	}
}

func rgbHex(r, g, b int) string {
	const hex = "0123456789abcdef"
	values := []int{clampInt(r, 0, 255), clampInt(g, 0, 255), clampInt(b, 0, 255)}
	out := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range values {
		out[1+i*2] = hex[v>>4]
		out[2+i*2] = hex[v&15]
	}
	return string(out)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

type Color struct{ R, G, B float64 }

func heatColor(t float64) Color {
	t = clamp01(t)
	green := Color{46, 204, 113}
	yellow := Color{241, 196, 15}
	red := Color{231, 76, 60}
	if t < 0.55 {
		u := t / 0.55
		return Color{
			R: lerp(green.R, yellow.R, u),
			G: lerp(green.G, yellow.G, u),
			B: lerp(green.B, yellow.B, u),
		}
	}
	u := (t - 0.55) / 0.45
	return Color{
		R: lerp(yellow.R, red.R, u),
		G: lerp(yellow.G, red.G, u),
		B: lerp(yellow.B, red.B, u),
	}
}

func (c Color) Shade(light, strength float64) string {
	scale := 1 - strength
	if scale < 0.42 {
		scale = 0.42
	}
	scale += strength * clamp01(light)
	return rgbHex(
		int(math.Round(c.R*scale)),
		int(math.Round(c.G*scale)),
		int(math.Round(c.B*scale)),
	)
}
