package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderViews(t *testing.T) {
	scene := DefaultScene()
	dir := os.Getenv("SIGHTFIELD_PREVIEW")
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, mode := range []ViewMode{ViewSingle, ViewMulti, ViewBlind} {
		report := BuildReport(scene, scene.Sensors, mode, 0.3, 0)
		canvas := report.Render()
		if canvas.W != designW || canvas.H != designH {
			t.Fatalf("unexpected canvas size for %s: %s", mode.Key(), canvas)
		}
		if report.Stats.TargetArea <= 0 {
			t.Fatalf("empty target area for %s", mode.Key())
		}
		if dir != "" {
			path := filepath.Join(dir, mode.Key()+".png")
			if err := canvas.PNG(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}
