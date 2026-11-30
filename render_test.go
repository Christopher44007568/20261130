package main

import (
	"image"
	"testing"
)

// occlusionScene places a road-marking point behind a vegetation point along
// one view ray, so any opaque vegetation would erase the marking entirely.
func occlusionScene() ([]Point, Camera) {
	cam := Camera{
		Eye:    [3]float64{0, 0, 1.5},
		Target: [3]float64{0, 10, 1.5},
		Up:     [3]float64{0, 0, 1},
		FOVV:   90,
		Width:  80,
		Height: 60,
	}
	points := []Point{
		{X: 0, Y: 6, Z: 1.5, Intensity: 0.2, Class: ClassVegMed},
		{X: 0, Y: 9, Z: 1.5, Intensity: 1.0, Class: ClassRoadMarking},
	}
	return points, cam
}

func TestVegetationDoesNotHideGroundLine(t *testing.T) {
	points, cam := occlusionScene()
	fb := buildFragmentBuffer(points, cam, 0)

	center := image.Pt(cam.Width/2, cam.Height/2)
	offset := center.Y*fb.width + center.X
	if fb.vegIdx[offset] < 0 || fb.solidIdx[offset] < 0 {
		t.Fatalf("expected both veg and solid fragments at center, got veg=%d solid=%d",
			fb.vegIdx[offset], fb.solidIdx[offset])
	}

	img := fb.Composite(points, NewClassColorer())
	r, g, b, _ := img.At(center.X, center.Y).RGBA()
	veg := classPalette(ClassVegMed)
	marking := classPalette(ClassRoadMarking)

	// An opaque canopy would yield the pure vegetation color. With alpha
	// blending the result must retain a measurable share of the bright marking.
	if r>>8 == uint32(veg.R) && g>>8 == uint32(veg.G) && b>>8 == uint32(veg.B) {
		t.Fatal("center pixel is pure vegetation: ground line fully hidden")
	}
	wantR := float64(veg.R)*vegAlpha + float64(marking.R)*(1-vegAlpha)
	if diff := absInt(int(r>>8) - int(wantR)); diff > 2 {
		t.Fatalf("red channel %.2f from blend expected, got %d", wantR, r>>8)
	}
}

func TestSolidPointOpaque(t *testing.T) {
	points, cam := occlusionScene()
	// Move vegetation behind the marking so the solid point wins fully.
	points[0].Y = 9.5
	points[1].Y = 6
	fb := buildFragmentBuffer(points, cam, 0)
	img := fb.Composite(points, NewClassColorer())
	center := image.Pt(cam.Width/2, cam.Height/2)
	r, g, b, _ := img.At(center.X, center.Y).RGBA()
	marking := classPalette(ClassRoadMarking)
	if int(r>>8) != int(marking.R) || int(g>>8) != int(marking.G) || int(b>>8) != int(marking.B) {
		t.Fatalf("solid point should render opaquely, got {%d %d %d}", r>>8, g>>8, b>>8)
	}
}

func TestSharedBufferKeepsPositions(t *testing.T) {
	points := GenerateScene(11)
	cam := SceneCamera(200, 150)
	fb := buildFragmentBuffer(points, cam, 1)

	a := fb.Composite(points, NewIntensityColorer())
	b := fb.Composite(points, NewTrueColorer(points))

	coveredA, coveredB := 0, 0
	for y := 0; y < cam.Height; y++ {
		for x := 0; x < cam.Width; x++ {
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := backgroundColor.RGBA()
			if ar != br || ag != bg || ab != bb {
				coveredA++
			}
			pr, pg, pb, pa := b.At(x, y).RGBA()
			if pr != br || pg != bg || pb != bb || pa != 0xffff {
				coveredB++
			}
		}
	}
	if coveredA == 0 || coveredA != coveredB {
		t.Fatalf("covered pixel count changed between modes: %d vs %d", coveredA, coveredB)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
