package repair

import (
	"testing"

	"roomcheck/internal/check"
	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

func boolPtr(b bool) *bool { return &b }

func repairScene() *layout.Scene {
	return &layout.Scene{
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

func TestRepairResolvesFurnitureOverlap(t *testing.T) {
	s := repairScene()
	s.Furniture = []layout.Furniture{
		{ID: "a", Center: geom.V(3, 3), Width: 1.2, Depth: 0.8, Height: 1},
		{ID: "b", Center: geom.V(3.4, 3.1), Width: 1, Depth: 0.7, Height: 1},
	}
	before := check.Run(s)
	if before.Pass() {
		t.Fatal("fixture should start with a conflict")
	}
	res := Run(s, before)
	if !res.Success {
		t.Fatalf("repair failed: %+v", res.Unresolved)
	}
	if res.RoomChanged {
		t.Fatal("room outer contour must never change")
	}
	if !check.Run(s).Pass() {
		t.Fatal("post-repair check still reports conflicts")
	}
}

func TestRepairMovesFurnitureOutOfDoorSweep(t *testing.T) {
	s := repairScene()
	s.Furniture = []layout.Furniture{
		{ID: "cab", Center: geom.V(0.6, 1.5), Width: 0.7, Depth: 0.4, Height: 1.2},
	}
	res := Run(s, check.Run(s))
	if !res.Success {
		t.Fatalf("cabinet could not be moved clear: %+v", res.Unresolved)
	}
	for _, corner := range s.Furniture[0].OBB().Corners() {
		if !s.RoomPolygon().Contains(corner) {
			t.Fatal("repaired furniture left the room")
		}
	}
	if res.RoomChanged {
		t.Fatal("room outer contour changed during repair")
	}
}

func TestFixedFurnitureIsNotMoved(t *testing.T) {
	s := repairScene()
	s.Furniture = []layout.Furniture{
		{ID: "a", Center: geom.V(3, 3), Width: 1.2, Depth: 0.8, Height: 1},
		{ID: "fixed", Center: geom.V(3.4, 3.1), Width: 1, Depth: 0.7, Height: 1, Fixed: true},
	}
	res := Run(s, check.Run(s))
	for _, m := range res.Moves {
		if m.FurnitureID == "fixed" {
			t.Fatal("fixed furniture was moved")
		}
	}
}
