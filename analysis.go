package main

import "math"

// ArcRange is a contiguous angular interval, possibly wrapping 360->0.
type ArcRange struct {
	StartDeg float64 `json:"startDegrees"`
	EndDeg   float64 `json:"endDegrees"`
	Wrap     bool    `json:"wrap"`
}

// flagRanges collects the circular runs where flag(sample) is true.
func flagRanges(samples []Sample, step float64, flag func(Sample) bool) []ArcRange {
	n := len(samples)
	trueCount := 0
	for _, s := range samples {
		if flag(s) {
			trueCount++
		}
	}
	if trueCount == 0 {
		return nil
	}
	if trueCount == n {
		return []ArcRange{{StartDeg: 0, EndDeg: 360, Wrap: false}}
	}
	// Rotate so index 0 is a false sample; runs then never wrap the slice.
	start := 0
	for flag(samples[start]) {
		start++
	}
	var ranges []ArcRange
	i := 0
	for i < n {
		idx := (start + i) % n
		if flag(samples[idx]) {
			j := i
			for j < n && flag(samples[(start+j)%n]) {
				j++
			}
			first := samples[(start+i)%n].AngleDeg
			end := math.Mod(samples[(start+j-1)%n].AngleDeg+step, 360)
			ranges = append(ranges, ArcRange{
				StartDeg: first,
				EndDeg:   end,
				Wrap:     end <= first,
			})
			i = j
		} else {
			i++
		}
	}
	return ranges
}

// Analysis summarises the fit over all samples.
type Analysis struct {
	MinClearanceMM       float64    `json:"minClearanceMM"`
	MaxClearanceMM       float64    `json:"maxClearanceMM"`
	NominalClearanceMM   float64    `json:"nominalClearanceMM"`
	WorstAngleDeg        float64    `json:"worstAngleDegrees"`
	InterferenceSamples  int        `json:"interferenceSamples"`
	InterferenceFraction float64    `json:"interferenceFraction"`
	InterferenceDeg      float64    `json:"interferenceDegrees"`
	InterferenceRanges   []ArcRange `json:"interferenceRanges"`
	ShaftDevMinMM        float64    `json:"shaftDevMinMM"`
	ShaftDevMaxMM        float64    `json:"shaftDevMaxMM"`
	BoreDevMinMM         float64    `json:"boreDevMinMM"`
	BoreDevMaxMM         float64    `json:"boreDevMaxMM"`
	ShaftOOTSamples      int        `json:"shaftOutOfToleranceSamples"`
	BoreOOTSamples       int        `json:"boreOutOfToleranceSamples"`
	ShaftOOTRanges       []ArcRange `json:"shaftOutOfToleranceRanges"`
	BoreOOTRanges        []ArcRange `json:"boreOutOfToleranceRanges"`
	Sampling             int        `json:"sampling"`
}

// Analyze reduces the samples to fit statistics. All classification
// uses true (unscaled) clearances; display magnification never enters.
func Analyze(samples []Sample) Analysis {
	a := Analysis{Sampling: len(samples), NominalClearanceMM: boreNominalR - shaftNominalR}
	a.MinClearanceMM = math.Inf(1)
	a.MaxClearanceMM = math.Inf(-1)
	a.ShaftDevMinMM, a.BoreDevMinMM = math.Inf(1), math.Inf(1)
	a.ShaftDevMaxMM, a.BoreDevMaxMM = math.Inf(-1), math.Inf(-1)
	step := 360.0 / float64(len(samples))
	for _, s := range samples {
		if s.Clearance < a.MinClearanceMM {
			a.MinClearanceMM = s.Clearance
			a.WorstAngleDeg = s.AngleDeg
		}
		a.MaxClearanceMM = math.Max(a.MaxClearanceMM, s.Clearance)
		a.ShaftDevMinMM = math.Min(a.ShaftDevMinMM, s.ShaftDev)
		a.ShaftDevMaxMM = math.Max(a.ShaftDevMaxMM, s.ShaftDev)
		a.BoreDevMinMM = math.Min(a.BoreDevMinMM, s.BoreDev)
		a.BoreDevMaxMM = math.Max(a.BoreDevMaxMM, s.BoreDev)
		if s.Interference() {
			a.InterferenceSamples++
		}
		if s.ShaftOOT() {
			a.ShaftOOTSamples++
		}
		if s.BoreOOT() {
			a.BoreOOTSamples++
		}
	}
	a.InterferenceFraction = float64(a.InterferenceSamples) / float64(len(samples))
	a.InterferenceDeg = a.InterferenceFraction * 360
	a.InterferenceRanges = flagRanges(samples, step, Sample.Interference)
	a.ShaftOOTRanges = flagRanges(samples, step, Sample.ShaftOOT)
	a.BoreOOTRanges = flagRanges(samples, step, Sample.BoreOOT)
	return a
}

// CheckScaleInvariance verifies that magnifying the display geometry
// about the nominal radius leaves the true fit recoverable to float
// precision, i.e. dimension scaling cannot change the real fit.
func CheckScaleInvariance(samples []Sample, scales []float64) (maxErr float64, ok bool) {
	nominalClear := boreNominalR - shaftNominalR
	for _, scale := range scales {
		for _, s := range samples {
			dShaft := DisplayRadius(shaftNominalR, s.ShaftDev, scale)
			dBore := DisplayRadius(boreNominalR, s.BoreDev, scale)
			recovered := (dBore-boreNominalR)/scale - (dShaft-shaftNominalR)/scale
			err := math.Abs(recovered - (s.Clearance - nominalClear))
			if err > maxErr {
				maxErr = err
			}
		}
	}
	return maxErr, maxErr < 1e-9
}
