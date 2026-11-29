package main

import "testing"

func TestDemoRouteClearsNeighbourHarness(t *testing.T) {
	scene := demoScene()
	req := demoRequest(scene)
	initialAnchors := makeAnchors(req, req.Via)
	initial, err := BuildRoundedPath(initialAnchors, req.Config)
	if err != nil {
		t.Fatal(err)
	}
	initialReport := CheckCollisions(initial, req.CableRadius, scene.Capsules, scene.Boxes, req.Clearance)
	if initialReport.Collisions == 0 {
		t.Fatal("fixture must start with a collision so reroute is exercised")
	}

	result, err := SolveRoute(req, scene.Capsules, scene.Boxes)
	if err != nil {
		t.Fatal(err)
	}
	if result.RerouteSteps < 1 {
		t.Fatalf("expected at least one reroute step, got %d", result.RerouteSteps)
	}
	if result.Collisions.Collisions != 0 {
		t.Fatalf("rerouted cable still collides: %+v", result.Collisions.Hits)
	}
	if result.Path.MinRadius+1e-9 < req.Config.MinBendRadius {
		t.Fatalf("bend radius %.6f below %.6f", result.Path.MinRadius, req.Config.MinBendRadius)
	}
	if result.Path.Length > req.MaxLength {
		t.Fatalf("route length %.4f exceeds limit %.4f", result.Path.Length, req.MaxLength)
	}
	start := result.Path.Samples[0]
	end := result.Path.Samples[len(result.Path.Samples)-1]
	if start.P.Distance(req.From.Position) > 1e-9 {
		t.Fatalf("start left %s", req.From.ID)
	}
	if end.P.Distance(req.To.Position) > 1e-9 {
		t.Fatalf("end left %s", req.To.ID)
	}
}

func TestConnectorReverseBendRejected(t *testing.T) {
	scene := demoScene()
	req := demoRequest(scene)
	result, err := SolveRoute(req, scene.Capsules, scene.Boxes)
	if err != nil {
		t.Fatal(err)
	}
	bad := req.To
	bad.Axis = V(-1, 0, 0)
	if err := ValidateConnectorLock(result.Path, req.From, bad, req.Config); err == nil {
		t.Fatal("expected reverse bend at destination to be rejected")
	}
}
