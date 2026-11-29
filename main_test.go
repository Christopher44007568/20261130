package main

import "testing"

func buildFixture(t *testing.T) (*DEM, []float64, []int8, []float64, *Network) {
	t.Helper()
	dem := GenerateDEM(128, 128, 42)
	filled := PriorityFill(dem)
	dir := FlowDir(filled, dem.W, dem.H)
	acc := FlowAccum(filled, dir, dem.W, dem.H)
	net := ExtractNetwork(dir, acc, dem.W, dem.H, 60)
	if len(net.Segs) == 0 {
		t.Fatal("no reaches extracted")
	}
	return dem, filled, dir, acc, net
}

func TestPriorityFillNeverLowers(t *testing.T) {
	dem := GenerateDEM(64, 64, 7)
	filled := PriorityFill(dem)
	for i, e := range dem.Elev {
		if filled[i] < e {
			t.Fatalf("cell %d lowered: %v < %v", i, filled[i], e)
		}
	}
}

func TestFlowDirAlwaysDownhill(t *testing.T) {
	dem := GenerateDEM(64, 64, 9)
	filled := PriorityFill(dem)
	dir := FlowDir(filled, dem.W, dem.H)
	for i, d := range dir {
		if d < 0 {
			continue
		}
		j := (i/dem.W+dirDY[d])*dem.W + i%dem.W + dirDX[d]
		if filled[j] >= filled[i] {
			t.Fatalf("cell %d flows non-downhill: %v -> %v", i, filled[i], filled[j])
		}
	}
}

func TestStrahlerOrder(t *testing.T) {
	net := &Network{W: 4, H: 1}
	mk := func(id, down int, ups ...int) {
		net.Segs = append(net.Segs, &Segment{ID: id, Down: down, Ups: ups, Cells: [][2]int{{id, 0}}})
	}
	mk(0, 2)        // leaf -> order 1
	mk(1, 2)        // leaf -> order 1
	mk(2, 4, 0, 1)  // 1+1 -> order 2
	mk(3, 4)        // leaf -> order 1
	mk(4, -1, 2, 3) // 2+1 -> order 2
	net.ComputeOrders()
	want := []int{1, 1, 2, 1, 2}
	for i, w := range want {
		if net.Segs[i].Order != w {
			t.Fatalf("seg %d order = %d, want %d", i, net.Segs[i].Order, w)
		}
	}
	// Two order-2 tributaries create order 3.
	net.Segs = append(net.Segs, &Segment{ID: 5, Down: -1, Ups: []int{2, 4}, Cells: [][2]int{{0, 0}}})
	net.ComputeOrders()
	if net.Segs[5].Order != 3 {
		t.Fatalf("seg 5 order = %d, want 3", net.Segs[5].Order)
	}
}

func TestSeasonKeepsTopology(t *testing.T) {
	_, _, _, _, net := buildFixture(t)
	topology := func() [][2]int {
		var sig [][2]int
		for _, s := range net.Segs {
			sig = append(sig, s.Cells[0], s.Cells[len(s.Cells)-1], [2]int{s.Order, s.Down})
		}
		return sig
	}
	before := topology()
	wDry := net.Width(net.Segs[len(net.Segs)-1], seasonScale["dry"])
	wWet := net.Width(net.Segs[len(net.Segs)-1], seasonScale["wet"])
	if wWet <= wDry {
		t.Fatalf("wet width %v should exceed dry width %v", wWet, wDry)
	}
	after := topology()
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("topology changed at seg %d: %v != %v", i, before[i], after[i])
		}
	}
}

func TestValidateFindsInjectedErrors(t *testing.T) {
	dem, filled, _, _, net := buildFixture(t)
	clean := NewObservedNet(net)
	if errs := clean.Validate(dem, filled); len(errs) != 0 {
		t.Fatalf("clean network flagged %d errors", len(errs))
	}
	dirty := NewObservedNet(net)
	dirty.InjectErrors(dem, 42, 2, 2)
	errs := dirty.Validate(dem, filled)
	seen := map[ErrKind]bool{}
	for _, e := range errs {
		seen[e.Kind] = true
	}
	if !seen[ErrBackflow] {
		t.Fatal("reversed reach not detected as backflow")
	}
	if !seen[ErrRidgeCross] {
		t.Fatal("offset reach not detected as ridge crossing")
	}
}
