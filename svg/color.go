package svg

import "fmt"

// RGB is an 8-bit-per-channel color.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// String renders the color as an SVG/CSS hex value.
func (c RGB) String() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// HSV converts hue/saturation/value (all in [0,1]) to RGB.
func HSV(h, s, v float64) RGB {
	if s <= 0 {
		g := uint8(255 * v)
		return RGB{R: g, G: g, B: g}
	}
	h = modF(h, 1) * 6
	i := int(h)
	f := h - float64(i)
	p := v * (1 - s)
	q := v * (1 - s*f)
	t := v * (1 - s*(1-f))
	var r, g, b float64
	switch i {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return RGB{R: toByte(r), G: toByte(g), B: toByte(b)}
}

// Lerp blends two colors; t is clamped to [0,1].
func Lerp(a, b RGB, t float64) RGB {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return RGB{
		R: toByte255(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: toByte255(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: toByte255(float64(a.B) + (float64(b.B)-float64(a.B))*t),
	}
}

// Ramp evaluates the blue-cyan-green-yellow-red wind color scale.
func Ramp(t float64) RGB {
	stops := []RGB{
		{R: 47, G: 84, B: 235},
		{R: 0, G: 200, B: 220},
		{R: 60, G: 200, B: 70},
		{R: 235, G: 210, B: 40},
		{R: 235, G: 70, B: 45},
	}
	if t <= 0 {
		return stops[0]
	}
	if t >= 1 {
		return stops[len(stops)-1]
	}
	scaled := t * float64(len(stops)-1)
	i := int(scaled)
	return Lerp(stops[i], stops[i+1], scaled-float64(i))
}

func toByte(x float64) uint8 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 255
	}
	return uint8(x*255 + 0.5)
}

func toByte255(x float64) uint8 {
	if x <= 0 {
		return 0
	}
	if x >= 255 {
		return 255
	}
	return uint8(x + 0.5)
}

func modF(x, m float64) float64 {
	y := x - float64(int(x/m))*m
	if y < 0 {
		y += m
	}
	return y
}
