package main

import (
	"image"
	"math"
)

// colorReport summarises the residual dye still visible and the inferred
// original dye reconstructed for each yarn system.
type colorReport struct {
	WarmResidual rgb `json:"warmResidual"`
	CoolResidual rgb `json:"coolResidual"`
	WarmInferred rgb `json:"warmInferred"`
	CoolInferred rgb `json:"coolInferred"`
}

// residualColors averages intact (non-void) pixels grouped by the warm/cool
// yarn identity, which is recoverable from the checkerboard interlacement.
func residualColors(img *image.RGBA, rd *renderer) colorReport {
	var wr, wg, wb, cr, cg, cb float64
	var nw, nc int
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if cls, _ := rd.classify(fx, fy); cls == defectVoid {
				continue
			}
			c := img.RGBAAt(x, y)
			col := rgb{float64(c.R), float64(c.G), float64(c.B)}
			lum := 0.299*col.R + 0.587*col.G + 0.114*col.B
			if lum < 30 {
				continue
			}
			if col.R >= col.B {
				wr += col.R
				wg += col.G
				wb += col.B
				nw++
			} else {
				cr += col.R
				cg += col.G
				cb += col.B
				nc++
			}
		}
	}
	rep := colorReport{
		WarmResidual: rgb{wr / float64(nw), wg / float64(nw), wb / float64(nw)},
		CoolResidual: rgb{cr / float64(nc), cg / float64(nc), cb / float64(nc)},
	}
	rep.WarmInferred = inferDye(rep.WarmResidual, true)
	rep.CoolInferred = inferDye(rep.CoolResidual, false)
	return rep
}

// inferDye reverses the greyish fading. Residual colour keeps the hue
// direction of the original dye but loses chroma; we anchor to the known dye
// family and keep the measured luminance relationship.
func inferDye(residual rgb, warm bool) rgb {
	lum := 0.299*residual.R + 0.587*residual.G + 0.114*residual.B
	var anchor rgb
	if warm {
		anchor = rgb{132, 84, 72}
	} else {
		anchor = rgb{74, 92, 124}
	}
	anchorLum := 0.299*anchor.R + 0.587*anchor.G + 0.114*anchor.B
	scale := lum / anchorLum
	return rgb{anchor.R * scale, anchor.G * scale, anchor.B * scale}
}

// restorePixel maps a faded yarn pixel to inferred dye while preserving its
// exact luminance modulation (ridge, shadow, fibre), so weave density and
// texture are untouched.
func restorePixel(faded rgb, rep colorReport) rgb {
	lum := 0.299*faded.R + 0.587*faded.G + 0.114*faded.B
	warm := faded.R >= faded.B
	var residual, inferred rgb
	if warm {
		residual, inferred = rep.WarmResidual, rep.WarmInferred
	} else {
		residual, inferred = rep.CoolResidual, rep.CoolInferred
	}
	resLum := 0.299*residual.R + 0.587*residual.G + 0.114*residual.B
	if resLum < 1 {
		return faded
	}
	k := math.Max(0.15, lum/resLum)
	return rgb{inferred.R * k, inferred.G * k, inferred.B * k}
}
