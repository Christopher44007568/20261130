package main

import "image/color"

// Class is the semantic classification of a LiDAR return.
// Values follow LAS 1.4 where applicable; road-marking and pole use
// the project-local extended codes 100 and 101.
type Class uint16

const (
	ClassCreated      Class = 0
	ClassUnclassified Class = 1
	ClassGround       Class = 2
	ClassVegLow       Class = 3
	ClassVegMed       Class = 4
	ClassVegHigh      Class = 5
	ClassBuilding     Class = 6
	ClassRoadMarking  Class = 100
	ClassPole         Class = 101
)

// Point is one LiDAR return. Intensity is normalized to [0,1].
type Point struct {
	X         float64
	Y         float64
	Z         float64
	Intensity float64
	Class     Class
}

// RGB is an 8-bit per channel color.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// RGBA makes RGB satisfy the color.Color interface (opaque, 16-bit values).
func (c RGB) RGBA() (uint32, uint32, uint32, uint32) {
	r := uint32(c.R)
	g := uint32(c.G)
	b := uint32(c.B)
	r |= r << 8
	g |= g << 8
	b |= b << 8
	return r, g, b, 0xffff
}

var _ color.Color = RGB{}

// ColorMode selects how projected points are shaded.
type ColorMode int

const (
	ModeTrueColor ColorMode = iota // height gradient modulated by intensity
	ModeIntensity                  // single-channel grayscale
	ModeClass                      // discrete class palette
)
