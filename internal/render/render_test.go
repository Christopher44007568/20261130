package render

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"sonarviz/internal/demo"
	"sonarviz/internal/sonar"
)

func TestRenderAllWritesThreePNGs(t *testing.T) {
	cfg := sonar.DefaultConfig()
	points, track, stats := sonar.BuildPoints(demo.Samples(), cfg)
	if stats.Kept == 0 {
		t.Fatal("demo produced no points")
	}
	dir := t.TempDir()
	files, err := RenderAll(Dataset{Points: points, Track: track, Stats: stats}, dir, Options{
		Width:          900,
		Height:         600,
		SliceThickness: 0.9,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("got %d figures, want 3", len(files))
	}
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		config, err := png.DecodeConfig(f)
		_ = f.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", filepath.Base(path), err)
		}
		if config.Width != 900 || config.Height != 600 {
			t.Fatalf("%s is %dx%d", path, config.Width, config.Height)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() < 10000 {
			t.Fatalf("%s is unexpectedly small (%d bytes)", path, info.Size())
		}
	}
}
