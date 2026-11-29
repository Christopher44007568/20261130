package render

import (
	"image"
	"testing"

	"rooftop-hydrology/internal/garden"
)

func TestOverlayWaterIsClippedToInnerParapet(t *testing.T) {
	layout := garden.DefaultLayout()
	field := garden.BuildField(layout)
	heavy := garden.Simulate(field, 144)
	base := image.NewRGBA(image.Rect(0, 0, PlanW, PlanH))
	for i := 0; i < len(base.Pix); i += 4 {
		base.Pix[i] = 214
		base.Pix[i+1] = 198
		base.Pix[i+2] = 170
		base.Pix[i+3] = 255
	}
	out := OverlayWater(base, layout, field, heavy, true)
	for py := 0; py < PlanH; py++ {
		y := (float64(py) + 0.5) / (float64(PlanH) / garden.WorldH)
		for px := 0; px < PlanW; px++ {
			x := (float64(px) + 0.5) / (float64(PlanW) / garden.WorldW)
			if x >= layout.Parapet && y >= layout.Parapet &&
				x <= garden.WorldW-layout.Parapet && y <= garden.WorldH-layout.Parapet {
				continue
			}
			i := out.PixOffset(px, py)
			j := base.PixOffset(px, py)
			if out.Pix[i] != base.Pix[j] || out.Pix[i+1] != base.Pix[j+1] || out.Pix[i+2] != base.Pix[j+2] {
				t.Fatalf("water crossed the parapet at pixel %d,%d", px, py)
			}
		}
	}
}

func TestPondingOverlayGrowsWithRain(t *testing.T) {
	layout := garden.DefaultLayout()
	field := garden.BuildField(layout)
	light := garden.Simulate(field, 18)
	heavy := garden.Simulate(field, 144)
	base := image.NewRGBA(image.Rect(0, 0, PlanW, PlanH))
	for i := 0; i < len(base.Pix); i += 4 {
		base.Pix[i] = 230
		base.Pix[i+1] = 220
		base.Pix[i+2] = 200
		base.Pix[i+3] = 255
	}
	lightImg := OverlayWater(base, layout, field, light, false)
	heavyImg := OverlayWater(base, layout, field, heavy, true)
	if changedPixels(heavyImg, base) <= changedPixels(lightImg, base) {
		t.Fatal("heavy rain overlay should cover more surface than light rain")
	}
	if !hasBlue(lightImg) {
		t.Fatal("light rain should still produce visible ponding")
	}
}

func changedPixels(a, b *image.RGBA) int {
	n := 0
	for i := 0; i < len(a.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
			n++
		}
	}
	return n
}

func hasBlue(img *image.RGBA) bool {
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+2] > img.Pix[i]+16 && img.Pix[i+2] > img.Pix[i+1] {
			return true
		}
	}
	return false
}
