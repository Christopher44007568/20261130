package main

import "testing"

func TestInscriptionGroovesRepelPatina(t *testing.T) {
	solver := newSurfaceSolver()
	for _, g := range solver.glyphs {
		for _, stroke := range g.segments {
			u := (stroke.ax + stroke.bx) * 0.5
			v := (stroke.ay + stroke.by) * 0.5
			s := solver.Sample(u, v)
			if s.Groove < 0.65 {
				t.Fatalf("groove mask %.3f too weak at %.3f,%.3f", s.Groove, u, v)
			}
			if s.Patina > 0.06 {
				t.Fatalf("patina %.3f covers inscription at %.3f,%.3f", s.Patina, u, v)
			}
		}
	}
}

func TestMaterialClassesArePopulated(t *testing.T) {
	solver := newSurfaceSolver()
	grid := newFieldGrid(640, 320, 0, 0, 1, 1, true, solver)
	stats := materialStatistics(grid)
	total := grid.W * grid.H
	for _, s := range stats {
		pct := 100 * float64(s.count) / float64(total)
		t.Logf("%-22s %.1f%%", s.label, pct)
		if pct < 1 {
			t.Fatalf("material class %s is effectively absent (%.2f%%)", s.label, pct)
		}
	}
	sum := 0
	for _, s := range stats {
		sum += s.count
	}
	if sum != total {
		t.Fatalf("class counts sum to %d, want %d", sum, total)
	}
}

func TestMetalIsExposedInCracksAndGaps(t *testing.T) {
	solver := newSurfaceSolver()
	openMetal := 0
	coveredMetal := 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			s := solver.Sample((float64(x)+0.5)/400, (float64(y)+0.5)/200)
			if s.CrackCore > 0.6 || s.Gap > 0.7 {
				openMetal++
				if s.Patina < 0.25 {
					coveredMetal++
				}
			}
		}
	}
	if openMetal == 0 {
		t.Fatal("no crack or flake gaps generated")
	}
	if float64(coveredMetal)/float64(openMetal) < 0.90 {
		t.Fatalf("only %d of %d exposed-metal samples stay uncovered", coveredMetal, openMetal)
	}
}
