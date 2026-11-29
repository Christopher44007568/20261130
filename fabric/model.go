package main

import "math"

// Image size of the fragment and the four-times local magnification.
const (
	fragmentSize = 384
	zoomScale    = 4
	zoomSize     = fragmentSize * zoomScale
)

// yarnClass identifies which of the two yarn systems owns a cell.
type yarnClass int

const (
	warpWarm yarnClass = iota // warm, reddish system running top-left -> bottom-right
	weftCool                  // cool, bluish system running top-right -> bottom-left
)

// fabricModel describes the plain-weave geometry before damage is applied.
// Both yarn systems cross at 45 degrees to the image axes.
type fabricModel struct {
	pitch      float64 // distance between parallel yarn centre lines, px
	originX    float64 // grid origin offset in image coordinates
	originY    float64
	yarnWidth  float64 // fraction of pitch occupied by the yarn body
	warpTrue   rgb     // recovered original dye of the warm system
	weftTrue   rgb     // recovered original dye of the cool system
	warpFaded  rgb     // residual colour still visible on the fragment
	weftFaded  rgb
	brightness float64 // per-yarn random shade, keyed by cell index
	grain      float64 // fine per-pixel grain, keyed by pixel
	shadeWarp  []float64
	shadeWeft  []float64
	gridN      int
}

type rgb struct {
	R float64 `json:"r"`
	G float64 `json:"g"`
	B float64 `json:"b"`
}

func clamp8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func blend(a, b rgb, t float64) rgb {
	return rgb{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
	}
}

// newFabricModel builds the weave geometry and precomputes per-yarn dye
// variation. pitch is in source-image pixels.
func newFabricModel(pitch float64, r *rng) *fabricModel {
	m := &fabricModel{
		pitch:      pitch,
		originX:    pitch * 0.35,
		originY:    pitch * 0.10,
		yarnWidth:  0.82,
		warpTrue:   rgb{132, 84, 72},
		weftTrue:   rgb{74, 92, 124},
		warpFaded:  rgb{96, 84, 81},
		weftFaded:  rgb{78, 83, 92},
		brightness: 0.16,
		grain:      0.05,
		gridN:      int(math.Ceil(float64(fragmentSize)/pitch)) + 4,
	}
	m.shadeWarp = make([]float64, m.gridN*m.gridN)
	m.shadeWeft = make([]float64, m.gridN*m.gridN)
	for i := range m.shadeWarp {
		m.shadeWarp[i] = 1 + (r.float()-0.5)*2*m.brightness
		m.shadeWeft[i] = 1 + (r.float()-0.5)*2*m.brightness
	}
	return m
}

// cell returns the integer grid coordinates of the diamond cell containing
// image point (x,y). u follows the warm system, v the cool system.
func (m *fabricModel) cell(x, y float64) (u, v int) {
	fu := ((x - m.originX) + (y - m.originY)) / (m.pitch * math.Sqrt2)
	fv := ((x - m.originX) - (y - m.originY)) / (m.pitch * math.Sqrt2)
	return int(math.Floor(fu)), int(math.Floor(fv))
}

// over reports which yarn floats on top of a cell. In a plain weave the
// systems alternate on every cell, giving the checkerboard interlacement.
func (m *fabricModel) over(u, v int) yarnClass {
	if ((u + v) & 1) == 0 {
		return warpWarm
	}
	return weftCool
}

// cellCentre converts grid coordinates back to image coordinates.
func (m *fabricModel) cellCentre(u, v int) (x, y float64) {
	p := m.pitch * math.Sqrt2
	fu := float64(u) + 0.5
	fv := float64(v) + 0.5
	sx := fu*p + fv*p
	sy := fu*p - fv*p
	return m.originX + sx/2, m.originY + sy/2
}

// cellShade returns the deterministic dye-level multiplier of one yarn cell.
func (m *fabricModel) cellShade(u, v int, class yarnClass) float64 {
	iu := u + m.gridN/2
	iv := v + m.gridN/2
	if iu < 0 {
		iu = -iu
	}
	if iv < 0 {
		iv = -iv
	}
	idx := (iu%m.gridN)*m.gridN + (iv % m.gridN)
	if class == warpWarm {
		return m.shadeWarp[idx]
	}
	return m.shadeWeft[idx]
}
