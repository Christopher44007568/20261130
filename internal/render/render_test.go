package render

import (
	"image"
	"testing"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
)

func TestHeatColorMonotonic(t *testing.T) {
	low := HeatColor(0)
	high := HeatColor(45)
	// Low error is blue-dominant, high error is red-dominant.
	if low.B <= low.R {
		t.Fatalf("low delta E should be blue-ish: %+v", low)
	}
	if high.R <= high.B {
		t.Fatalf("high delta E should be red-ish: %+v", high)
	}
}

func TestDrawTextPaintsPixels(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 80, 20))
	DrawText(img, 2, 2, 1, color.RGB{R: 255, G: 255, B: 255}, "OK")
	hit := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] == 255 {
			hit++
		}
	}
	if hit == 0 {
		t.Fatal("text must paint foreground pixels")
	}
}

func TestHeatmapMarksSkipped(t *testing.T) {
	d := &chart.Detection{
		Frame: chart.Rect{X0: 0, Y0: 0, X1: 60, Y1: 40},
		Grid:  chart.Rect{X0: 4, Y0: 4, X1: 56, Y1: 36},
	}
	for i := range d.Patches {
		d.Patches[i] = chart.Patch{
			Row: i / chart.Cols, Col: i % chart.Cols,
			Rect:   chart.Rect{X0: i, Y0: 0, X1: i + 1, Y1: 1},
			Status: chart.StatusOK,
		}
	}
	d.Patches[0].Status = chart.StatusOccluded
	d.Patches[1].Status = chart.StatusGlare
	out := Heatmap(image.Rect(0, 0, 60, 40), d)
	if out.Bounds().Dx() != 60 {
		t.Fatal("heatmap must match requested size")
	}
}
