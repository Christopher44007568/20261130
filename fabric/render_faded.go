package main

import (
	"image"
	"image/color"
	"math"
)

var voidColor = rgb{10, 10, 12}

// renderFaded draws the fragment in its observed, colour-faded state.
func (rd *renderer) renderFaded() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fragmentSize, fragmentSize))
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			cls, metric := rd.classify(fx, fy)
			c := rd.pixelFaded(fx, fy, cls, metric)
			img.SetRGBA(x, y, color.RGBA{clamp8(c.R), clamp8(c.G), clamp8(c.B), 255})
		}
	}
	return img
}

func (rd *renderer) pixelFaded(x, y float64, cls defectClass, metric float64) rgb {
	weave := rd.yarnPixel(x, y, false)
	switch cls {
	case defectNone:
		return weave
	case defectVoid:
		return rd.voidPixel(x, y)
	case defectFray:
		return rd.frayPixel(x, y, weave, metric)
	case defectCrack:
		return rd.crackPixel(x, y, weave, metric)
	default: // defectWear
		worn := blend(weave, gapColor, 0.45)
		return rd.addFibre(worn, x, y, 0.8)
	}
}

// voidPixel keeps a faint depth gradient inside open holes instead of flat
// black, while loose fibre tips occasionally cross the opening.
func (rd *renderer) voidPixel(x, y float64) rgb {
	grad := 0.6 + 0.4*rd.hash01(x*0.7, y*0.7)
	c := rgb{voidColor.R * grad, voidColor.G * grad, voidColor.B * grad}
	// Sparse surviving fibre strands crossing the void preserve fibre layers.
	if rd.looseFibre(x, y) {
		fibre := blend(gapColor, rgb{46, 42, 44}, rd.hash01(x, y))
		c = blend(c, fibre, 0.55)
	}
	return c
}

// frayPixel renders the ragged hole border: the original yarn breaks into
// individual fibres whose coverage decreases toward the opening.
func (rd *renderer) frayPixel(x, y float64, weave rgb, metric float64) rgb {
	// metric in [0.82, 1+halo]; map to a survival probability.
	survive := 0.0
	switch {
	case metric <= 1.0:
		survive = (metric - 0.82) / 0.18
	default:
		survive = math.Max(0, 1-(metric-1.0)*1.4)
	}
	survive = math.Max(0, math.Min(1, survive))
	// Fibres follow the local yarn direction, giving directional ragged edges.
	streak := 0.5 + 0.5*math.Sin((x+y)*2.3+metric*9.0)
	gate := rd.hash01(math.Floor(x/1.6), math.Floor(y/1.6))
	if gate > survive*(0.45+0.55*streak) {
		return rd.voidPixel(x, y)
	}
	darkened := blend(weave, gapColor, 0.35)
	return rd.addFibre(darkened, x, y, 1.2)
}

// crackPixel only removes a narrow central line; surrounding fibres remain.
func (rd *renderer) crackPixel(x, y float64, weave rgb, dist float64) rgb {
	if dist < 0.8 {
		return blend(rd.voidPixel(x, y), weave, 0.35)
	}
	return blend(weave, gapColor, 0.4)
}

// looseFibre reports whether a pixel belongs to a deterministic set of short
// diagonal fibre tips inside a hole.
func (rd *renderer) looseFibre(x, y float64) bool {
	fx := math.Floor(x / 3.0)
	fy := math.Floor(y / 3.0)
	h := rd.hash01(fx, fy)
	align := math.Abs(math.Mod(x+y, 6.0) - 3.0)
	return h > 0.86 && align < 1.4
}

// hash01 is a stable per-coordinate pseudo-random value in [0,1).
func (rd *renderer) hash01(x, y float64) float64 {
	h := math.Sin(x*127.1+y*311.7) * 43758.5453
	return h - math.Floor(h)
}
