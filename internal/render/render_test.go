package render

import (
	"image"
	"math"
	"testing"

	"terrainviz/internal/dem"
)

func TestContourLevels(t *testing.T) {
	got := ContourLevels(10, 100, 25)
	want := []float64{25, 50, 75, 100}
	if len(got) != len(want) {
		t.Fatalf("levels = %v, want %v", got, want)
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatalf("levels = %v, want %v", got, want)
		}
	}
	if levels := ContourLevels(700, 700, 100); len(levels) != 0 {
		t.Fatalf("flat grid should have no distinct levels, got %v", levels)
	}
}

func TestFlatMesaContoursAreClosed(t *testing.T) {
	g := dem.New(81, 61)
	for y := 15; y <= 45; y++ {
		for x := 20; x <= 60; x++ {
			g.Data[y*g.W+x] = 500
		}
	}
	for _, level := range []float64{250, 500} {
		contours := ExtractContours(g, []float64{level})
		if len(contours) == 0 {
			t.Fatalf("level %.0f produced no contour", level)
		}
		for _, contour := range contours {
			if len(contour.Points) < 3 {
				t.Errorf("level %.0f: degenerate contour", level)
				continue
			}
			first, last := contour.Points[0], contour.Points[len(contour.Points)-1]
			if !samePoint(first, last) {
				t.Errorf("level %.0f: contour is open: %+v -> %+v", level, first, last)
			}
		}
	}
}

func TestContoursNeverExposeOpenPolylines(t *testing.T) {
	g := dem.GenerateDemo()
	lo, hi := g.MinMax()
	contours := ExtractContours(g, ContourLevels(lo, hi, 100))
	if len(contours) < 5 {
		t.Fatalf("expected terrain contours, got %d", len(contours))
	}
	for _, contour := range contours {
		if !samePoint(contour.Points[0], contour.Points[len(contour.Points)-1]) {
			t.Fatalf("open contour at level %.1f", contour.Level)
		}
	}
}

func TestLightingDoesNotMutateElevation(t *testing.T) {
	g := dem.GenerateDemo()
	before := append([]float64(nil), g.Data...)
	lo, hi := g.MinMax()
	contours := ExtractContours(g, ContourLevels(lo, hi, 150))

	north := Lighting{Lights: []Light{{Azimuth: 0, Altitude: 40, Weight: 1}}, Ambient: 0.1, Diffuse: 1}
	south := Lighting{Lights: []Light{{Azimuth: 180, Altitude: 40, Weight: 1}}, Ambient: 0.1, Diffuse: 1}
	opts := MapOptions{Width: 160, Height: 120, Contours: contours, Interval: 150}
	opts.Lighting = north
	imgNorth, err := RenderMap(g, FullView(g), opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.Lighting = south
	imgSouth, err := RenderMap(g, FullView(g), opts)
	if err != nil {
		t.Fatal(err)
	}
	if string(imgNorth.Pix) == string(imgSouth.Pix) {
		t.Fatal("changing light direction did not change the rendered image")
	}
	for i := range before {
		if before[i] != g.Data[i] {
			t.Fatalf("elevation changed at index %d: %v -> %v", i, before[i], g.Data[i])
		}
	}
}

func TestAspectDirectionsProduceDistinctHues(t *testing.T) {
	east := AspectRGB(-1, 0) // downhill east
	south := AspectRGB(0, -1)
	west := AspectRGB(1, 0)
	if !(east.G > east.R && east.G > east.B) {
		t.Errorf("east aspect is not green-dominant: %+v", east)
	}
	if !(south.R > south.B) {
		t.Errorf("south aspect is not warm: %+v", south)
	}
	if !(west.R > west.G && west.B > west.G) {
		t.Errorf("west aspect is not violet: %+v", west)
	}
	flat := AspectRGB(0, 0)
	if math.Abs(flat.R-flat.G) > 0.02 || math.Abs(flat.G-flat.B) > 0.08 {
		t.Errorf("flat aspect should be neutral, got %+v", flat)
	}
}

func TestCliffViewFindsSteepStep(t *testing.T) {
	g := dem.New(100, 80)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if x >= 70 {
				g.Data[y*g.W+x] = 900
			}
		}
	}
	view := CliffView(g, 4.0/3.0)
	if view.X0 > 70 || view.X1 < 70 {
		t.Fatalf("cliff view %+v does not contain step at x=70", view)
	}
}

func TestRenderMapDimensionsAndClosure(t *testing.T) {
	g := dem.GenerateDemo()
	lo, hi := g.MinMax()
	contours := ExtractContours(g, ContourLevels(lo, hi, 200))
	img, err := RenderMap(g, FullView(g), MapOptions{
		Width: 321, Height: 241, Lighting: DefaultLighting(), Contours: contours,
		Interval: 200, MajorEvery: 5, Legend: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != (image.Pt(321, 241)) {
		t.Fatalf("image size = %v", got)
	}
}
