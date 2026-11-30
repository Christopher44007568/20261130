package tracking_test

import (
	"fmt"
	"image"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"tracker/internal/camera"
	"tracker/internal/demo"
	"tracker/internal/geom"
	"tracker/internal/tracking"
)

func TestOcclusionAndShotCutIsolation(t *testing.T) {
	dir := t.TempDir()
	const frames = 62
	if err := demo.Generate(dir, frames); err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "frame_*.png"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	tracker, err := tracking.New(tracking.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	intr := camera.DefaultIntrinsics()
	var snaps []tracking.Snapshot
	occluded := false
	for i, path := range paths {
		img := decodeImage(t, path)
		snap := tracker.Process(img)
		snaps = append(snaps, snap)
		if !snap.Initialized {
			t.Fatalf("frame %d did not initialize", i)
		}
		if snap.Frame != i {
			t.Fatalf("frame index=%d want %d", snap.Frame, i)
		}
		if snap.RMSE > 3 {
			t.Fatalf("frame %d RMSE %.2f px", i, snap.RMSE)
		}
		if i >= demo.ActorStart-2 && i <= demo.ActorEnd+2 {
			if snap.Visible < len(snap.Markers) {
				occluded = true
			}
		}
		truth := demo.ShotPose(i, intr)
		for _, m := range snap.Markers {
			want, _ := truth.Project(geom.Vec3{X: tracking.DefaultLayout()[m.ID].World.X, Y: tracking.DefaultLayout()[m.ID].World.Y})
			if geom.Distance(want, m.Center) > 3 {
				for _, mm := range snap.Markers {
					ww, _ := truth.Project(geom.Vec3{X: tracking.DefaultLayout()[mm.ID].World.X, Y: tracking.DefaultLayout()[mm.ID].World.Y})
					t.Logf("frame %d %s vis=%v in=%v err=%.2f", i, mm.Label, mm.Visible, mm.Inlier, geom.Distance(ww, mm.Center))
				}
				t.Fatalf("frame %d marker %s drift %.2f px", i, m.Label, geom.Distance(want, m.Center))
			}
		}
	}
	if !occluded {
		t.Fatal("test sequence did not exercise marker occlusion")
	}
	if snaps[demo.CutFrame-1].Shot != 0 || snaps[demo.CutFrame-1].Cut {
		t.Fatalf("pre-cut shot=%d cut=%v", snaps[demo.CutFrame-1].Shot, snaps[demo.CutFrame-1].Cut)
	}
	cut := snaps[demo.CutFrame]
	if !cut.Cut || cut.Shot != 1 {
		t.Fatalf("cut frame shot=%d cut=%v", cut.Shot, cut.Cut)
	}
	// The first frame after the cut must be anchored to the new marker
	// constellation, not to an extrapolation of the previous camera.
	oldH := snaps[demo.CutFrame-1].H
	moved := 0.0
	for _, m := range cut.Markers {
		world := tracking.DefaultLayout()[m.ID].World
		moved = math.Max(moved, geom.Distance(oldH.MulVec(world), m.Center))
	}
	if moved < 8 {
		t.Fatalf("cut did not visibly change camera: max marker displacement %.2f", moved)
	}
	for i := demo.CutFrame; i < len(snaps); i++ {
		if snaps[i].Shot != 1 {
			t.Fatalf("frame %d mixed shot id %d", i, snaps[i].Shot)
		}
	}
}

func TestPoseAndHomographyAgree(t *testing.T) {
	dir := t.TempDir()
	if err := demo.Generate(dir, 2); err != nil {
		t.Fatal(err)
	}
	tracker, _ := tracking.New(tracking.DefaultConfig())
	for i := 0; i < 2; i++ {
		snap := tracker.Process(decodeImage(t, filepath.Join(dir, fmt.Sprintf("frame_%03d.png", i))))
		for _, m := range snap.Markers {
			world := tracking.DefaultLayout()[m.ID].World
			viaPose, z := snap.Pose.Project(geom.Vec3{X: world.X, Y: world.Y})
			if z <= 0 || geom.Distance(viaPose, snap.H.MulVec(world)) > 1.0 {
				t.Fatalf("frame %d marker %s pose mismatch %.5f (z %.3f)", i, m.Label, geom.Distance(viaPose, snap.H.MulVec(world)), z)
			}
		}
	}
}

func decodeImage(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}
