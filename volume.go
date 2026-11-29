package main

import (
	"math"
	"math/rand"
)

const (
	defaultWidth      = 384
	defaultHeight     = 384
	defaultDepth      = 72
	defaultFieldWidth = 160.0
	defaultZStep      = 0.42
)

// Volume is a deterministic, two-channel fluorescence Z-stack. XY pixels are
// isotropic; Z is a separate physical axis so projections never rescale tissue.
type Volume struct {
	Width        int
	Height       int
	Depth        int
	FieldWidthUM float64
	PixelSizeUM  float64
	ZStepUM      float64

	Fiber  []uint8
	Nuclei []uint8

	MIPFiber  []uint8
	MIPNuclei []uint8
	DepthMap  []float32
	Strength  []uint8

	Hotspots []Hotspot
}

type Hotspot struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
	Peak float64 `json:"peak"`
}

func NewVolume(seed int64) *Volume {
	v := &Volume{
		Width:        defaultWidth,
		Height:       defaultHeight,
		Depth:        defaultDepth,
		FieldWidthUM: defaultFieldWidth,
		PixelSizeUM:  defaultFieldWidth / float64(defaultWidth),
		ZStepUM:      defaultZStep,
		Fiber:        make([]uint8, defaultWidth*defaultHeight*defaultDepth),
		Nuclei:       make([]uint8, defaultWidth*defaultHeight*defaultDepth),
		MIPFiber:     make([]uint8, defaultWidth*defaultHeight),
		MIPNuclei:    make([]uint8, defaultWidth*defaultHeight),
		DepthMap:     make([]float32, defaultWidth*defaultHeight),
		Strength:     make([]uint8, defaultWidth*defaultHeight),
	}
	v.generate(rand.New(rand.NewSource(seed)))
	v.buildProjections()
	v.findHotspots()
	return v
}

func (v *Volume) index(x, y, z int) int {
	return (z*v.Height+y)*v.Width + x
}

func (v *Volume) planeIndex(x, y int) int {
	return y*v.Width + x
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func mix(a, b, t float64) float64 {
	return a + (b-a)*t
}

func hypot3(x, y, z float64) float64 {
	return math.Sqrt(x*x + y*y + z*z)
}
