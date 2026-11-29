package sonar

import (
	"math"
	"testing"
)

func TestRobustEchoIsMonotonicAndBounded(t *testing.T) {
	points := []Point{
		{Intensity: -40}, {Intensity: -30}, {Intensity: -20}, {Intensity: -10}, {Intensity: 0},
	}
	echo := robustEcho(points)
	for i := range echo {
		if echo[i] < 0 || echo[i] > 1 {
			t.Fatalf("echo[%d]=%.3f outside 0..1", i, echo[i])
		}
		if i > 0 && echo[i] < echo[i-1] {
			t.Fatalf("echo is not monotonic at %d", i)
		}
	}
}

func TestMaskHullPointKeepsCoherentTarget(t *testing.T) {
	cfg := DefaultConfig()
	coherent := Point{
		Confidence: 0.90,
		Structure:  StructureVertical,
		Planarity:  0.91,
		Neighbours: 9,
	}
	if maskHullPoint(coherent, 0.4, cfg) {
		t.Fatal("coherent target surface should survive the corridor mask")
	}
	rough := coherent
	rough.Structure = StructureRough
	if !maskHullPoint(rough, 0.4, cfg) {
		t.Fatal("rough corridor clutter should be masked")
	}
	lowPlanarity := coherent
	lowPlanarity.Planarity = 0.25
	if !maskHullPoint(lowPlanarity, 0.4, cfg) {
		t.Fatal("incoherent corridor return should be masked")
	}
	if maskHullPoint(rough, 3.0, cfg) {
		t.Fatal("far returns must not be removed by the hull corridor")
	}
}

func TestTrackDistanceUsesSpatialGrid(t *testing.T) {
	points := []Point{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 100, Y: 100}}
	track := []Pose{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}}
	distances := trackDistances(points, track, 2.0)
	if distances[0] != 0 || distances[1] != 0 {
		t.Fatalf("on-track distances = %v, %v; want 0, 0", distances[0], distances[1])
	}
	if !math.IsInf(distances[2], 1) {
		t.Fatalf("far distance = %v, want +Inf outside search cells", distances[2])
	}
}

func TestConfidenceFadesIsolatedWeakReturn(t *testing.T) {
	coherent := confidence(0.25, 9, 0.9)
	isolated := confidence(0.25, 0, 0)
	if coherent <= isolated {
		t.Fatalf("coherent confidence %.3f should exceed isolated %.3f", coherent, isolated)
	}
	if isolated <= 0 {
		t.Fatalf("weak isolated return should fade, not disappear: %.3f", isolated)
	}
}

func TestBuildPointsSeparatesRangeRejection(t *testing.T) {
	samples := []Sample{
		{Range: 5, Azimuth: 0, Elevation: -0.5, Intensity: 10},
		{Range: 500, Azimuth: 0, Elevation: -0.5, Intensity: 10},
		{Range: math.NaN(), Azimuth: 0, Elevation: -0.5, Intensity: 10},
	}
	points, _, stats := BuildPoints(samples, DefaultConfig())
	if len(points) != 1 || stats.RangeReject != 1 || stats.Invalid != 1 {
		t.Fatalf("points=%d rangeReject=%d invalid=%d", len(points), stats.RangeReject, stats.Invalid)
	}
}
