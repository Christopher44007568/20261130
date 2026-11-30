package pipeline

import (
	"image"
	"testing"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
	"colorgrade/internal/wb"
)

func newNRGBA(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			// Mid-gray background so untouched pixels are neither clip nor shadow.
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 128, 128, 128, 255
		}
	}
	return img
}

func dist(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func TestExposureSkipsCardAndFlagsLamp(t *testing.T) {
	img := newNRGBA(100, 100)
	// Pure-white lamp block and pure-black corner.
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 255, 255, 255
		}
	}
	for y := 90; y < 100; y++ {
		for x := 0; x < 10; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 0, 0, 0
		}
	}
	// A "card" region painted white must NOT count as highlight clipping.
	d := &chart.Detection{Confidence: 1, Frame: chart.Rect{X0: 40, Y0: 40, X1: 80, Y1: 80}}
	for y := 40; y < 80; y++ {
		for x := 40; x < 80; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 255, 255, 255
		}
	}
	stats, classes := Exposure(img, d)
	if stats.HighlightCount != 100 {
		t.Fatalf("only lamp should count, got %d highlights", stats.HighlightCount)
	}
	if stats.ShadowCount != 100 {
		t.Fatalf("black corner should give 100 shadows, got %d", stats.ShadowCount)
	}
	if classes[50*100+50] != color.ExposureNormal {
		t.Fatal("card interior must be excluded from exposure classes")
	}
}

func TestApplyIsReversibleForIdentity(t *testing.T) {
	img := newNRGBA(8, 8)
	i := img.PixOffset(3, 3)
	img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 123, 200, 64
	out := Apply(img, wb.Gains{R: 1, G: 1, B: 1})
	j := out.PixOffset(3, 3)
	if dist(int(out.Pix[j]), 123) > 1 || dist(int(out.Pix[j+1]), 200) > 1 ||
		dist(int(out.Pix[j+2]), 64) > 1 {
		t.Fatalf("identity gains changed pixel: %d %d %d",
			out.Pix[j], out.Pix[j+1], out.Pix[j+2])
	}
}

func TestProductBlueStaysSaturated(t *testing.T) {
	img := newNRGBA(60, 20)
	for x := 0; x < 60; x++ {
		i := img.PixOffset(x, 10)
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 30, 90, 210
	}
	before := color.ToHSV(color.RGB{R: 30, G: 90, B: 210})
	// Aggressive gains that would pull the blue toward gray if unguarded.
	full := wb.Gains{R: 1.25, G: 1, B: 0.8}
	applied, alpha := wb.Protect(img, full, 0.9)
	out := Apply(img, applied)
	k := out.PixOffset(30, 10)
	after := color.ToHSV(color.RGB{R: out.Pix[k], G: out.Pix[k+1], B: out.Pix[k+2]})
	if after.S < before.S*0.88 {
		t.Fatalf("product blue desaturated: before %.3f after %.3f alpha %.3f",
			before.S, after.S, alpha)
	}
}

func TestSkinRegionExcludesCard(t *testing.T) {
	img := newNRGBA(200, 200)
	// Skin-tone block.
	for y := 20; y < 100; y++ {
		for x := 20; x < 120; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 190, 140, 105
		}
	}
	// Card frame covering the lower area; even if a skin-like color were
	// painted inside, it must be excluded.
	d := &chart.Detection{Confidence: 1, Frame: chart.Rect{X0: 0, Y0: 140, X1: 200, Y1: 200}}
	for y := 140; y < 200; y++ {
		for x := 0; x < 200; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 190, 140, 105
		}
	}
	mask, stats := SkinRegion(img, d)
	if stats.Count == 0 {
		t.Fatal("real skin block must be detected")
	}
	for y := 140; y < 200; y++ {
		for x := 0; x < 200; x++ {
			if mask[y*200+x] {
				t.Fatal("card region must never enter the skin mask")
			}
		}
	}
}
