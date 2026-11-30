package color

import (
	"math"
	"testing"
)

func TestLinearRoundTrip(t *testing.T) {
	for _, v := range []uint8{0, 1, 12, 64, 128, 200, 255} {
		got := FromLinear(ToLinear(v))
		if absInt(int(got), int(v)) > 1 {
			t.Fatalf("linear round trip %d -> %d", v, got)
		}
	}
}

func absInt(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func TestHSVOrdering(t *testing.T) {
	red := ToHSV(RGB{R: 220, G: 40, B: 40})
	if (red.H > 10 && red.H < 350) || red.S < 0.7 {
		t.Fatalf("unexpected red HSV: %+v", red)
	}
	gray := ToHSV(RGB{R: 120, G: 120, B: 120})
	if gray.S > 0.02 {
		t.Fatalf("neutral pixel should have zero saturation: %+v", gray)
	}
}

func TestSkinRule(t *testing.T) {
	cases := map[string]struct {
		px   RGB
		want bool
	}{
		"face":        {RGB{R: 190, G: 140, B: 105}, true},
		"red label":   {RGB{R: 178, G: 41, B: 43}, false},
		"dark hair":   {RGB{R: 30, G: 22, B: 18}, false},
		"background":  {RGB{R: 58, G: 59, B: 57}, false},
		"blue bottle": {RGB{R: 30, G: 90, B: 200}, false},
	}
	for name, tc := range cases {
		if got := IsSkin(tc.px); got != tc.want {
			t.Fatalf("%s: got %v want %v", name, got, tc.want)
		}
	}
}

func TestExposureClass(t *testing.T) {
	if ClassifyExposure(RGB{R: 255, G: 255, B: 255}) != ExposureHighlight {
		t.Fatal("white must be highlight")
	}
	if ClassifyExposure(RGB{R: 0, G: 0, B: 0}) != ExposureShadow {
		t.Fatal("black must be shadow")
	}
	if ClassifyExposure(RGB{R: 120, G: 110, B: 100}) != ExposureNormal {
		t.Fatal("mid tone must be normal")
	}
}

func TestDeltaEZero(t *testing.T) {
	c := RGB{R: 123, G: 200, B: 64}
	if d := DeltaE76(ToLab(c), ToLab(c)); math.Abs(d) > 1e-9 {
		t.Fatalf("identical colors must have zero delta E, got %f", d)
	}
}
