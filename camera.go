package wall

import "math"

// Camera models one input feed: its own sensor size (aspect), frame rate,
// clock offset, exposure gain and white-balance tint.
type Camera struct {
	Name   string
	W, H   int
	FPS    float64
	Offset float64 // sensor clock offset vs. the reference clock, seconds
	Gain   float64 // exposure gain applied before clipping
	Tint   [3]float64
}

// Frame is one captured image in linear light, clipped to [0,1].
// Sat marks pixels where at least one channel hit the sensor limit.
type Frame struct {
	Cam  *Camera
	Time float64 // actual capture time on the reference clock
	W, H int
	Pix  []float64 // RGB triplets, len W*H*3
	Sat  []bool    // len W*H
}

// DefaultCrew returns four cameras with different exposures, aspects,
// frame rates and clock offsets, like a real multi-cam set.
func DefaultCrew() []*Camera {
	return []*Camera{
		{Name: "CAM-A", W: 640, H: 360, FPS: 25, Offset: 0.000, Gain: 1.00, Tint: [3]float64{1.00, 1.00, 1.00}},
		{Name: "CAM-B", W: 640, H: 480, FPS: 24, Offset: 0.013, Gain: 0.45, Tint: [3]float64{0.96, 1.00, 1.08}},
		{Name: "CAM-C", W: 512, H: 384, FPS: 30, Offset: 0.021, Gain: 1.90, Tint: [3]float64{1.06, 1.00, 0.94}},
		{Name: "CAM-D", W: 960, H: 540, FPS: 25, Offset: 0.007, Gain: 0.70, Tint: [3]float64{1.00, 0.97, 1.05}},
	}
}

// FrameTime returns the capture time of frame index k on the reference clock.
func (c *Camera) FrameTime(k int) float64 {
	return c.Offset + float64(k)/c.FPS
}

// SyncIndex picks the frame that is on air at reference time t:
// the latest frame whose capture time is <= t. Every consumer (quad wall,
// single-iso view, replay) uses this same rule, so a cut never shifts
// the action in time.
func (c *Camera) SyncIndex(t float64) int {
	k := int(math.Floor((t - c.Offset) * c.FPS))
	if k < 0 {
		k = 0
	}
	return k
}

// Capture renders frame k, sampling the scene at the frame's own timestamp.
func (c *Camera) Capture(k int) *Frame {
	ft := c.FrameTime(k)
	f := &Frame{
		Cam:  c,
		Time: ft,
		W:    c.W,
		H:    c.H,
		Pix:  make([]float64, c.W*c.H*3),
		Sat:  make([]bool, c.W*c.H),
	}
	// The camera frames the full world width; vertical coverage follows
	// from its own aspect ratio, centered on the world.
	viewH := WorldW * float64(c.H) / float64(c.W)
	y0 := (WorldH - viewH) / 2
	for y := 0; y < c.H; y++ {
		wy := y0 + viewH*(float64(y)+0.5)/float64(c.H)
		for x := 0; x < c.W; x++ {
			wx := WorldW * (float64(x) + 0.5) / float64(c.W)
			r, g, b := Radiance(wx, wy, ft)
			i := y*c.W + x
			ch := [3]float64{
				r * c.Gain * c.Tint[0],
				g * c.Gain * c.Tint[1],
				b * c.Gain * c.Tint[2],
			}
			sat := false
			for n := 0; n < 3; n++ {
				if ch[n] >= 1.0 {
					ch[n] = 1.0
					sat = true
				}
				if ch[n] < 0 {
					ch[n] = 0
				}
			}
			f.Pix[i*3+0] = ch[0]
			f.Pix[i*3+1] = ch[1]
			f.Pix[i*3+2] = ch[2]
			f.Sat[i] = sat
		}
	}
	return f
}

// CaptureAt captures the synchronized frame for reference time t.
func (c *Camera) CaptureAt(t float64) *Frame {
	return c.Capture(c.SyncIndex(t))
}
