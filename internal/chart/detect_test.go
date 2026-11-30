package chart

import (
	"testing"

	"colorgrade/internal/color"
)

func TestDetectCleanCard(t *testing.T) {
	img := synthFrame(-1, -1)
	d := Detect(img)
	if d.Confidence == 0 {
		t.Fatal("card must be detected")
	}
	if d.Frame.X0 < 100 || d.Frame.X1 > 540 || d.Frame.Y0 < 160 || d.Frame.Y1 > 380 {
		t.Fatalf("frame bbox off: %+v", d.Frame)
	}
	if got := len(d.ValidPatches()); got != Rows*Cols {
		t.Fatalf("all patches valid on clean frame, got %d", got)
	}
}

func TestDetectGlareAndOcclusionSkipped(t *testing.T) {
	img := synthFrame(18, 21) // white patch glare, dark neutral occlusion
	d := Detect(img)
	if d.Confidence == 0 {
		t.Fatal("card must still be detected with defects")
	}
	if d.Patches[18].Status != StatusGlare {
		t.Fatalf("glare cell status = %s", d.Patches[18].Status)
	}
	if d.Patches[21].Status != StatusOccluded {
		t.Fatalf("occluded cell status = %s", d.Patches[21].Status)
	}
	for _, p := range d.ValidNeutralPatches() {
		if p.Status != StatusOK {
			t.Fatalf("neutral ramp returned unusable patch %+v", p)
		}
	}
}

func TestNoCardReturnsZeroConfidence(t *testing.T) {
	img := synthFrame(-1, -1)
	// Erase the card region with background.
	paint(img, Rect{X0: 100, Y0: 160, X1: 540, Y1: 380},
		color.RGB{R: 30, G: 32, B: 34})
	d := Detect(img)
	if d.Confidence != 0 {
		t.Fatalf("expected no detection, got confidence %f", d.Confidence)
	}
}
