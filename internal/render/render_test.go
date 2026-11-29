package render

import (
	"bytes"
	"testing"

	"regtool/internal/cloud"
	"regtool/internal/geom"
)

func TestFramebufferRendersAndEncodes(t *testing.T) {
	fb := NewFramebuffer(120, 90)
	fb.Clear([3]float64{1, 1, 1})
	cam := NewTopView(geom.Vec3{}, 10, 0.1)

	pts := cloud.New([]*cloud.Point{
		{Pos: geom.Vec3{X: 0.2, Y: 0.1, Z: 0}, Deviation: 0.05, Confidence: 0.8},
		{Pos: geom.Vec3{X: -0.2, Y: -0.1, Z: 0}, Deviation: -0.05, Confidence: 0.2},
	})
	fb.DrawPoints(pts, cam, StyleDeviation, 0.1)
	fb.DrawText(4, 4, 1, "OK 0123", [3]float64{0, 0, 0})

	var buf bytes.Buffer
	if err := fb.WritePNG(&buf); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	// PNG signature is 8 bytes; a valid output is substantially larger.
	if buf.Len() < 64 {
		t.Fatalf("encoded png suspiciously small: %d bytes", buf.Len())
	}
}

func TestColorRampsInRange(t *testing.T) {
	for _, c := range []float64{-1, 0, 0.5, 1, 2} {
		col := ConfidenceColor(c)
		for _, v := range col {
			if v < 0 || v > 1 {
				t.Fatalf("confidence color out of range: %+v", col)
			}
		}
	}
	for _, d := range []float64{-0.5, 0, 0.5} {
		col := DeviationColor(d, 0.1)
		for _, v := range col {
			if v < 0 || v > 1 {
				t.Fatalf("deviation color out of range: %+v", col)
			}
		}
	}
}
