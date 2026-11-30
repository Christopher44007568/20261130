package wb

import (
	"image"
	"testing"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
)

func synthCard(neutrals [chart.Cols]color.RGB) *chart.Detection {
	d := &chart.Detection{Confidence: 1}
	for i := range d.Patches {
		d.Patches[i] = chart.Patch{Row: i / chart.Cols, Col: i % chart.Cols, Status: chart.StatusOK}
	}
	for c := 0; c < chart.Cols; c++ {
		d.Patches[(chart.Rows-1)*chart.Cols+c].Median = neutrals[c]
	}
	return d
}

func TestEstimateNeutralWhite(t *testing.T) {
	// Neutral ramp already on the reference values -> gains near identity.
	var neutrals [chart.Cols]color.RGB
	for c := 0; c < chart.Cols; c++ {
		neutrals[c] = chart.Reference[(chart.Rows-1)*chart.Cols+c]
	}
	d := synthCard(neutrals)
	g, n := Estimate(d, DefaultLimits)
	if n != chart.Cols {
		t.Fatalf("expected %d neutral patches, got %d", chart.Cols, n)
	}
	if abs(g.R-1) > 0.03 || abs(g.G-1) > 0.03 || abs(g.B-1) > 0.03 {
		t.Fatalf("neutral card should give identity gains, got %+v", g)
	}
}

func TestEstimateWarmCastClamped(t *testing.T) {
	// A strong warm cast would demand extreme blue gain; the clamp must hold.
	neutrals := [chart.Cols]color.RGB{
		{R: 240, G: 200, B: 150}, {R: 200, G: 165, B: 120},
		{R: 160, G: 130, B: 95}, {R: 120, G: 98, B: 72},
		{R: 85, B: 70, G: 50}, {R: 52, G: 42, B: 30},
	}
	d := synthCard(neutrals)
	g, _ := Estimate(d, DefaultLimits)
	if g.B < DefaultLimits.Min || g.B > DefaultLimits.Max {
		t.Fatalf("blue gain outside limits: %f", g.B)
	}
	if g.G != 1.0 {
		t.Fatalf("green must stay anchored at 1, got %f", g.G)
	}
}

func TestGlareNeutralsSkipped(t *testing.T) {
	var neutrals [chart.Cols]color.RGB
	for c := 0; c < chart.Cols; c++ {
		neutrals[c] = chart.Reference[(chart.Rows-1)*chart.Cols+c]
	}
	d := synthCard(neutrals)
	// Blow out the white patch; it must be excluded from the estimator.
	d.Patches[(chart.Rows-1)*chart.Cols].Status = chart.StatusGlare
	_, n := Estimate(d, DefaultLimits)
	if n != chart.Cols-1 {
		t.Fatalf("glare patch must be skipped, used %d", n)
	}
}

func TestProtectRetainsVividColor(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	// Half vivid product blue, half neutral.
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			i := img.PixOffset(x, y)
			if x < 20 {
				img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 30, 90, 210
			} else {
				img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 180, 180, 180
			}
			img.Pix[i+3] = 255
		}
	}
	full := Gains{R: 1.25, G: 1, B: 0.8}
	applied, alpha := Protect(img, full, 0.9)
	if alpha < 0 || alpha > 1 {
		t.Fatalf("alpha out of range: %f", alpha)
	}
	// Applied gains must be no more aggressive than the full correction.
	if applied.R > full.R || applied.B < full.B {
		t.Fatalf("guard should soften correction: full=%+v applied=%+v", full, applied)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
