package main

import (
	"math"
	"testing"
)

func TestSplineMeetsBendRadiusAndTracksEndpoints(t *testing.T) {
	scene := demoScene()
	req := demoRequest(scene)
	path, err := BuildRoundedPath(makeAnchors(req, req.Via), req.Config)
	if err != nil {
		t.Fatal(err)
	}
	if path.MinRadius+1e-9 < req.Config.MinBendRadius {
		t.Fatalf("minimum radius %.6f < %.6f", path.MinRadius, req.Config.MinBendRadius)
	}
	first := path.Samples[0]
	last := path.Samples[len(path.Samples)-1]
	if first.P.Distance(req.From.Position) > 1e-9 {
		t.Fatal("spline start does not match source port")
	}
	if last.P.Distance(req.To.Position) > 1e-9 {
		t.Fatal("spline end does not match destination port")
	}
	if first.T.Dot(req.From.Axis) < math.Cos(1e-6) {
		t.Fatal("source tangent is not locked to connector axis")
	}
	if last.T.Dot(req.To.Axis) < math.Cos(1e-6) {
		t.Fatal("destination tangent is not locked to connector axis")
	}
	for i := 1; i < len(path.Samples); i++ {
		if path.Samples[i].S+1e-12 < path.Samples[i-1].S {
			t.Fatal("arc-length samples are not monotonic")
		}
	}
}

func TestSegmentDistanceCapsuleClearance(t *testing.T) {
	// Two parallel axes 20 mm apart, each with 7 mm cable and 9 mm harness
	// radius, leave 4 mm of surface clearance.
	got := segmentDistance(
		V(0, 0, 0), V(0.1, 0, 0),
		V(0, 0.02, 0), V(0.1, 0.02, 0),
	)
	if math.Abs(got-0.02) > 1e-9 {
		t.Fatalf("distance = %.6f, want 0.020", got)
	}
	report := CheckCollisions(&CablePath{Samples: []PathSample{
		{P: V(0, 0, 0)}, {P: V(0.1, 0, 0)},
	}}, 0.007, []Capsule{{
		Name: "N", A: V(0, 0.02, 0), B: V(0.1, 0.02, 0), Radius: 0.009,
	}}, nil, 0.002)
	if report.Collisions != 0 {
		t.Fatalf("expected 4 mm clearance, got %+v", report.Hits)
	}
}
