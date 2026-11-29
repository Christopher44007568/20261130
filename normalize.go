package wall

import "sort"

// Normalizer brings every camera to a common reference exposure so the
// director can compare feeds side by side. It works in two stages:
//
//  1. Estimate a per-camera gain from the median of UNSATURATED pixels,
//     so clipped highlights never skew the estimate.
//  2. Apply that gain in linear space, then re-clip at 1.0 and force
//     every originally-saturated pixel back to full white.
//
// Stage 2 is the guarantee that normalization never "rescues" a blown
// light into a plausible mid-tone: clipped stays clipped, so the
// overexposed lamp reads as blown out on every feed.
type Normalizer struct {
	gain map[*Camera]float64
}

// NewNormalizer analyzes one synchronized frame per camera and computes
// each camera's compensation gain toward the median of the reference
// camera (cams[0]).
func NewNormalizer(cams []*Camera, frames []*Frame) *Normalizer {
	n := &Normalizer{gain: make(map[*Camera]float64, len(cams))}
	ref := medianLuma(frames[0])
	if ref <= 0 {
		ref = 1
	}
	for i, f := range frames {
		m := medianLuma(f)
		g := 1.0
		if m > 1e-6 {
			g = ref / m
		}
		// Keep compensation sane; we only align exposure, not relight.
		if g < 0.1 {
			g = 0.1
		}
		if g > 10 {
			g = 10
		}
		n.gain[cams[i]] = g
	}
	return n
}

// Gain reports the compensation gain computed for a camera.
func (n *Normalizer) Gain(c *Camera) float64 { return n.gain[c] }

// medianLuma returns the median luminance of unsaturated pixels,
// sampled on a grid to keep it cheap on large frames.
func medianLuma(f *Frame) float64 {
	step := f.W*f.H/4096 + 1
	samples := make([]float64, 0, 4096)
	for i := 0; i < f.W*f.H; i += step {
		if f.Sat[i] {
			continue
		}
		r, g, b := f.Pix[i*3], f.Pix[i*3+1], f.Pix[i*3+2]
		samples = append(samples, 0.2126*r+0.7152*g+0.0722*b)
	}
	if len(samples) == 0 {
		return 1
	}
	sort.Float64s(samples)
	return samples[len(samples)/2]
}

// Apply returns a normalized copy of f. Saturated pixels are pinned to
// white; everything else is scaled by the camera's compensation gain and
// clipped at 1.0, so highlights that clip only after compensation still
// clip visibly.
func (n *Normalizer) Apply(f *Frame) *Frame {
	g := n.gain[f.Cam]
	out := &Frame{
		Cam:  f.Cam,
		Time: f.Time,
		W:    f.W,
		H:    f.H,
		Pix:  make([]float64, len(f.Pix)),
		Sat:  make([]bool, len(f.Sat)),
	}
	for i := 0; i < f.W*f.H; i++ {
		if f.Sat[i] {
			out.Pix[i*3+0] = 1
			out.Pix[i*3+1] = 1
			out.Pix[i*3+2] = 1
			out.Sat[i] = true
			continue
		}
		for c := 0; c < 3; c++ {
			v := f.Pix[i*3+c] * g
			if v > 1 {
				v = 1
				out.Sat[i] = true
			}
			out.Pix[i*3+c] = v
		}
	}
	return out
}
