package garden

import (
	"testing"
)

func TestPondingGrowsWithRainAndStaysInsideParapet(t *testing.T) {
	layout := DefaultLayout()
	field := BuildField(layout)
	light := Simulate(field, 18)
	heavy := Simulate(field, 144)
	t.Logf("light max=%.1fmm wet=%d outflow=%.0fL balance=%.4f",
		light.MaxDepthMM, light.WetCells, light.OutflowL, light.BalanceErrL)
	t.Logf("heavy max=%.1fmm wet=%d outflow=%.0fL balance=%.4f",
		heavy.MaxDepthMM, heavy.WetCells, heavy.OutflowL, heavy.BalanceErrL)
	if heavy.MaxDepthMM <= light.MaxDepthMM {
		t.Fatalf("heavy rain should pond deeper: light=%.2f heavy=%.2f", light.MaxDepthMM, heavy.MaxDepthMM)
	}
	if heavy.WetCells <= light.WetCells {
		t.Fatalf("heavy rain should wet more cells: light=%d heavy=%d", light.WetCells, heavy.WetCells)
	}
	if heavy.MaxDepthMM > 180 {
		t.Fatalf("ponding depth is not credible for a drained roof: %.1fmm", heavy.MaxDepthMM)
	}
	for i := range heavy.Water {
		if !field.Inside[i] && heavy.Water[i] > 0 {
			t.Fatalf("water escaped the parapet at grid cell %d", i)
		}
	}
}

func TestVegetationShadowAvoidsDrainageDirections(t *testing.T) {
	layout := DefaultLayout()
	for y := 0.0; y < WorldH; y += 0.025 {
		for x := 0.0; x < WorldW; x += 0.025 {
			if layout.DrainAt(x, y) && layout.TreeShadowAt(x, y) {
				t.Fatalf("tree shadow crosses the drain at %.2f, %.2f", x, y)
			}
		}
	}
}
