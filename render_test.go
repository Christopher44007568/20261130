package main

import (
	"image/color"
	"testing"
)

func TestWindowGrayClamps(t *testing.T) {
	window := Window{Level: 100, Width: 200}
	if got := window.gray(-200); got != 0 {
		t.Fatalf("low HU gray = %d, want 0", got)
	}
	if got := window.gray(200); got != 255 {
		t.Fatalf("high HU gray = %d, want 255", got)
	}
	if got := window.gray(100); got < 120 || got > 135 {
		t.Fatalf("center HU gray = %d, want about 127", got)
	}
}

func TestSliceBoundsAndSharedAnchor(t *testing.T) {
	volume := SyntheticVolume(24, 20, 16)
	anchor := Anchor{X: 7, Y: 9, Z: 11}
	window := Window{Level: 40, Width: 1600}

	tests := []struct {
		plane string
		size  [2]int
		point [2]int
	}{
		{plane: "axial", size: [2]int{24, 20}, point: [2]int{anchor.X, anchor.Y}},
		{plane: "coronal", size: [2]int{24, 16}, point: [2]int{anchor.X, anchor.Z}},
		{plane: "sagittal", size: [2]int{20, 16}, point: [2]int{anchor.Y, anchor.Z}},
	}

	for _, test := range tests {
		img := RenderSlice(volume, test.plane, anchor, window)
		bounds := img.Bounds()
		if bounds.Dx() != test.size[0] || bounds.Dy() != test.size[1] {
			t.Fatalf("%s bounds = %v, want %v", test.plane, bounds.Size(), test.size)
		}
		got, ok := img.At(test.point[0], test.point[1]).(color.RGBA)
		if !ok || got != (color.RGBA{R: 255, G: 230, B: 60, A: 255}) {
			t.Fatalf("%s shared anchor pixel = %#v, want crosshair color", test.plane, got)
		}
	}
}

func TestSyntheticVolumeContainsMetalAndStreak(t *testing.T) {
	volume := SyntheticVolume(48, 44, 36)
	hasMetal := false
	hasStreak := false
	for idx := range volume.HU {
		if volume.Metal[idx] {
			hasMetal = true
		}
		if volume.Streak[idx] {
			hasStreak = true
		}
	}
	if !hasMetal {
		t.Fatal("synthetic volume has no metal voxel")
	}
	if !hasStreak {
		t.Fatal("synthetic volume has no metal streak voxel")
	}
}

func TestRenderVolume3DUsesAnchorBounds(t *testing.T) {
	volume := SyntheticVolume(24, 20, 16)
	img := RenderVolume3D(volume, Anchor{X: 0, Y: 0, Z: 0}, Window{Level: 40, Width: 1600})
	if img.Bounds().Dx() != 360 || img.Bounds().Dy() != 360 {
		t.Fatalf("3D bounds = %v, want 360x360", img.Bounds().Size())
	}
}
