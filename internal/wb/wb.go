// Package wb estimates white-balance gains from the color checker neutral
// ramp and protects saturated product colors from being pulled toward gray.
package wb

import (
	"image"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
)

// Gains are per-channel linear-light multipliers anchored so G stays at 1.
type Gains struct {
	R, G, B float64
}

// Limits clamp how far the white point is allowed to move. The highlight lamp
// never feeds the estimator, and these bounds stop a noisy card from dragging
// a strongly colored product (e.g. the blue bottle) toward neutral gray.
type Limits struct {
	Min, Max float64
}

var DefaultLimits = Limits{Min: 0.80, Max: 1.25}

// Estimate derives gains from usable neutral patches. Glare/occluded cells
// returned by the chart detector are skipped entirely.
func Estimate(d *chart.Detection, lim Limits) (Gains, int) {
	neutrals := d.ValidNeutralPatches()
	if len(neutrals) == 0 {
		return Gains{1, 1, 1}, 0
	}
	var rGains, gGains, bGains []float64
	for _, p := range neutrals {
		ref := chart.Reference[(chart.Rows-1)*chart.Cols+p.Col]
		rm := color.ToLinear(p.Median.R)
		gm := color.ToLinear(p.Median.G)
		bm := color.ToLinear(p.Median.B)
		rr := color.ToLinear(ref.R)
		rg := color.ToLinear(ref.G)
		rb := color.ToLinear(ref.B)
		if gm <= 0 || rm <= 0 || bm <= 0 {
			continue
		}
		rGains = append(rGains, rr/rm)
		gGains = append(gGains, rg/gm)
		bGains = append(bGains, rb/bm)
	}
	if len(rGains) == 0 {
		return Gains{1, 1, 1}, 0
	}
	// Anchor on green so the correction changes color cast, not exposure.
	gAnchor := color.Median(gGains)
	g := clamp(1, lim.Min, lim.Max)
	r := clamp(color.Median(rGains)/gAnchor, lim.Min, lim.Max)
	b := clamp(color.Median(bGains)/gAnchor, lim.Min, lim.Max)
	return Gains{R: r, G: g, B: b}, len(rGains)
}

// Protect mixes full correction with identity until the most saturated product
// colors retain at least minRetention of their pre-correction saturation.
// alpha is returned so the report can show how much correction was applied.
func Protect(img *image.NRGBA, full Gains, minRetention float64) (Gains, float64) {
	type sample struct{ sBefore, sAfter float64 }
	var samples []sample
	bounds := img.Bounds()
	step := 4 // sparse sampling is enough for a global statistic
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			i := img.PixOffset(x, y)
			px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			hsv := color.ToHSV(px)
			if hsv.S < 0.45 || hsv.V < 0.2 { // vivid product colors only
				continue
			}
			after := applyOne(px, full)
			sAfter := color.ToHSV(after).S
			if hsv.S > 0 {
				samples = append(samples, sample{hsv.S, sAfter})
			}
		}
	}
	if len(samples) == 0 {
		return full, 1
	}

	retentionAt := func(alpha float64) float64 {
		worst := 1.0
		for _, s := range samples {
			// Mixed gain applied to linear light; approximate by mixing HSV
			// saturation between identity (1) and full-correction value.
			mixed := s.sBefore*(1-alpha) + s.sAfter*alpha
			r := mixed / s.sBefore
			if r < worst {
				worst = r
			}
		}
		return worst
	}

	// Binary search for the largest safe alpha.
	lo, hi := 0.0, 1.0
	for k := 0; k < 24; k++ {
		mid := (lo + hi) / 2
		if retentionAt(mid) >= minRetention {
			lo = mid
		} else {
			hi = mid
		}
	}
	alpha := lo
	mix := func(a, b float64) float64 { return a*(1-alpha) + b*alpha }
	return Gains{
		R: mix(1, full.R),
		G: mix(1, full.G),
		B: mix(1, full.B),
	}, alpha
}

func applyOne(px color.RGB, g Gains) color.RGB {
	return color.RGB{
		R: color.FromLinear(color.ToLinear(px.R) * g.R),
		G: color.FromLinear(color.ToLinear(px.G) * g.G),
		B: color.FromLinear(color.ToLinear(px.B) * g.B),
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
