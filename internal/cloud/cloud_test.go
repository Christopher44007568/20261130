package cloud

import (
	"bytes"
	"testing"

	"regtool/internal/geom"
)

func TestXYZRoundTrip(t *testing.T) {
	src := New([]*Point{
		{Pos: geom.Vec3{X: 1.25, Y: -3.5, Z: 0.0}, RGB: [3]float64{0.9, 0.5, 0.1}},
		{Pos: geom.Vec3{X: 0, Y: 0, Z: 4.75}, RGB: [3]float64{0.1, 0.2, 0.3}},
	})
	var buf bytes.Buffer
	if err := src.WriteXYZ(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ReadXYZ(&buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got.Len() != src.Len() {
		t.Fatalf("length mismatch: %d vs %d", got.Len(), src.Len())
	}
	for i := range src.Points {
		if geom.Dist(got.Points[i].Pos, src.Points[i].Pos) > 1e-4 {
			t.Fatalf("point %d position mismatch", i)
		}
		for j := 0; j < 3; j++ {
			if abs(got.Points[i].RGB[j]-src.Points[i].RGB[j]) > 1e-4 {
				t.Fatalf("point %d color mismatch", i)
			}
		}
	}
}

func TestHashGridNeighbors(t *testing.T) {
	c := New([]*Point{
		{Pos: geom.Vec3{X: 0, Y: 0, Z: 0}},
		{Pos: geom.Vec3{X: 0.1, Y: 0, Z: 0}},
		{Pos: geom.Vec3{X: 5, Y: 5, Z: 5}},
	})
	grid := NewHashGrid(c, 1.0)
	near := grid.Neighbors(geom.Vec3{}, 0.5)
	if len(near) != 2 {
		t.Fatalf("expected 2 neighbors, got %d", len(near))
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
