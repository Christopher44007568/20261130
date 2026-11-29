package main

import (
	"strings"
	"testing"
)

func TestConcentricRadii(t *testing.T) {
	p := DefaultSpec()
	if !(0 < p.MediumR && p.MediumR < p.WallR && p.WallR < p.InsulR) {
		t.Fatalf("radii not strictly nested: %+v", p)
	}
}

func TestInsulationNeverEntersValve(t *testing.T) {
	p := DefaultSpec()
	if !p.InsulationClearOfValve() {
		t.Fatal("insulation segment intersects valve body")
	}
	for _, s := range p.InsulationSegments() {
		if s[1] > p.ValveStart-p.ValveGap && s[0] < p.ValveStart {
			t.Errorf("left segment too close to valve: %v", s)
		}
		if s[0] < p.ValveEnd+p.ValveGap && s[1] > p.ValveEnd {
			t.Errorf("right segment too close to valve: %v", s)
		}
	}
}

// Cut faces and legend swatches must share the exact same color per material.
func TestCutFaceColorsMatchLegend(t *testing.T) {
	for _, m := range AllMaterials {
		if cutFill(m) != m.Color {
			t.Errorf("material %d: cut fill %s != legend color %s",
				m.ID, cutFill(m), m.Color)
		}
	}
}

// Every rendered view must contain each material color and section lines.
func TestViewsContainAllMaterials(t *testing.T) {
	p := DefaultSpec()
	views := map[string]*Canvas{
		"section":      renderSection(p),
		"longitudinal": renderLongitudinal(p),
		"joint":        renderJoint(p),
	}
	for name, c := range views {
		svg := c.String()
		for _, m := range AllMaterials {
			if !strings.Contains(svg, m.Color) {
				t.Errorf("%s: missing color %s of material %d", name, m.Color, m.ID)
			}
		}
		if !strings.Contains(svg, `stroke="#333333"`) {
			t.Errorf("%s: missing hatch section lines", name)
		}
	}
}

// The joint view must not draw any insulation rect overlapping the valve.
func TestJointInsulationGeometry(t *testing.T) {
	p := DefaultSpec()
	segs := p.InsulationSegments()
	if len(segs) != 2 {
		t.Fatalf("expected 2 insulation segments, got %d", len(segs))
	}
	if segs[0][1] >= p.ValveStart || segs[1][0] <= p.ValveEnd {
		t.Fatalf("insulation touches valve: %v vs [%v,%v]", segs, p.ValveStart, p.ValveEnd)
	}
}
