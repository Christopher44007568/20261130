package mri

import (
	"math"
	"sort"
)

// SliceEstimate is the robust exposure description of one source slice.
// The body median and IQR are insensitive to small bright lesions, unlike a
// global mean; background is anchored separately.
type SliceEstimate struct {
	Number        int     `json:"number"`
	Background    float64 `json:"background"`
	BodyMedian    float64 `json:"bodyMedian"`
	BodyQ25       float64 `json:"bodyQ25"`
	BodyQ75       float64 `json:"bodyQ75"`
	BodyIQR       float64 `json:"bodyIqr"`
	HighP995      float64 `json:"highP995"`
	BodyPixels    int     `json:"bodyPixels"`
	Gain          float64 `json:"gain"`
	Offset        float64 `json:"offset"`
	SourceHigh    float64 `json:"sourceHigh"`
	CorrectedHigh float64 `json:"correctedHigh"`
}

func Percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	p = clamp(p, 0, 1)
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	t := pos - float64(lo)
	return sorted[lo]*(1-t) + sorted[hi]*t
}

func sortedCopy(values []float64) []float64 {
	out := append([]float64(nil), values...)
	sort.Float64s(out)
	return out
}

// otsuThreshold estimates the background boundary without assuming that the
// image is exposure-normalized. The threshold is only used for body masking.
func otsuThreshold(values []float64) float64 {
	const bins = 256
	hist := make([]float64, bins)
	for _, v := range values {
		idx := int(clamp(v, 0, 0.999999) * bins)
		hist[idx]++
	}
	total := float64(len(values))
	if total == 0 {
		return 0.05
	}
	sum := 0.0
	for i, h := range hist {
		sum += (float64(i) + 0.5) / bins * h
	}
	sumB, wB := 0.0, 0.0
	bestVar, best := -1.0, 0.08
	for i, h := range hist {
		wB += h
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}
		center := (float64(i) + 0.5) / bins
		sumB += center * h
		mB := sumB / wB
		mF := (sum - sumB) / wF
		between := wB * wF * (mB - mF) * (mB - mF)
		if between > bestVar {
			bestVar = between
			best = center
		}
	}
	return best
}

func estimateSlice(sl Slice) SliceEstimate {
	allSorted := sortedCopy(sl.Pixels)
	bg := Percentile(allSorted, 0.01)
	high := Percentile(allSorted, 0.995)
	threshold := otsuThreshold(sl.Pixels)
	if threshold < bg+0.015 {
		threshold = bg + 0.015
	}
	body := make([]float64, 0, len(sl.Pixels)/2)
	for _, v := range sl.Pixels {
		if v > threshold {
			body = append(body, v)
		}
	}
	if len(body) < len(sl.Pixels)/20 {
		threshold = Percentile(allSorted, 0.2)
		body = body[:0]
		for _, v := range sl.Pixels {
			if v > threshold {
				body = append(body, v)
			}
		}
	}
	bodySorted := sortedCopy(body)
	est := SliceEstimate{
		Number:     sl.Number,
		Background: bg,
		HighP995:   high,
		BodyPixels: len(bodySorted),
		SourceHigh: high,
	}
	if len(bodySorted) == 0 {
		est.BodyMedian = Percentile(allSorted, 0.5)
		est.BodyQ25 = Percentile(allSorted, 0.25)
		est.BodyQ75 = Percentile(allSorted, 0.75)
	} else {
		est.BodyMedian = Percentile(bodySorted, 0.5)
		est.BodyQ25 = Percentile(bodySorted, 0.25)
		est.BodyQ75 = Percentile(bodySorted, 0.75)
	}
	est.BodyIQR = math.Max(est.BodyQ75-est.BodyQ25, 0.005)
	return est
}

func medianOf(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	s := sortedCopy(values)
	return Percentile(s, 0.5)
}
