package vision_test

import (
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"tracker/internal/camera"
	"tracker/internal/demo"
	"tracker/internal/geom"
	"tracker/internal/tracking"
	"tracker/internal/vision"
)

func TestDetectRenderedMarkers(t *testing.T) {
	dir := t.TempDir()
	if err := demo.Generate(dir, 1); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "frame_000.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	cands := vision.DetectMarkers(img)
	if len(cands) != len(tracking.DefaultLayout()) {
		t.Fatalf("detected %d markers, want %d", len(cands), len(tracking.DefaultLayout()))
	}
	pose := demo.ShotPose(0, camera.DefaultIntrinsics())
	for _, m := range tracking.DefaultLayout() {
		want, _ := pose.Project(geom.Vec3{X: m.World.X, Y: m.World.Y})
		best := 1e9
		for _, c := range cands {
			d := geom.Distance(want, geom.Vec2{X: float64(c.Center.X), Y: float64(c.Center.Y)})
			if d < best {
				best = d
			}
		}
		if best > 3 {
			t.Fatalf("marker %s center error %.2f px", m.Label, best)
		}
	}
}
