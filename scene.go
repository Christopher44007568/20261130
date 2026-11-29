package main

import "math"

const (
	imgW = 800
	imgH = 500

	// Camera / world layout (metres).
	horizonY   = 300.0 // screen row of the horizon
	groundNear = 7.0   // ground depth at the bottom of the frame
	groundFar  = 45.0  // ground depth at the horizon
	skyDepth   = 120.0

	personDepth = 5.0 // subject distance from camera
)

// RGB is a linear-light colour.
type RGB struct{ R, G, B float64 }

func (c RGB) add(o RGB) RGB       { return RGB{c.R + o.R, c.G + o.G, c.B + o.B} }
func (c RGB) scale(s float64) RGB { return RGB{c.R * s, c.G * s, c.B * s} }
func (c RGB) mix(o RGB, t float64) RGB {
	return RGB{lerp(c.R, o.R, t), lerp(c.G, o.G, t), lerp(c.B, o.B, t)}
}

// over composites c (with alpha a) over dst.
func over(dst, src RGB, a float64) RGB {
	return src.scale(a).add(dst.scale(1 - a))
}

// Frame holds the flat (non-alpha) buffers of the scene.
type Frame struct {
	W, H  int
	Color []RGB
	Depth []float64
}

func newFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, Color: make([]RGB, w*h), Depth: make([]float64, w*h)}
}

// groundDepthAt returns the ground-plane depth for a screen row below the
// horizon, using 1/z linear interpolation (correct for a flat plane).
func groundDepthAt(y float64) float64 {
	if y <= horizonY {
		return groundFar
	}
	t := (y - horizonY) / (imgH - horizonY)
	invZ := lerp(1/groundFar, 1/groundNear, t)
	return 1 / invZ
}

// ridgeY builds a mountain ridgeline row for column x from fbm noise.
func ridgeY(x, base, amp float64, seed uint32) float64 {
	n := fbm(x*0.006, 0, 4, seed)
	return base - n*amp
}

// renderBackground fills the plate behind the subject: sky gradient, two
// mountain layers, a distant tree line and the ground plane. Each pixel also
// records the depth of whatever surface is visible.
func renderBackground() *Frame {
	f := newFrame(imgW, imgH)
	skyTop := RGB{0.28, 0.22, 0.38}
	skyHor := RGB{0.95, 0.62, 0.38}
	farCol := RGB{0.42, 0.36, 0.50}
	nearCol := RGB{0.24, 0.26, 0.34}
	treeCol := RGB{0.10, 0.16, 0.12}
	gndNear := RGB{0.23, 0.20, 0.16}
	gndFar := RGB{0.45, 0.36, 0.30}

	for y := 0; y < imgH; y++ {
		fy := float64(y)
		for x := 0; x < imgW; x++ {
			fx := float64(x)
			i := y*imgW + x

			// Sky gradient with a warm sun glow on the right.
			t := clamp(fy/horizonY, 0, 1)
			col := skyTop.mix(skyHor, t*t)
			depth := skyDepth
			sunDX := (fx - 620) / 260
			sunDY := (fy - 210) / 260
			glow := math.Exp(-(sunDX*sunDX + sunDY*sunDY))
			col = col.add(RGB{0.55, 0.35, 0.15}.scale(glow * 0.8))

			// Far mountains (60 m) then near mountains (28 m).
			if fy > ridgeY(fx, 285, 90, 7) {
				col = farCol
				depth = 60
			}
			if fy > ridgeY(fx, 305, 55, 23) {
				col = nearCol
				depth = 28
			}

			// Distant tree cluster at 18 m (must stay behind the subject).
			treeTop := 320.0 - 46.0*fbm(fx*0.02, 3.7, 3, 55)
			if fy > treeTop && fy <= horizonY+6 && fx > 60 && fx < 720 {
				col = treeCol
				depth = 18
			}

			// Ground plane below the horizon.
			if fy > horizonY {
				gd := groundDepthAt(fy)
				gt := clamp((gd-groundNear)/(groundFar-groundNear), 0, 1)
				col = gndNear.mix(gndFar, gt)
				depth = gd
			}

			f.Color[i] = col
			f.Depth[i] = depth
		}
	}
	return f
}
