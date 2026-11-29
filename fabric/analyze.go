package main

import (
	"image"
	"math"
)

// weaveReport captures the structure measurements estimated directly from a
// rendered image. Comparing reports before/after restoration proves the
// colour repair never alters thread count or spacing.
type weaveReport struct {
	AngleDeg      float64 `json:"angleDeg"`
	PitchPx       float64 `json:"pitchPx"`
	WarpDensity   float64 `json:"warpThreadsPer100Px"`
	WeftDensity   float64 `json:"weftThreadsPer100Px"`
	VerticalPitch float64 `json:"verticalRepeatPx"`
}

// analyzeWeave estimates the dominant diagonal orientation and the yarn pitch
// by projecting luminance onto candidate axes and scoring autocorrelation.
func analyzeWeave(img *image.RGBA) weaveReport {
	lum := luminanceGrid(img)

	bestAngle := 45.0
	bestScore := math.Inf(-1)
	var bestPitch float64
	for deg := 40.0; deg <= 50.0; deg += 1.0 {
		sig := project(lum, deg)
		pitch, score := dominantPeriod(sig, 9, 16)
		if score > bestScore {
			bestScore = score
			bestAngle = deg
			bestPitch = pitch
		}
	}

	// Density is measured independently on both yarn axes.
	warpSig := project(lum, bestAngle)
	weftSig := project(lum, -bestAngle)
	warpPitch, _ := dominantPeriod(warpSig, 9, 16)
	weftPitch, _ := dominantPeriod(weftSig, 9, 16)

	return weaveReport{
		AngleDeg:      bestAngle,
		PitchPx:       bestPitch,
		WarpDensity:   100 / warpPitch,
		WeftDensity:   100 / weftPitch,
		VerticalPitch: bestPitch * math.Sqrt2,
	}
}

func luminanceGrid(img *image.RGBA) [][]float64 {
	b := img.Bounds()
	n := b.Dx()
	out := make([][]float64, n)
	for y := 0; y < n; y++ {
		out[y] = make([]float64, n)
		for x := 0; x < n; x++ {
			c := img.RGBAAt(x+b.Min.X, y+b.Min.Y)
			out[y][x] = 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
		}
	}
	return out
}

// project collapses the image onto an axis at angle deg, averaging luminance
// in bins of one pixel along the axis.
func project(lum [][]float64, deg float64) []float64 {
	n := len(lum)
	a := deg * math.Pi / 180
	ux, uy := math.Cos(a), math.Sin(a)
	size := 4 * n
	acc := make([]float64, size)
	cnt := make([]int, size)
	off := 2 * n
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			t := int(math.Round(ux*float64(x)+uy*float64(y))) + off
			acc[t] += lum[y][x]
			cnt[t]++
		}
	}
	sig := make([]float64, size)
	for t := range sig {
		if cnt[t] > 0 {
			sig[t] = acc[t] / float64(cnt[t])
		}
	}
	return sig
}

// dominantPeriod returns the integer lag with the strongest autocorrelation
// in [lo,hi] and its normalised score.
func dominantPeriod(sig []float64, lo, hi int) (float64, float64) {
	var mean float64
	used := 0
	for _, v := range sig {
		if v > 0 {
			mean += v
			used++
		}
	}
	if used == 0 {
		return float64(lo), 0
	}
	mean /= float64(used)
	bestLag := lo
	best := math.Inf(-1)
	for lag := lo; lag <= hi; lag++ {
		var s, norm float64
		for t := lag; t < len(sig)-lag; t++ {
			if sig[t] > 0 && sig[t-lag] > 0 {
				s += (sig[t] - mean) * (sig[t-lag] - mean)
				norm += (sig[t] - mean) * (sig[t] - mean)
			}
		}
		score := s / math.Sqrt(norm*norm+1e-9)
		if score > best {
			best = score
			bestLag = lag
		}
	}
	return float64(bestLag), best
}
