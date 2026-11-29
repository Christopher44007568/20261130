package main

import (
	"image"
	"image/color"
	"math"
)

var maskRed = rgb{217, 64, 51}

// renderMask overlays detected damage on the faded fragment. Open voids keep
// their dark fibre layers; the red signal marks hole bodies, ragged borders,
// cracks and edge abrasion, matching a detector output rather than a fill.
func (rd *renderer) renderMask(faded *image.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fragmentSize, fragmentSize))
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			base := faded.RGBAAt(x, y)
			cls, metric := rd.classify(fx, fy)
			out := rgb{float64(base.R), float64(base.G), float64(base.B)}

			alpha := rd.maskStrength(cls, metric, fx, fy)
			if alpha > 0 {
				out = blend(out, maskRed, alpha)
			}
			img.SetRGBA(x, y, color.RGBA{
				clamp8(out.R), clamp8(out.G), clamp8(out.B), 255,
			})
		}
	}
	return img
}

// maskStrength maps each defect type to a translucent red level. It is
// deliberately partial on fray pixels so underlying fibre layers stay
// visible at the hole boundary.
func (rd *renderer) maskStrength(cls defectClass, metric, x, y float64) float64 {
	switch cls {
	case defectVoid:
		// Open hole: red only on broken yarn ends crossing the void; the
		// deepest core stays dark to retain fibre depth.
		if rd.looseFibre(x, y) {
			return 0.8
		}
		return 0
	case defectFray:
		// Ragged edge fibres: strong but non-uniform red coverage, leaving
		// gaps where individual surviving fibres remain visible.
		gate := rd.hash01(math.Floor(x/1.7), math.Floor(y/1.7))
		if gate > 0.4 {
			return 0.82
		}
		return 0
	case defectCrack:
		if metric < 0.6 {
			return 0.82
		}
		return 0.5
	case defectWear:
		return 0.65
	default:
		return 0
	}
}
