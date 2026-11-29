package main

import (
	"math"
	"testing"
)

func TestUnwrapPreventsPiFlip(t *testing.T) {
	prev := math.Pi - 0.04
	raw := -math.Pi + 0.04
	got := stableAngle(prev, raw)
	if math.Abs(got-prev) > 0.09 {
		t.Fatalf("angle jumped across the branch cut: prev=%v got=%v", prev, got)
	}
}

func TestWindLengthAndPaletteAreOrdered(t *testing.T) {
	if windLength(calmSpeed) != 0 {
		t.Fatal("calm wind must not receive an arrow length")
	}
	low, mid, gale := windLength(2), windLength(6), windLength(15)
	if !(low < mid && mid < gale) {
		t.Fatalf("wind length is not monotonic: %v %v %v", low, mid, gale)
	}
	if gale > 16 {
		t.Fatalf("wind length escaped its cap: %v", gale)
	}
	normal := speedColor(6)
	strong := speedColor(13)
	if normal.B <= normal.R || strong.R <= strong.B {
		t.Fatalf("palette does not separate normal and gale winds: %+v %+v", normal, strong)
	}
}

func TestDensityThinningIsStableAndSparse(t *testing.T) {
	view := demoViews()[0]
	first := thinSeeds(view, 6)
	second := thinSeeds(view, 6)
	if len(first) != len(second) {
		t.Fatalf("thinning is not deterministic: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].key != second[i].key {
			t.Fatalf("seed %d changed between runs", i)
		}
	}
	rawCols := int((CanvasWidth-6)/6) + 1
	rawRows := int((CanvasHeight-6)/6) + 1
	if len(first) >= rawCols*rawRows/3 {
		t.Fatalf("density was not reduced enough: kept %d of roughly %d", len(first), rawCols*rawRows)
	}
	minDist := view.Spacing * 0.76
	for i := range first {
		for j := i + 1; j < len(first); j++ {
			if d := first[i].screen.Sub(first[j].screen).Length(); d < minDist-1e-9 {
				t.Fatalf("overlapping seeds at %v and %v: %.3f < %.3f",
					first[i].screen, first[j].screen, d, minDist)
			}
		}
	}
	if len(first) <= len(thinSeeds(demoViews()[1], 6)) ||
		len(thinSeeds(demoViews()[1], 6)) <= len(thinSeeds(demoViews()[2], 6)) {
		t.Fatal("sample count must fall as the camera zooms out")
	}
}

func TestArrowsNeverEnterLand(t *testing.T) {
	mapLand := buildPortMap()
	layers := newLayers(mapLand, demoViews())
	for _, layer := range layers {
		prev := map[uint64]float64{}
		for frame := 0; frame < TotalFrames; frame++ {
			for _, s := range layer.BuildSamples(frame, prev) {
				if s.Arrow.Calm {
					if !calmMarkerClear(s.Arrow.Center, s.Arrow.CalmRadius, layer.Land) {
						t.Fatalf("calm marker touches land at %v", s.Arrow.Center)
					}
					continue
				}
				if !arrowClear(s.Arrow, layer.Land) {
					t.Fatalf("arrow %v enters land at frame %d", s.Screen, frame)
				}
			}
		}
	}
}

func TestArrowIsClippedAgainstNearbyCoast(t *testing.T) {
	coast := Land{Polygons: []Polygon{{Points: []Vec2{
		{X: 10, Y: 0}, {X: 30, Y: 0}, {X: 30, Y: 20}, {X: 10, Y: 20},
	}}}}
	arrow, ok := fitArrow(Vec2{X: 5, Y: 10}, 0, 16, arrowWidth, coast)
	if !ok {
		t.Fatal("a water-side arrow should be shortened, not discarded")
	}
	if arrow.Length >= 10 {
		t.Fatalf("arrow was not shortened enough: %v", arrow.Length)
	}
	if !arrowClear(arrow, coast) {
		t.Fatal("shortened arrow still intersects land")
	}
	if _, ok := fitArrow(Vec2{X: 15, Y: 10}, 0, 16, arrowWidth, coast); ok {
		t.Fatal("an arrow anchored on land must be rejected")
	}
}
