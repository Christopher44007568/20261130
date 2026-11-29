package toolpath

import (
	"math"
	"testing"
)

func TestFixtureClearanceAcrossInterpolatedSegments(t *testing.T) {
	scene := Build()
	if scene.Stats.FixtureCollision {
		t.Fatal("fixture collision was reported")
	}
	if scene.Stats.MinClearance <= 0 {
		t.Fatalf("minimum clearance = %.3f, want > 0", scene.Stats.MinClearance)
	}
	if scene.Stats.MinClearance+1e-6 < toolClear {
		t.Fatalf("minimum clearance = %.3f, below required %.3f", scene.Stats.MinClearance, toolClear)
	}
	const divisions = 24
	for i := 1; i < len(scene.Path); i++ {
		a := scene.Path[i-1]
		b := scene.Path[i]
		for step := 0; step <= divisions; step++ {
			f := float64(step) / divisions
			sample := Point{
				X: a.X + (b.X-a.X)*f,
				Y: a.Y + (b.Y-a.Y)*f,
				Z: a.Z + (b.Z-a.Z)*f,
			}
			if clearance := distanceToFixtures(sample, scene.Fixtures); clearance <= 0 {
				t.Fatalf("segment %d at %.3f intersects fixture: clearance %.3f", i, f, clearance)
			}
		}
	}
}

func TestCuttingColorsFollowTravelDirection(t *testing.T) {
	scene := Build()
	var sawForward, sawReverse bool
	for _, point := range scene.Path {
		if point.Rapid {
			continue
		}
		switch point.CutDir {
		case 1:
			sawForward = true
		case -1:
			sawReverse = true
		default:
			t.Fatalf("cutting point pass %d has invalid direction %d", point.Pass, point.CutDir)
		}
	}
	if !sawForward || !sawReverse {
		t.Fatal("path does not contain both cutting directions")
	}
	if scene.Palette.Forward == scene.Palette.Reverse {
		t.Fatal("forward and reverse colors must differ")
	}
}

func TestSurfaceEngagementUsesCutDirection(t *testing.T) {
	scene := Build()
	var forward, reverse int
	for _, vertex := range scene.Surface.Vertices {
		if vertex.Engaged <= 0 {
			continue
		}
		switch vertex.CutDir {
		case 1:
			forward++
		case -1:
			reverse++
		default:
			t.Errorf("engaged vertex at %.1f,%.1f has no direction", vertex.X, vertex.Y)
		}
	}
	if forward == 0 || reverse == 0 {
		t.Fatalf("surface direction coverage is one-sided: forward=%d reverse=%d", forward, reverse)
	}
}

func TestRiskAnnotations(t *testing.T) {
	scene := Build()
	if len(scene.SharpTurns) == 0 {
		t.Fatal("expected at least one sharp-turn marker")
	}
	for _, turn := range scene.SharpTurns {
		if turn.Angle < 62 {
			t.Errorf("turn angle %.1f is below threshold", turn.Angle)
		}
	}
	if len(scene.Gouges) == 0 {
		t.Fatal("expected at least one overcut marker")
	}
	for _, gouge := range scene.Gouges {
		if gouge.Depth <= 0 {
			t.Errorf("gouge depth %.3f is not positive", gouge.Depth)
		}
	}
	if scene.Stats.MaxGouge <= 0 {
		t.Fatal("maximum gouge was not aggregated")
	}
}

func TestGeometryIsDeterministic(t *testing.T) {
	a := Build()
	b := Build()
	if len(a.Path) != len(b.Path) {
		t.Fatalf("path lengths differ: %d vs %d", len(a.Path), len(b.Path))
	}
	for i := range a.Path {
		if math.Abs(a.Path[i].X-b.Path[i].X) > 1e-9 ||
			math.Abs(a.Path[i].Y-b.Path[i].Y) > 1e-9 ||
			math.Abs(a.Path[i].Z-b.Path[i].Z) > 1e-9 {
			t.Fatalf("point %d differs between simulations", i)
		}
	}
	if len(a.Gouges) != len(b.Gouges) || len(a.SharpTurns) != len(b.SharpTurns) {
		t.Fatal("annotations differ between simulations")
	}
}
