package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLoadPointsRoundTrip(t *testing.T) {
	points := []Point{
		{X: 1.5, Y: -2.25, Z: 0.1, Intensity: 0.7, Class: ClassGround},
		{X: 3, Y: 4, Z: 5.5, Intensity: 1, Class: ClassRoadMarking},
	}
	path := filepath.Join(t.TempDir(), "cloud.xyzic")
	if err := SavePoints(path, points); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPoints(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != len(points) {
		t.Fatalf("got %d points, want %d", len(loaded), len(points))
	}
	for i, want := range points {
		got := loaded[i]
		if got.Class != want.Class || !near(got.X, want.X) || !near(got.Z, want.Z) ||
			!near(got.Intensity, want.Intensity) {
			t.Fatalf("point %d mismatch: got %+v want %+v", i, got, want)
		}
	}
}

func TestLoadRescalesRawIntensity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "raw.xyzic")
	content := strings.Join([]string{
		"# raw intensity export",
		"0 0 0 100 2",
		"1 0 0 400 2",
		"2 0 0 250 2",
		"",
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPoints(path)
	if err != nil {
		t.Fatal(err)
	}
	if !near(loaded[0].Intensity, 0.25) || !near(loaded[1].Intensity, 1.0) ||
		!near(loaded[2].Intensity, 0.625) {
		t.Fatalf("unexpected rescaled intensities: %+v", loaded)
	}
}

func TestLoadRejectsMalformedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.xyzic")
	if err := os.WriteFile(path, []byte("0 0 0 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPoints(path); err == nil {
		t.Fatal("malformed file must produce an error")
	}
}

func near(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 1e-3
}
