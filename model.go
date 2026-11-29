package main

import "math"

// Nominal model, millimetres. Shaft inside a bearing-housing bore.
const (
	shaftNominalR = 20.0
	boreNominalR  = 20.018
	housingOuterR = 27.0
	shaftTol      = 0.021 // +/- radial tolerance
	boreTol       = 0.021
)

// Harmonic is one Fourier term of a radial deviation field:
// Amplitude * cos(Order*theta - Phase).
type Harmonic struct {
	Amplitude float64 `json:"amplitudeMM"`
	Order     int     `json:"order"`
	PhaseDeg  float64 `json:"phaseDegrees"`
}

// DeviationField maps an angle to a signed radial deviation.
// Sign convention is identical for both parts: a POSITIVE deviation
// moves the surface point radially OUTWARD from the nominal circle.
// For the shaft that removes clearance; for the bore it adds clearance.
type DeviationField []Harmonic

// At evaluates the field at angle thetaDeg (degrees).
func (f DeviationField) At(thetaDeg float64) float64 {
	sum := 0.0
	for _, h := range f {
		sum += h.Amplitude * math.Cos((float64(h.Order)*thetaDeg-h.PhaseDeg)*math.Pi/180.0)
	}
	return sum
}

var (
	shaftField = DeviationField{
		{0.014, 1, 30}, // eccentricity
		{0.009, 2, 80}, // ovality
		{0.011, 3, 0},  // 3-lobe
		{0.004, 5, 45}, // waviness
	}
	boreField = DeviationField{
		{0.012, 1, 200},
		{0.010, 2, 10},
		{0.008, 3, 140},
		{0.003, 4, 260},
	}
)

// Sample is one angular probe of the assembled pair.
type Sample struct {
	AngleDeg  float64
	ShaftDev  float64
	BoreDev   float64
	ShaftR    float64
	BoreR     float64
	Clearance float64 // BoreR - ShaftR; negative means interference
}

func (s Sample) Interference() bool { return s.Clearance < 0 }
func (s Sample) ShaftOOT() bool     { return math.Abs(s.ShaftDev) > shaftTol }
func (s Sample) BoreOOT() bool      { return math.Abs(s.BoreDev) > boreTol }

// SampleClearance probes the fit at n equally spaced angles.
func SampleClearance(n int) []Sample {
	out := make([]Sample, n)
	step := 360.0 / float64(n)
	for i := range out {
		a := float64(i) * step
		sd := shaftField.At(a)
		bd := boreField.At(a)
		out[i] = Sample{
			AngleDeg:  a,
			ShaftDev:  sd,
			BoreDev:   bd,
			ShaftR:    shaftNominalR + sd,
			BoreR:     boreNominalR + bd,
			Clearance: (boreNominalR + bd) - (shaftNominalR + sd),
		}
	}
	return out
}

// DisplayRadius maps a true radius to its exaggerated display radius.
// Deviations are magnified about the nominal radius, identically for
// both parts, so the transform is affine and exactly invertible:
// the true fit relation is never altered by visual magnification.
func DisplayRadius(nominal, deviation, scale float64) float64 {
	return nominal + scale*deviation
}

// TrueDeviation inverts DisplayRadius.
func TrueDeviation(displayRadius, nominal, scale float64) float64 {
	return (displayRadius - nominal) / scale
}
