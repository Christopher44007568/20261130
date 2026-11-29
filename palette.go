package main

import (
	"image/color"
	"math"
	"strconv"
	"strings"
)

var (
	colBG       = rgb("#070d10")
	colPanel    = rgb("#0b171b")
	colPanel2   = rgb("#0f2228")
	colGrid     = rgba("#587178", 28)
	colGridBold = rgba("#587178", 48)
	colInk      = rgb("#eff8f2")
	colMuted    = rgb("#7e9ca2")
	colFaint    = rgb("#49686f")
	colAccent   = rgb("#71e5d0")
	colAccent2  = rgb("#c6f38a")
	colWall     = rgb("#283c40")
	colWallEdge = rgb("#6f8d91")
	colDanger   = rgb("#ff6f61")
	colWarn     = rgb("#ffc857")
	colTeal     = rgb("#30c9b4")
)

func rgb(s string) color.NRGBA { return rgba(s, 255) }

func rgba(s string, alpha uint8) color.NRGBA {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.NRGBA{A: alpha}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{A: alpha}
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: alpha}
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

func blendColor(a, b color.NRGBA, t float64) color.NRGBA {
	t = math.Max(0, math.Min(1, t))
	return color.NRGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: uint8(float64(a.A)*(1-t) + float64(b.A)*t),
	}
}

type colorStop struct {
	At float64
	C  color.NRGBA
}

var heatStops = []colorStop{
	{0.00, rgba("#07191f", 0)},
	{0.06, rgba("#0c3b4a", 135)},
	{0.18, rgba("#126b7b", 205)},
	{0.34, rgba("#1aa89d", 225)},
	{0.52, rgba("#75cb83", 235)},
	{0.70, rgba("#e3d75b", 245)},
	{0.86, rgba("#ffab4d", 250)},
	{1.00, rgba("#fff0b8", 255)},
}

func HeatColor(q float64) color.NRGBA {
	q = math.Max(0, math.Min(1, q))
	for i := 1; i < len(heatStops); i++ {
		if q <= heatStops[i].At {
			a, b := heatStops[i-1], heatStops[i]
			t := (q - a.At) / (b.At - a.At)
			return blendColor(a.C, b.C, t)
		}
	}
	return heatStops[len(heatStops)-1].C
}

var sensorHex = []string{
	"#68e8d2", "#ffd166", "#80aaff", "#ff8fa3", "#c3ef81", "#d9a7ff",
}

func SensorColor(i int) color.NRGBA {
	return rgb(sensorHex[((i%len(sensorHex))+len(sensorHex))%len(sensorHex)])
}

func qualityInk(q float64) color.NRGBA {
	switch {
	case q >= 0.78:
		return colAccent2
	case q >= 0.50:
		return colAccent
	case q >= 0.28:
		return colWarn
	default:
		return colDanger
	}
}
