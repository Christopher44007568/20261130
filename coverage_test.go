package main

import (
	"math"
	"testing"
)

func TestFrustumTracksYawAndPitch(t *testing.T) {
	s := Sensor{
		Pos: Vec3{0, 0, 2.5}, Yaw: 0, Pitch: 55,
		HFOV: 90, VFOV: 70, Range: 10, Power: 1, Enabled: true,
	}
	inside := EvaluateSensor(s, Vec3{4, 0, 0}, nil)
	if !inside.Inside || inside.Quality <= 0 {
		t.Fatalf("expected point on aim axis to be covered, got %+v", inside)
	}
	s.Yaw = 180
	behind := EvaluateSensor(s, Vec3{4, 0, 0}, nil)
	if behind.Inside || behind.Ideal {
		t.Fatalf("point behind sensor should be outside frustum: %+v", behind)
	}
	s.Yaw = 0
	s.Pitch = 85
	tooSteep := EvaluateSensor(s, Vec3{4, 0, 0}, nil)
	if tooSteep.Inside {
		t.Fatalf("pitch change should move point out of vertical frustum: %+v", tooSteep)
	}
}

func TestWallOcclusionAndSeeOver(t *testing.T) {
	origin := Vec3{0, 0, 2.5}
	target := Vec3{5, 0, 0}
	wall := Wall{A: Vec2{2, -1}, B: Vec2{2, 1}, Height: 2.0, Thickness: 0.2}
	if _, _, blocked := FirstWallHit(origin, target, []Wall{wall}); !blocked {
		t.Fatal("ray crossing a wall below its top should be blocked")
	}
	wall.Height = 1.2
	if _, hit, blocked := FirstWallHit(origin, target, []Wall{wall}); blocked {
		t.Fatalf("ray at height %.2f should pass above a 1.2m wall", hit.Height)
	}
}

func TestOcclusionChangesQuality(t *testing.T) {
	s := Sensor{
		Pos: Vec3{0, 0, 2.5}, Yaw: 0, Pitch: 55,
		HFOV: 100, VFOV: 90, Range: 10, Power: 1, Enabled: true,
	}
	wall := Wall{A: Vec2{2, -1}, B: Vec2{2, 1}, Height: 2.3, Thickness: 0.2}
	open := EvaluateSensor(s, Vec3{4, 0, 0}, nil)
	blocked := EvaluateSensor(s, Vec3{4, 0, 0}, []Wall{wall})
	if !blocked.Blocked || blocked.Quality != 0 {
		t.Fatalf("wall should remove quality: %+v", blocked)
	}
	if open.Quality <= 0 {
		t.Fatalf("open ray should have positive quality: %+v", open)
	}
}

func TestCoverageStatsRespondToOrientation(t *testing.T) {
	scene := DefaultScene()
	sensor := scene.Sensors[0]
	gridA := BuildCoverage(scene, []Sensor{sensor}, 140, 95)
	statsA := gridA.Stats(0.3)
	sensor.Yaw = math.Mod(sensor.Yaw+180, 360)
	gridB := BuildCoverage(scene, []Sensor{sensor}, 140, 95)
	statsB := gridB.Stats(0.3)
	if math.Abs(statsA.CoveredArea-statsB.CoveredArea) < 0.5 {
		t.Fatalf("orientation should materially change covered area: %.2f vs %.2f",
			statsA.CoveredArea, statsB.CoveredArea)
	}
	if statsA.TargetArea <= 0 || statsA.TargetArea > 14*9.5 {
		t.Fatalf("unexpected target area %.2f", statsA.TargetArea)
	}
	if statsA.BlindArea+statsA.CoveredArea > statsA.TargetArea+1e-6 {
		t.Fatalf("covered and blind areas overlap: %+v", statsA)
	}
}

func TestWallFootprintExcludedFromTarget(t *testing.T) {
	scene := DefaultScene()
	grid := BuildCoverage(scene, scene.Sensors, 140, 95)
	p := scene.Walls[4].A
	ix := int((p.X - scene.Min.X) / (scene.Max.X - scene.Min.X) * float64(grid.NX))
	iy := int((p.Y - scene.Min.Y) / (scene.Max.Y - scene.Min.Y) * float64(grid.NY))
	if ix >= 0 && ix < grid.NX && iy >= 0 && iy < grid.NY {
		if grid.TargetMask[iy*grid.NX+ix] {
			t.Fatal("wall center should not be part of target floor")
		}
	}
}
