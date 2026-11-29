package main

import (
	"math"
	"testing"
)

// Positive deviation must mean "surface outward" for BOTH parts:
// more shaft material removes clearance, more bore material adds it.
func TestSignConventionConsistent(t *testing.T) {
	base := SampleClearance(720)
	for i, s := range base {
		plusShaft := (boreNominalR + s.BoreDev) - (shaftNominalR + s.ShaftDev + 0.001)
		plusBore := (boreNominalR + s.BoreDev + 0.001) - (shaftNominalR + s.ShaftDev)
		if plusShaft >= s.Clearance {
			t.Fatalf("sample %d: +shaft deviation must reduce clearance", i)
		}
		if plusBore <= s.Clearance {
			t.Fatalf("sample %d: +bore deviation must increase clearance", i)
		}
	}
}

// Display magnification must not change the true fit: the display
// transform is affine about the nominal radius and exactly invertible.
func TestScaleInvariance(t *testing.T) {
	samples := SampleClearance(1440)
	err, ok := CheckScaleInvariance(samples, []float64{1, 2, 4, 8, 16, 64})
	if !ok {
		t.Fatalf("fit not recoverable after magnification, max err %g", err)
	}
	a1 := Analyze(samples)
	// Re-derive samples from magnified display geometry and re-classify.
	for _, scale := range []float64{4, 8, 16} {
		back := make([]Sample, len(samples))
		for i, s := range samples {
			dS := DisplayRadius(shaftNominalR, s.ShaftDev, scale)
			dB := DisplayRadius(boreNominalR, s.BoreDev, scale)
			sd := TrueDeviation(dS, shaftNominalR, scale)
			bd := TrueDeviation(dB, boreNominalR, scale)
			back[i] = Sample{AngleDeg: s.AngleDeg, ShaftDev: sd, BoreDev: bd,
				ShaftR: shaftNominalR + sd, BoreR: boreNominalR + bd,
				Clearance: (boreNominalR + bd) - (shaftNominalR + sd)}
		}
		a2 := Analyze(back)
		if a1.InterferenceSamples != a2.InterferenceSamples ||
			math.Abs(a1.MinClearanceMM-a2.MinClearanceMM) > 1e-9 ||
			a1.WorstAngleDeg != a2.WorstAngleDeg {
			t.Fatalf("scale %v changed the fit classification", scale)
		}
	}
}

func TestInterferenceDetected(t *testing.T) {
	a := Analyze(SampleClearance(1440))
	if a.InterferenceSamples == 0 {
		t.Fatal("expected interference somewhere with the demo fields")
	}
	if len(a.InterferenceRanges) == 0 {
		t.Fatal("expected at least one interference range")
	}
	if a.MaxClearanceMM <= a.NominalClearanceMM {
		t.Fatal("expected some angles with above-nominal clearance")
	}
}

func TestFlagRangesWrap(t *testing.T) {
	samples := make([]Sample, 360)
	for i := range samples {
		dev := 1.0
		if i >= 350 || i <= 10 {
			dev = -1.0
		}
		samples[i] = Sample{AngleDeg: float64(i), ShaftDev: dev}
	}
	ranges := flagRanges(samples, 1, func(s Sample) bool { return s.ShaftDev < 0 })
	if len(ranges) != 1 || !ranges[0].Wrap {
		t.Fatalf("expected one wrapping range, got %+v", ranges)
	}
}
