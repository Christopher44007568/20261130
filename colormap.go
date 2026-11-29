package main

import (
	"image/color"
	"math"
)

// Scale maps physical temperatures to colors and back. One shared scale is
// used by every view, so a given color always means the same temperature.
type Scale struct {
	MinC, MaxC float64
}

func NewScale(minC, maxC float64) Scale { return Scale{MinC: minC, MaxC: maxC} }

func (s Scale) Norm(t float64) float64 {
	return clampf((t-s.MinC)/(s.MaxC-s.MinC), 0, 1)
}

// Temperature decodes a normalized bar position back into deg C, proving the
// colorbar corresponds to real temperature values.
func (s Scale) Temperature(norm float64) float64 {
	return s.MinC + clampf(norm, 0, 1)*(s.MaxC-s.MinC)
}

// ironColormap approximates the common thermal-camera "iron" LUT:
// black -> purple -> red -> orange -> yellow -> white.
type ironStop struct {
	at  float64
	rgb [3]float64
}

var ironStops = []ironStop{
	{0.00, [3]float64{0.02, 0.02, 0.04}},
	{0.18, [3]float64{0.16, 0.03, 0.28}},
	{0.38, [3]float64{0.55, 0.05, 0.30}},
	{0.58, [3]float64{0.85, 0.16, 0.08}},
	{0.76, [3]float64{0.98, 0.50, 0.05}},
	{0.90, [3]float64{1.00, 0.82, 0.35}},
	{1.00, [3]float64{1.00, 0.98, 0.92}},
}

// Color returns the display color for temperature t.
func (s Scale) Color(t float64) color.RGBA {
	x := s.Norm(t)
	for i := 1; i < len(ironStops); i++ {
		if x <= ironStops[i].at || i == len(ironStops)-1 {
			a, b := ironStops[i-1], ironStops[i]
			f := (x - a.at) / math.Max(b.at-a.at, 1e-9)
			f = clampf(f, 0, 1)
			return color.RGBA{
				R: uint8(math.Round(255 * (a.rgb[0] + f*(b.rgb[0]-a.rgb[0])))),
				G: uint8(math.Round(255 * (a.rgb[1] + f*(b.rgb[1]-a.rgb[1])))),
				B: uint8(math.Round(255 * (a.rgb[2] + f*(b.rgb[2]-a.rgb[2])))),
				A: 255,
			}
		}
	}
	return color.RGBA{}
}

// Shade applies Lambertian shading without altering the temperature mapping:
// the same shaded color is reproducible from temperature plus orientation.
func shade(c color.RGBA, k float64) color.RGBA {
	k = clampf(k, 0.35, 1.0)
	return color.RGBA{
		R: uint8(float64(c.R) * k),
		G: uint8(float64(c.G) * k),
		B: uint8(float64(c.B) * k),
		A: 255,
	}
}
