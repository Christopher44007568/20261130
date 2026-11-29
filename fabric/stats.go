package main

import "image"

// densityChanged reports whether colour repair moved either measured thread
// density. A small tolerance covers integer-lag estimation noise only.
func densityChanged(a, b weaveReport) bool {
	const tol = 0.01
	if absF(a.WarpDensity-b.WarpDensity) > tol {
		return true
	}
	return absF(a.WeftDensity-b.WeftDensity) > tol
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// countDamage returns the number of pixels covered by any defect and the
// number rendered with red mask signal.
func countDamage(rd *renderer, mask *image.RGBA) (int, int) {
	damaged := 0
	red := 0
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if cls, _ := rd.classify(fx, fy); cls != defectNone {
				damaged++
			}
			c := mask.RGBAAt(x, y)
			if c.R > 150 && c.G < 120 && c.B < 110 {
				red++
			}
		}
	}
	return damaged, red
}

// countKeptDefects verifies every damaged pixel is byte-identical between the
// faded fragment and the reconstruction: colour repair never overwrites holes,
// cracks or their fibre layers.
func countKeptDefects(rd *renderer, faded, restored *image.RGBA) int {
	kept := 0
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if cls, _ := rd.classify(fx, fy); cls == defectNone {
				continue
			}
			if faded.RGBAAt(x, y) == restored.RGBAAt(x, y) {
				kept++
			}
		}
	}
	return kept
}
