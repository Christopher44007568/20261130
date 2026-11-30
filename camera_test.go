package main

import (
	"path/filepath"
	"testing"
)

func TestCameraProjectRoundTrip(t *testing.T) {
	cam := SceneCamera(640, 480)
	p := Point{X: 0, Y: 10, Z: 0, Intensity: 0.5, Class: ClassGround}
	proj, ok := cam.Project(p)
	if !ok {
		t.Fatal("point in front of camera should project")
	}
	if proj.X < 0 || proj.X >= 640 || proj.Y < 0 || proj.Y >= 480 {
		t.Fatalf("projection out of bounds: (%.2f, %.2f)", proj.X, proj.Y)
	}
	if proj.Depth <= 0 {
		t.Fatalf("depth must be positive, got %v", proj.Depth)
	}
}

func TestCameraRejectsPointsBehind(t *testing.T) {
	cam := SceneCamera(640, 480)
	behind := Point{X: cam.Eye[0] - 10, Y: cam.Eye[1] - 10, Z: cam.Eye[2]}
	if _, ok := cam.Project(behind); ok {
		t.Fatal("point behind the camera must not project")
	}
}

func TestCameraSaveLoadRoundTrip(t *testing.T) {
	cam := SceneCamera(800, 600)
	path := filepath.Join(t.TempDir(), "camera.json")
	if err := SaveCamera(path, cam); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadCamera(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded != cam {
		t.Fatalf("camera round trip mismatch:\nwant %+v\ngot  %+v", cam, loaded)
	}
}

func TestProjectionIndependentOfColorMode(t *testing.T) {
	points := GenerateScene(7)
	cam := SceneCamera(320, 240)
	fb := buildFragmentBuffer(points, cam, 1)

	masks := make([][]bool, 3)
	for i, mode := range panelModes {
		img := fb.Composite(points, NewColorer(mode, points))
		mask := make([]bool, len(fb.solidIdx))
		for offset := range mask {
			_, _, _, a := img.At(offset%fb.width, offset/fb.width).RGBA()
			mask[offset] = a > 0
		}
		masks[i] = mask
	}
	for offset := range masks[0] {
		if masks[0][offset] != masks[1][offset] || masks[1][offset] != masks[2][offset] {
			t.Fatalf("alpha coverage differs across color modes at pixel %d", offset)
		}
	}
}
