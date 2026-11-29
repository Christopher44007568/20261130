package render

import (
	"testing"

	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

func TestRenderModesAreNonEmptyAndDistinct(t *testing.T) {
	ter := terrain.New()
	tex := satellite.Generate()
	opt := Options{Width: 120, Height: 80, SS: 1, Style: Satellite, Projection: Correct}
	correct := Render(ter, tex, ObliqueCamera(), opt)
	opt.Projection = FlatPlane
	wrong := Render(ter, tex, ObliqueCamera(), opt)
	if correct.Bounds().Dx() != 120 || correct.Bounds().Dy() != 80 {
		t.Fatalf("unexpected image bounds: %v", correct.Bounds())
	}
	var changed int
	for i := 0; i < len(correct.Pix); i += 4 {
		if correct.Pix[i] != wrong.Pix[i] || correct.Pix[i+1] != wrong.Pix[i+1] || correct.Pix[i+2] != wrong.Pix[i+2] {
			changed++
		}
	}
	if changed < 100 {
		t.Fatalf("projection comparison did not change enough pixels: %d", changed)
	}
}

func TestScaleOverlayRenders(t *testing.T) {
	ter := terrain.New()
	tex := satellite.Generate()
	img := Render(ter, tex, TopCamera(), Options{
		Width: 100, Height: 70, SS: 1, Style: ScaleOverlay, Projection: Correct,
	})
	if len(img.Pix) == 0 {
		t.Fatal("empty scale overlay")
	}
}
