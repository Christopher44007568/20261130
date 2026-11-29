package render

import (
	"image/color"
	"math"
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func mixRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = clamp01(t)
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: uint8(float64(a.A)*(1-t) + float64(b.A)*t),
	}
}

func blendRGBA(a, b color.RGBA, alpha float64) color.RGBA {
	return mixRGBA(a, b, alpha)
}

func shadeColor(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{
		R: uint8(math.Max(0, math.Min(255, float64(c.R)*f))),
		G: uint8(math.Max(0, math.Min(255, float64(c.G)*f))),
		B: uint8(math.Max(0, math.Min(255, float64(c.B)*f))),
		A: c.A,
	}
}

func withAlpha(c color.RGBA, a uint8) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: a}
}

func hash2(x, y float64, seed int64) float64 {
	v := math.Sin(x*127.1+y*311.7+float64(seed)*74.7) * 43758.5453123
	return v - math.Floor(v)
}
