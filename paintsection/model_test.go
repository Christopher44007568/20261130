package main

import "testing"

func TestLayerThicknessOrder(t *testing.T) {
	if thkVarnish <= 0 || thkUpper <= 0 || thkLower <= 0 || thkSupport <= 0 {
		t.Fatal("all layers must have a positive, distinct thickness")
	}
	want := thkVarnish + thkUpper + thkLower + thkSupport
	if thkTotal != want {
		t.Fatalf("total thickness %v != sum %v", thkTotal, want)
	}
	bounds := []float64{
		layerBottom(LayerVarnish),
		layerBottom(LayerUpper),
		layerBottom(LayerLower),
		layerBottom(LayerSupport),
	}
	for i := 1; i < len(bounds); i++ {
		if bounds[i] <= bounds[i-1] {
			t.Fatalf("layer boundaries must be strictly increasing: %v", bounds)
		}
	}
}

func TestCracksNeverReachSupport(t *testing.T) {
	pigmentBottom := layerBottom(LayerUpper) // varnish + upper pigment = 55 um
	for _, sc := range sectionCracks {
		if sc.depthUM <= 0 {
			t.Errorf("%s: depth must be positive", sc.id)
		}
		if sc.depthUM >= pigmentBottom {
			t.Errorf("%s: crack depth %v um reaches the support boundary %v um",
				sc.id, sc.depthUM, pigmentBottom)
		}
		if sc.depthUM <= thkVarnish {
			t.Errorf("%s: crack should enter the upper pigment layer", sc.id)
		}
	}
}

func TestCrackSurfacePositionsOrdered(t *testing.T) {
	cracks := buildMajorCracks()
	if len(cracks) != len(sectionCracks) {
		t.Fatalf("got %d major cracks, want %d", len(cracks), len(sectionCracks))
	}
	inter := crackIntersections(cracks)
	for i, p := range inter {
		if p.Y != sectionCutY {
			t.Errorf("%s: intersection y=%d, want %d", cracks[i].ID, p.Y, sectionCutY)
		}
		if i > 0 && p.X <= inter[i-1].X {
			t.Fatalf("crack order must stay C1..C4 along the cut line")
		}
	}
}

func TestDeterministicOutputs(t *testing.T) {
	a := buildMajorCracks()
	b := buildMajorCracks()
	for i := range a {
		if a[i].SurfaceX != b[i].SurfaceX || len(a[i].Jagged) != len(b[i].Jagged) {
			t.Fatal("crack generation must be deterministic across runs")
		}
	}
}
