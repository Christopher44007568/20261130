package mri

import "math"

// Window is a series-wide piecewise tissue map. Using one shared map prevents
// per-slice auto-windowing from becoming another source of cine flicker.
type Window struct {
	Background   float64 `json:"background"`
	TissueLow    float64 `json:"tissueLow"`
	TissueMedian float64 `json:"tissueMedian"`
	TissueHigh   float64 `json:"tissueHigh"`
	DisplayHigh  float64 `json:"displayHigh"`
	LesionBoost  float64 `json:"lesionBoost"`
}

func DefaultWindow() Window {
	return Window{
		Background:   0.05,
		TissueLow:    0.20,
		TissueMedian: 0.42,
		TissueHigh:   0.68,
		DisplayHigh:  0.90,
		LesionBoost:  1,
	}
}

// Apply maps normalized intensity to [0,1] using tissue-aware knots. The
// high-signal segment is intentionally steep, so compact lesions are not
// compressed into the same gray level as healthy tissue.
func (w Window) Apply(v float64) float64 {
	bg := w.Background
	lo := math.Max(w.TissueLow, bg+0.008)
	mid := math.Max(w.TissueMedian, lo+0.008)
	hi := math.Max(w.TissueHigh, mid+0.008)
	top := math.Max(w.DisplayHigh, hi+0.008)
	switch {
	case v <= bg:
		return 0
	case v < lo:
		return 0.02 + 0.25*(v-bg)/(lo-bg)
	case v < mid:
		return 0.27 + 0.31*(v-lo)/(mid-lo)
	case v < hi:
		return 0.58 + 0.24*(v-mid)/(hi-mid)
	default:
		t := clamp((v-hi)/(top-hi), 0, 1)
		// The derivative rises toward the top of the tissue window, retaining
		// the visual separation of a small enhancing lesion.
		return 0.82 + 0.18*math.Pow(t, 1.28)
	}
}

func (w Window) displayThreshold() float64 {
	return math.Max(w.TissueHigh, w.TissueMedian+0.05)
}
