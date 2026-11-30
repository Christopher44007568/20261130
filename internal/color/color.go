// Package color implements the color-science helpers used by the grading
// pipeline. It only depends on the Go standard library.
package color

// RGB is an 8-bit sRGB triplet.
type RGB struct {
	R, G, B uint8
}

// Lab is a CIE L*a*b* triplet under illuminant D65.
type Lab struct {
	L, A, B float64
}

// HSV holds hue (0-360), saturation (0-1) and value (0-1).
type HSV struct {
	H, S, V float64
}

// ToHSV converts an sRGB triplet to HSV.
func ToHSV(c RGB) HSV {
	r := float64(c.R) / 255
	g := float64(c.G) / 255
	b := float64(c.B) / 255
	mx := max(r, g, b)
	mn := min(r, g, b)
	delta := mx - mn
	out := HSV{V: mx}
	if mx > 0 {
		out.S = delta / mx
	}
	if delta > 0 {
		switch mx {
		case r:
			out.H = 60 * (mod6((g - b) / delta))
		case g:
			out.H = 60 * ((b-r)/delta + 2)
		default:
			out.H = 60 * ((r-g)/delta + 4)
		}
		if out.H < 0 {
			out.H += 360
		}
	}
	return out
}

func mod6(x float64) float64 {
	for x < 0 {
		x += 6
	}
	for x >= 6 {
		x -= 6
	}
	return x
}

// ToLinear removes the sRGB gamma curve.
func ToLinear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return pow((x+0.055)/1.055, 2.4)
}

// FromLinear applies the sRGB gamma curve and clamps to 8-bit range.
func FromLinear(x float64) uint8 {
	if x <= 0 {
		return 0
	}
	var y float64
	if x <= 0.0031308 {
		y = 12.92 * x
	} else {
		y = 1.055*pow(x, 1/2.4) - 0.055
	}
	v := y*255 + 0.5
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func pow(x, e float64) float64 {
	// math.Pow is part of the standard library; keep the wrapper tiny so
	// callers read as pure color math.
	return mathPow(x, e)
}

// sRGB (D65) -> XYZ matrix.
func rgbToXYZ(c RGB) (x, y, z float64) {
	r := ToLinear(c.R)
	g := ToLinear(c.G)
	b := ToLinear(c.B)
	x = 0.4124564*r + 0.3575761*g + 0.1804375*b
	y = 0.2126729*r + 0.7151522*g + 0.0721750*b
	z = 0.0193339*r + 0.1191920*g + 0.9503041*b
	return x, y, z
}

// ToLab converts sRGB to CIE L*a*b* (D65 reference white).
func ToLab(c RGB) Lab {
	x, y, z := rgbToXYZ(c)
	// D65 reference white.
	const rx, ry, rz = 0.95047, 1.0, 1.08883
	fx := labF(x / rx)
	fy := labF(y / ry)
	fz := labF(z / rz)
	return Lab{
		L: 116*fy - 16,
		A: 500 * (fx - fy),
		B: 200 * (fy - fz),
	}
}

func labF(t float64) float64 {
	const e = 216.0 / 24389.0
	const k = 24389.0 / 27.0
	if t > e {
		return mathCbrt(t)
	}
	return (t*k + 16) / 116
}

// DeltaE76 is the CIE76 color difference.
func DeltaE76(a, b Lab) float64 {
	dl := a.L - b.L
	da := a.A - b.A
	db := a.B - b.B
	return mathSqrt(dl*dl + da*da + db*db)
}
