package sonar

import (
	"math"
	"testing"
)

func TestReconstructRoundTrip(t *testing.T) {
	sample := Sample{
		Range:     10,
		Azimuth:   math.Pi / 2,
		Elevation: math.Pi / 6,
		Intensity: 17,
		Pose:      Pose{X: 1, Y: 2, Z: -3, Heading: math.Pi / 2},
	}
	point, ok := Reconstruct(sample, DefaultConfig())
	if !ok {
		t.Fatal("valid sample was rejected")
	}
	rangeBack, azimuthBack, elevationBack := Project(point, sample.Pose)
	if math.Abs(rangeBack-sample.Range) > 1e-9 {
		t.Fatalf("range round trip = %.12f, want %.12f", rangeBack, sample.Range)
	}
	if math.Abs(azimuthBack-sample.Azimuth) > 1e-9 {
		t.Fatalf("azimuth round trip = %.12f, want %.12f", azimuthBack, sample.Azimuth)
	}
	if math.Abs(elevationBack-sample.Elevation) > 1e-9 {
		t.Fatalf("elevation round trip = %.12f, want %.12f", elevationBack, sample.Elevation)
	}
}

func TestReconstructRejectsInvalidRange(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MinRange = 1
	cfg.MaxRange = 20
	for _, slant := range []float64{0, 0.5, 25, math.NaN(), math.Inf(1)} {
		if _, ok := Reconstruct(Sample{Range: slant, Intensity: 1}, cfg); ok {
			t.Fatalf("range %v should be rejected", slant)
		}
	}
}

func TestHeadingRotatesForwardToPort(t *testing.T) {
	point, ok := Reconstruct(Sample{
		Range:     2,
		Azimuth:   0,
		Elevation: 0,
		Intensity: 1,
		Pose:      Pose{Heading: math.Pi / 2},
	}, DefaultConfig())
	if !ok {
		t.Fatal("sample unexpectedly rejected")
	}
	if math.Abs(point.X) > 1e-9 || math.Abs(point.Y-2) > 1e-9 || math.Abs(point.Z) > 1e-9 {
		t.Fatalf("heading rotation produced (%g,%g,%g), want (0,2,0)", point.X, point.Y, point.Z)
	}
}

func TestLocalGeometryFindsSurfaceNormals(t *testing.T) {
	horizontal := make([]Point, 0, 400)
	vertical := make([]Point, 0, 400)
	for i := 0; i < 20; i++ {
		for j := 0; j < 20; j++ {
			x, y, z := float64(i)*0.12, float64(j)*0.12, -5.0
			horizontal = append(horizontal, Point{X: x, Y: y, Z: z})
			vertical = append(vertical, Point{X: 1.5, Y: y, Z: z + float64(i)*0.12})
		}
	}
	normals, neighbours, planarity := localGeometry(horizontal, 0.5)
	center := 10*20 + 10
	if neighbours[center] < 6 || planarity[center] < 0.8 {
		t.Fatalf("horizontal support=(%d, %.3f), want at least 6 and planarity 0.8", neighbours[center], planarity[center])
	}
	if math.Abs(normals[center][2]) < 0.95 {
		t.Fatalf("horizontal normal z = %.4f, want near 1", normals[center][2])
	}
	if got := classifyStructure(normals[center], planarity[center], neighbours[center]); got != StructureHorizontal {
		t.Fatalf("horizontal plane classified as %s", got)
	}

	normals, neighbours, planarity = localGeometry(vertical, 0.5)
	if math.Abs(normals[center][0]) < 0.95 {
		t.Fatalf("vertical normal x = %.4f, want near 1", normals[center][0])
	}
	if got := classifyStructure(normals[center], planarity[center], neighbours[center]); got != StructureVertical {
		t.Fatalf("vertical plane classified as %s", got)
	}
}
