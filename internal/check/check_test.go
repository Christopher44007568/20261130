package check

import (
	"testing"

	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

func boolPtr(b bool) *bool { return &b }

func baseScene() *layout.Scene {
	return &layout.Scene{
		Name: "test",
		Room: layout.Room{
			Polygon: []geom.Vec2{geom.V(0, 0), geom.V(6, 0), geom.V(6, 5), geom.V(0, 5)},
			Height:  2.7,
		},
		Doors: []layout.Door{{
			ID: "D1", Hinge: geom.V(0, 1), Width: 0.9, Thickness: 0.04,
			Height: 2.05, ClosedAngle: 90, OpenAngle: 0,
			SwingCCW: boolPtr(false), Required: 90,
		}},
	}
}

func TestDetectsDoorSweep3D(t *testing.T) {
	s := baseScene()
	s.Furniture = []layout.Furniture{
		{ID: "cab", Center: geom.V(0.6, 1.5), Width: 0.7, Depth: 0.4, Height: 1.2},
	}
	rep := Run(s)
	if !hasKind(rep, KindDoorSweep3D) {
		t.Fatalf("expected 3D sweep conflict, got %+v", rep.Violations)
	}
}

func TestHighClearanceFurnitureIsPlanOnlyWarning(t *testing.T) {
	s := baseScene()
	s.Furniture = []layout.Furniture{
		{ID: "high", Center: geom.V(0.5, 1.15), Width: 0.35, Depth: 0.18,
			Height: 0.35, ClearZ: 2.2},
	}
	rep := Run(s)
	if !hasKind(rep, KindDoorSweep2D) {
		t.Fatalf("expected 2D plan warning, got %+v", rep.Violations)
	}
	if hasKind(rep, KindDoorSweep3D) {
		t.Fatal("elevated furniture must not produce a 3D collision")
	}
}

func TestFurnitureOverlapAndOutside(t *testing.T) {
	s := baseScene()
	s.Furniture = []layout.Furniture{
		{ID: "a", Center: geom.V(3, 3), Width: 1, Depth: 1, Height: 1},
		{ID: "b", Center: geom.V(3.3, 3), Width: 1, Depth: 1, Height: 1},
		{ID: "out", Center: geom.V(5.9, 4.8), Width: 1, Depth: 1, Height: 1},
	}
	rep := Run(s)
	if !hasKind(rep, KindFurnitureOverlap) || !hasKind(rep, KindOutsideRoom) {
		t.Fatalf("expected overlap and outside-room, got %+v", rep.Violations)
	}
}

func TestRouteClearance(t *testing.T) {
	s := baseScene()
	s.Furniture = []layout.Furniture{
		{ID: "shelf", Center: geom.V(3, 2), Width: 0.8, Depth: 0.4, Height: 1.9, RotDeg: 90},
	}
	s.Routes = []layout.Route{{
		ID: "r", Points: []geom.Vec2{geom.V(1.4, 1.4), geom.V(4.5, 2)}, RequiredW: 1.2,
	}}
	rep := Run(s)
	if len(rep.RouteResults) != 1 || rep.RouteResults[0].Pass {
		t.Fatalf("expected failing route, got %+v", rep.RouteResults)
	}
}

func TestCleanScenePasses(t *testing.T) {
	s := baseScene()
	s.Furniture = []layout.Furniture{
		{ID: "sofa", Center: geom.V(3.5, 4.2), Width: 2, Depth: 0.9, Height: 0.85},
	}
	s.Routes = []layout.Route{{
		ID: "r", Points: []geom.Vec2{geom.V(1.4, 1.4), geom.V(1.4, 2), geom.V(3, 2)}, RequiredW: 0.9,
	}}
	rep := Run(s)
	if !rep.Pass() {
		t.Fatalf("clean scene should pass, got %+v", rep.Violations)
	}
}

func hasKind(rep *Report, kind Kind) bool {
	for _, v := range rep.Violations {
		if v.Kind == kind {
			return true
		}
	}
	return false
}
