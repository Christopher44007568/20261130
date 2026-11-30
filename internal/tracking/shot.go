package tracking

import (
	"image"
	"math"

	"tracker/internal/geom"
	"tracker/internal/vision"
)

func imageSignature(img image.Image) [64]float64 {
	var sig [64]float64
	b := img.Bounds()
	if b.Empty() {
		return sig
	}
	stepX := max(1, b.Dx()/64)
	stepY := max(1, b.Dy()/48)
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r, g, bl, _ := img.At(x, y).RGBA()
			ri := int(r>>8) >> 6
			gi := int(g>>8) >> 6
			bi := int(bl>>8) >> 6
			sig[ri*16+gi*4+bi]++
			n++
		}
	}
	if n > 0 {
		for i := range sig {
			sig[i] /= float64(n)
		}
	}
	return sig
}

func histogramDistance(a, b [64]float64) float64 {
	var d float64
	for i := range a {
		d += math.Abs(a[i] - b[i])
	}
	return d * 0.5
}

// geometricBreak is the fallback for cuts between visually similar walls.
// A pure pan still admits one homography, whereas a cut must be re-anchored
// without borrowing the previous shot's matrix.
func geometricBreak(cfg Config, h geom.Mat3, cands []vision.MarkerCandidate, threshold float64) bool {
	if len(cands) < 5 {
		return false
	}
	assocRadius := math.Max(90, threshold*2.5)
	var cs []geom.Correspondence
	for _, m := range cfg.Layout {
		px := h.MulVec(m.World)
		best := -1
		bestD := assocRadius
		for i, c := range cands {
			d := geom.Distance(px, geom.Vec2{X: float64(c.Center.X), Y: float64(c.Center.Y)})
			if d < bestD {
				best, bestD = i, d
			}
		}
		if best >= 0 {
			cs = append(cs, geom.Correspondence{
				World: m.World,
				Image: geom.Vec2{X: float64(cands[best].Center.X), Y: float64(cands[best].Center.Y)},
			})
		}
	}
	if len(cs) < 5 {
		return false
	}
	fit, err := geom.FitHomographyRobust(cs, 9, 140)
	return err != nil || len(fit.Inliers) < 5
}
