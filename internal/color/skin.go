package color

// IsSkin reports whether an sRGB pixel looks like human skin.
//
// The rule combines an RGB ordering constraint (red dominant, blue weakest)
// with an HSV band tuned for the brown-to-pink range of illustrated and
// photographed faces. Hair, clothing and the dark card frame fail at least
// one constraint, so they never enter the skin statistics.
func IsSkin(c RGB) bool {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	if r < 45 { // shadows / dark hair carry no reliable skin signal
		return false
	}
	if !(r > g && g > b) {
		return false
	}
	if r-b < 12 { // nearly neutral pixels are background or card whites
		return false
	}
	hsv := ToHSV(c)
	// Hues below ~5 are saturated product reds (bottle label), not skin.
	if hsv.H < 5 || hsv.H > 40 {
		return false
	}
	if hsv.S < 0.12 || hsv.S > 0.78 {
		return false
	}
	if hsv.V < 0.18 || hsv.V > 0.96 {
		return false
	}
	return true
}

// ExposureClass describes the clipping state of a pixel.
type ExposureClass int

const (
	ExposureNormal    ExposureClass = iota
	ExposureHighlight               // clipped or one step below pure white
	ExposureShadow                  // crushed or one step above pure black
)

// ClassifyExposure flags clipping risks. Thresholds sit one level inside the
// hard 0/255 limits so a "near clip" warning appears before data is lost.
func ClassifyExposure(c RGB) ExposureClass {
	hi := true
	lo := true
	for _, v := range []uint8{c.R, c.G, c.B} {
		if v < 250 {
			hi = false
		}
		if v > 5 {
			lo = false
		}
	}
	if hi {
		return ExposureHighlight
	}
	if lo {
		return ExposureShadow
	}
	return ExposureNormal
}

// Luminance returns Rec.709 luma in 0-1.
func Luminance(c RGB) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}
