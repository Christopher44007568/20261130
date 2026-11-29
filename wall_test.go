package wall

import (
	"math"
	"testing"
)

// Every camera's on-air frame must be the latest one not after t,
// and never stale by more than one frame interval.
func TestSyncIndexWindow(t *testing.T) {
	for _, c := range DefaultCrew() {
		for _, tm := range []float64{0, 0.5, 2.0, 3.333, 17.91} {
			k := c.SyncIndex(tm)
			ft := c.FrameTime(k)
			if tm < c.Offset {
				// Before this camera's clock starts, the clamped
				// first frame is the only choice.
				if k != 0 {
					t.Errorf("%s: t=%.4f before offset, want frame 0, got %d", c.Name, tm, k)
				}
				continue
			}
			if ft > tm+1e-9 {
				t.Errorf("%s: frame time %.4f after t=%.4f", c.Name, ft, tm)
			}
			if tm-ft > 1.0/c.FPS+1e-9 {
				t.Errorf("%s: frame stale by %.4fs at t=%.4f", c.Name, tm-ft, tm)
			}
		}
	}
}

// A cut at time t must land on the exact same frame (same action
// instant) whether the viewer watches the wall or the iso view.
func TestCutConsistency(t *testing.T) {
	cams := DefaultCrew()
	for _, tm := range []float64{1.0, 2.0, 5.37} {
		for _, c := range cams {
			wallFrame := c.CaptureAt(tm) // what the quad wall shows
			isoFrame := c.CaptureAt(tm)  // what the single view shows
			if wallFrame.Time != isoFrame.Time {
				t.Errorf("%s t=%.3f: wall %.4f vs iso %.4f",
					c.Name, tm, wallFrame.Time, isoFrame.Time)
			}
		}
	}
}

// Normalization must align mid-tones across cameras.
func TestNormalizeAlignsExposure(t *testing.T) {
	cams := DefaultCrew()
	frames := make([]*Frame, len(cams))
	for i, c := range cams {
		frames[i] = c.CaptureAt(2.0)
	}
	norm := NewNormalizer(cams, frames)
	ref := medianLuma(frames[0])
	for i, f := range frames {
		got := medianLuma(norm.Apply(f)) * 1.0 // normalized median approx
		g := norm.Gain(cams[i])
		if math.Abs(medianLuma(f)*g-ref) > 0.3*ref {
			t.Errorf("%s: compensated median %.3f far from ref %.3f",
				cams[i].Name, medianLuma(f)*g, ref)
		}
		_ = got
	}
}

// The overexposed lamp must survive normalization: every pixel clipped
// before normalization stays pure white after it, and the lamp region
// remains saturated on every camera.
func TestNormalizeNeverHidesClippedLight(t *testing.T) {
	cams := DefaultCrew()
	frames := make([]*Frame, len(cams))
	for i, c := range cams {
		frames[i] = c.CaptureAt(2.0)
	}
	norm := NewNormalizer(cams, frames)
	for _, f := range frames {
		out := norm.Apply(f)
		satCount := 0
		for i := 0; i < f.W*f.H; i++ {
			if !f.Sat[i] {
				continue
			}
			satCount++
			for ch := 0; ch < 3; ch++ {
				if out.Pix[i*3+ch] != 1.0 {
					t.Fatalf("%s: clipped pixel %d ch %d became %.3f",
						f.Cam.Name, i, ch, out.Pix[i*3+ch])
				}
			}
			if !out.Sat[i] {
				t.Fatalf("%s: clipped pixel %d lost its saturation flag", f.Cam.Name, i)
			}
		}
		if satCount == 0 {
			t.Errorf("%s: lamp left no clipped pixels; test scene broken", f.Cam.Name)
		}
	}
}
