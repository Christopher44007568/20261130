package mri

import (
	"fmt"
	"math"
)

type ProcessedSeries struct {
	Source     Series
	Corrected  []Slice
	Errors     []Slice
	Estimates  []SliceEstimate
	Window     Window
	ErrorScale float64
	MeanError  float64
	MaxError   float64
}

// Process estimates exposure from robust tissue statistics, applies a
// series-wide affine correction, and keeps a per-pixel correction residual.
func Process(source Series) (*ProcessedSeries, error) {
	if err := source.Validate(); err != nil {
		return nil, err
	}
	estimates := make([]SliceEstimate, len(source.Slices))
	backgrounds := make([]float64, len(source.Slices))
	medians := make([]float64, len(source.Slices))
	for i, sl := range source.Slices {
		est := estimateSlice(sl)
		estimates[i] = est
		backgrounds[i] = est.Background
		medians[i] = est.BodyMedian
	}
	refBackground := medianOf(backgrounds)
	refMedian := medianOf(medians)
	refSpan := math.Max(refMedian-refBackground, 0.035)
	if !finite(refBackground) || !finite(refMedian) {
		return nil, fmt.Errorf("无法从源序列估计稳定曝光")
	}

	processed := &ProcessedSeries{
		Source:    source,
		Estimates: estimates,
	}
	processed.Corrected = make([]Slice, len(source.Slices))
	processed.Errors = make([]Slice, len(source.Slices))
	allForWindow := make([]float64, 0, len(source.Slices)*source.Width*source.Height/3)
	bodyFloors := make([]float64, 0, len(source.Slices))
	totalErr, totalCount, maxErr := 0.0, 0, 0.0

	for i, sl := range source.Slices {
		est := &processed.Estimates[i]
		srcSpan := est.BodyMedian - est.Background
		if srcSpan < 0.012 {
			srcSpan = math.Max(est.BodyIQR, 0.012)
		}
		gain := refSpan / srcSpan
		gain = clamp(gain, 0.48, 2.35)
		offset := refBackground - gain*est.Background
		est.Gain = gain
		est.Offset = offset
		est.CorrectedHigh = clamp01(gain*est.HighP995 + offset)
		sourceFloor := est.Background + 0.08*(est.BodyMedian-est.Background)
		floor := offset + gain*sourceFloor
		bodyFloors = append(bodyFloors, floor)

		corrected := Slice{
			Number:     sl.Number,
			PositionMM: sl.PositionMM,
			SourceName: sl.SourceName,
			Width:      sl.Width,
			Height:     sl.Height,
			Pixels:     make([]float64, len(sl.Pixels)),
		}
		errSlice := Slice{
			Number:     sl.Number,
			PositionMM: sl.PositionMM,
			SourceName: sl.SourceName,
			Width:      sl.Width,
			Height:     sl.Height,
			Pixels:     make([]float64, len(sl.Pixels)),
		}
		for j, raw := range sl.Pixels {
			value := offset + gain*raw
			corrected.Pixels[j] = value
			diff := math.Abs(value - raw)
			errSlice.Pixels[j] = diff
			totalErr += diff
			totalCount++
			if diff > maxErr {
				maxErr = diff
			}
			if j%3 == 0 && raw > sourceFloor {
				allForWindow = append(allForWindow, value)
			}
		}
		processed.Corrected[i] = corrected
		processed.Errors[i] = errSlice
	}

	windowValues := sortedCopy(allForWindow)
	if len(windowValues) == 0 {
		return nil, fmt.Errorf("序列中没有可用的体部像素")
	}
	backgroundFloor := medianOf(bodyFloors)
	tissueHigh := Percentile(windowValues, 0.90)
	tissueMedian := Percentile(windowValues, 0.50)
	displayHigh := tissueHigh + 2.0*math.Max(tissueHigh-tissueMedian, 0.035)
	processed.Window = Window{
		Background:   backgroundFloor,
		TissueLow:    Percentile(windowValues, 0.20),
		TissueMedian: tissueMedian,
		TissueHigh:   tissueHigh,
		DisplayHigh:  displayHigh,
		LesionBoost:  1.0,
	}
	processed.Window.TissueLow = math.Max(processed.Window.TissueLow, backgroundFloor+0.01)
	processed.Window.TissueMedian = math.Max(processed.Window.TissueMedian, processed.Window.TissueLow+0.01)
	processed.Window.TissueHigh = math.Max(processed.Window.TissueHigh, processed.Window.TissueMedian+0.01)
	if processed.Window.DisplayHigh <= processed.Window.TissueHigh {
		processed.Window.DisplayHigh = processed.Window.TissueHigh + 0.05
	}
	errorValues := make([]float64, 0, len(windowValues))
	for _, sl := range processed.Errors {
		for j, v := range sl.Pixels {
			if j%3 == 0 {
				errorValues = append(errorValues, v)
			}
		}
	}
	processed.ErrorScale = math.Max(Percentile(sortedCopy(errorValues), 0.985), 0.015)
	if totalCount > 0 {
		processed.MeanError = totalErr / float64(totalCount)
	}
	processed.MaxError = maxErr
	return processed, nil
}

// FrameAtZ interpolates only the two slices that bracket z. Physical position,
// rather than a separately maintained cursor, is the source of truth.
func (p *ProcessedSeries) FrameAtZ(z float64) Frame {
	n := len(p.Corrected)
	if n == 0 {
		return Frame{}
	}
	if z <= p.Corrected[0].PositionMM {
		return p.frameAt(nil, &p.Corrected[0], nil, &p.Errors[0], 0, 1, 0)
	}
	if z >= p.Corrected[n-1].PositionMM {
		return p.frameAt(nil, &p.Corrected[n-1], nil, &p.Errors[n-1], 0, n-1, 0)
	}
	for i := 0; i < n-1; i++ {
		a := p.Corrected[i]
		b := p.Corrected[i+1]
		if z < a.PositionMM || z > b.PositionMM {
			continue
		}
		span := b.PositionMM - a.PositionMM
		alpha := 0.0
		if span > 0 {
			alpha = (z - a.PositionMM) / span
		}
		return p.frameAt(&a, &b, &p.Errors[i], &p.Errors[i+1], alpha, i, i+1)
	}
	return p.frameAt(nil, &p.Corrected[n-1], nil, &p.Errors[n-1], 0, n-1, n-1)
}

func (p *ProcessedSeries) frameAt(a, b, errA, errB *Slice, alpha float64, lowIdx, highIdx int) Frame {
	if a == nil {
		a = b
	}
	if b == nil {
		b = a
	}
	if errA == nil {
		errA = errB
	}
	if errB == nil {
		errB = errA
	}
	alpha = clamp(alpha, 0, 1)
	width, height := a.Width, a.Height
	if alpha >= 0.9999 {
		a = b
		errA = errB
		lowIdx = highIdx
		alpha = 0
	} else if alpha <= 0.0001 {
		b = a
		errB = errA
		highIdx = lowIdx
		alpha = 0
	}
	out := Frame{
		Position:     float64(lowIdx+1) + alpha,
		ZMM:          a.PositionMM*(1-alpha) + b.PositionMM*alpha,
		LowSlice:     a.Number,
		HighSlice:    b.Number,
		Alpha:        alpha,
		Width:        width,
		Height:       height,
		Corrected:    make([]float64, len(a.Pixels)),
		Error:        make([]float64, len(a.Pixels)),
		Interpolated: alpha > 0.0001 && alpha < 0.9999,
	}
	if !out.Interpolated {
		copy(out.Corrected, a.Pixels)
		copy(out.Error, errA.Pixels)
	} else {
		threshold := p.Window.displayThreshold()
		for i := range out.Corrected {
			va, vb := a.Pixels[i], b.Pixels[i]
			linear := va*(1-alpha) + vb*alpha
			hi := math.Max(va, vb)
			if hi > threshold {
				// A compact hyperintense structure appears in only one of the
				// bracketing slices. A conservative luminance floor prevents
				// the interpolation from making it dimmer than either source.
				contrast := clamp((hi-threshold)/(p.Window.DisplayHigh-threshold+1e-6), 0, 1)
				retain := 0.62 + 0.30*contrast
				linear = math.Max(linear, hi*retain)
			}
			out.Corrected[i] = linear
			ea, eb := errA.Pixels[i], errB.Pixels[i]
			interpUncertainty := math.Abs(vb-va) * alpha * (1 - alpha) * 0.22
			out.Error[i] = ea*(1-alpha) + eb*alpha + interpUncertainty
		}
	}
	for _, v := range out.Error {
		out.MeanError += v
		if v > out.MaxError {
			out.MaxError = v
		}
	}
	if len(out.Error) > 0 {
		out.MeanError /= float64(len(out.Error))
	}
	return out
}

func (p *ProcessedSeries) NearestSlice(z float64) int {
	if len(p.Corrected) == 0 {
		return 0
	}
	best, bestDist := 0, math.Abs(z-p.Corrected[0].PositionMM)
	for i := 1; i < len(p.Corrected); i++ {
		d := math.Abs(z - p.Corrected[i].PositionMM)
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}
