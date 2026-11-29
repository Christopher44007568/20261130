package main

import "testing"

// Two adjacent squares sharing the edge x=10 must rasterize into disjoint
// pixel sets with no gap along the seam: this is what guarantees that
// semi-transparent fills never bleed into a neighbour and never show the
// background through the shared edge.
func TestRasterizeAdjacentRegionsNoOverlapNoGap(t *testing.T) {
	left := Polygon{{0, 0}, {10, 0}, {10, 20}, {0, 20}}
	right := Polygon{{10, 0}, {20, 0}, {20, 20}, {10, 20}}
	cam := camera{scale: 1, cx: 10, cy: 10, w: 20, h: 20}
	const w, h = 20, 20
	idMap := make([]int, w*h)
	for i := range idMap {
		idMap[i] = -1
	}
	rasterizeRegion(left, cam, 0, idMap, w, h)
	rasterizeRegion(right, cam, 1, idMap, w, h)
	counts := map[int]int{}
	for _, id := range idMap {
		counts[id]++
	}
	if counts[-1] != 0 {
		t.Fatalf("gap pixels along seam: %d", counts[-1])
	}
	if counts[0] != 200 || counts[1] != 200 {
		t.Fatalf("want 200/200 split, got %d/%d", counts[0], counts[1])
	}
}

// Voronoi clipping must produce cells that share identical edge vertices.
func TestVoronoiCellsShareEdge(t *testing.T) {
	bound := Polygon{{0, 0}, {100, 0}, {100, 100}, {0, 100}}
	seeds := []Point{{25, 50}, {75, 50}}
	a := voronoiCell(bound, seeds[0], seeds)
	b := voronoiCell(bound, seeds[1], seeds)
	// The bisector of the two seeds is x=50; both cells must include the
	// points (50,0) and (50,100).
	has := func(poly Polygon, p Point) bool {
		for _, q := range poly {
			if dist2(p, q) < 1e-9 {
				return true
			}
		}
		return false
	}
	for _, p := range []Point{{50, 0}, {50, 100}} {
		if !has(a, p) || !has(b, p) {
			t.Fatalf("shared vertex %v missing: a=%v b=%v", p, a, b)
		}
	}
}

// The label placer must reject boxes that collide with placed ones.
func TestLabelPlacerCollision(t *testing.T) {
	lp := &labelPlacer{}
	first := rect{10, 10, 50, 30}
	lp.boxes = append(lp.boxes, first)
	if lp.free(rect{20, 15, 60, 35}, 4) {
		t.Fatal("overlapping box reported free")
	}
	if !lp.free(rect{100, 100, 140, 120}, 4) {
		t.Fatal("distant box reported occupied")
	}
}

// A label box inside a region must pass insidePoly; one crossing the
// boundary must fail. Geometry stays untouched either way.
func TestInsidePoly(t *testing.T) {
	poly := Polygon{{0, 0}, {100, 0}, {100, 100}, {0, 100}}
	cam := camera{scale: 1, cx: 50, cy: 50, w: 100, h: 100}
	if !insidePoly(rect{20, 20, 60, 40}, poly, cam) {
		t.Fatal("box fully inside rejected")
	}
	if insidePoly(rect{80, 20, 140, 40}, poly, cam) {
		t.Fatal("box crossing boundary accepted")
	}
}
