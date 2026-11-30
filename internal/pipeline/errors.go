package pipeline

import (
	"image"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
)

// PatchErrors re-measures every valid cell on the corrected frame and fills
// Delta E against the nominal ColorChecker reference. Skipped cells keep
// their occlusion/glare status and render gray on the heatmap.
func PatchErrors(corrected *image.NRGBA, d *chart.Detection) (mean, maxDE float64) {
	used := 0
	for i := range d.Patches {
		p := &d.Patches[i]
		if p.Status != chart.StatusOK {
			p.DeltaE = 0
			continue
		}
		measured := medianCell(corrected, p.Rect)
		ref := chart.Reference[i]
		de := color.DeltaE76(color.ToLab(measured), color.ToLab(ref))
		p.DeltaE = de
		if de > maxDE {
			maxDE = de
		}
		mean += de
		used++
	}
	if used > 0 {
		mean /= float64(used)
	}
	return mean, maxDE
}

func medianCell(img *image.NRGBA, r chart.Rect) color.RGB {
	mx := r.Width() * 15 / 100
	my := r.Height() * 15 / 100
	var rs, gs, bs []uint16
	for y := r.Y0 + my; y < r.Y1-my; y++ {
		for x := r.X0 + mx; x < r.X1-mx; x++ {
			i := img.PixOffset(x, y)
			rs = append(rs, uint16(img.Pix[i]))
			gs = append(gs, uint16(img.Pix[i+1]))
			bs = append(bs, uint16(img.Pix[i+2]))
		}
	}
	return color.RGB{R: uint8(medianU(rs)), G: uint8(medianU(gs)), B: uint8(medianU(bs))}
}

func medianU(xs []uint16) uint16 {
	// Local insertion sort: cell samples are a few thousand values at most,
	// and avoiding a new import keeps the package dependency-free.
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j-1] > xs[j]; j-- {
			xs[j-1], xs[j] = xs[j], xs[j-1]
		}
	}
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return xs[n/2]
	}
	return (xs[n/2-1] + xs[n/2]) / 2
}
