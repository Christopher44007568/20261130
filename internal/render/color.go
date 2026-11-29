package render

import (
	"math"

	"sonarviz/internal/sonar"
)

type Color struct {
	R, G, B, A uint8
}

func RGB(r, g, b uint8) Color {
	return Color{r, g, b, 255}
}

func (c Color) WithAlpha(a float64) Color {
	c.A = uint8(255 * clamp01(a))
	return c
}

func mix(a, b Color, t float64) Color {
	t = clamp01(t)
	return Color{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: uint8(float64(a.A) + (float64(b.A)-float64(a.A))*t),
	}
}

func scaleColor(c Color, brightness float64) Color {
	return Color{
		R: uint8(math.Min(255, float64(c.R)*brightness)),
		G: uint8(math.Min(255, float64(c.G)*brightness)),
		B: uint8(math.Min(255, float64(c.B)*brightness)),
		A: c.A,
	}
}

var echoStops = []Color{
	RGB(20, 30, 78),
	RGB(29, 78, 216),
	RGB(0, 174, 239),
	RGB(52, 211, 153),
	RGB(253, 224, 71),
	RGB(251, 146, 60),
	RGB(255, 247, 237),
}

// EchoColor is a perceptually increasing echo ramp. It is based on echo
// strength, never on height.
func EchoColor(echo float64) Color {
	echo = clamp01(echo)
	pos := echo * float64(len(echoStops)-1)
	i := int(math.Floor(pos))
	if i >= len(echoStops)-1 {
		return echoStops[len(echoStops)-1]
	}
	return mix(echoStops[i], echoStops[i+1], pos-float64(i))
}

// StructureColor separates geometry classes by hue, then modulates luminance
// by echo strength so weak returns remain legible without a height ramp.
func StructureColor(s sonar.Structure, echo float64) Color {
	var base Color
	switch s {
	case sonar.StructureHorizontal:
		base = RGB(39, 211, 188)
	case sonar.StructureSloped:
		base = RGB(255, 187, 74)
	case sonar.StructureVertical:
		base = RGB(255, 100, 112)
	case sonar.StructureRough:
		base = RGB(179, 142, 255)
	default:
		base = RGB(123, 145, 166)
	}
	return scaleColor(base, 0.48+0.72*clamp01(echo))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
