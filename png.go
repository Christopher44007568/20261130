package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Software raster previews, stdlib image/png only (no graphics SDK).
// Geometry uses the same display transform as the SVGs; colours always
// come from TRUE deviations / clearances.

func rgba(c rgb) color.RGBA { return color.RGBA{uint8(c.r), uint8(c.g), uint8(c.b), 255} }

var (
	colBg      = color.RGBA{248, 250, 252, 255}
	colHousing = color.RGBA{216, 222, 231, 255}
	colShaft   = color.RGBA{169, 189, 214, 255}
	colEdge    = color.RGBA{71, 85, 105, 255}
)

func savePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// rasterCircular renders nominal / part / assembly circular views.
// mode: "nominal", "shaft", "housing", "assembly".
func rasterCircular(mode string, scale float64) *image.RGBA {
	const size = 800
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	c := float64(size) / 2
	px := (c - 30) / (housingOuterR + 8) // px per mm, uniform scaling
	ringIn := (housingOuterR + 3) * px
	ringOut := (housingOuterR + 7) * px
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := float64(x)+0.5-c, c-float64(y)-0.5
			r := math.Hypot(dx, dy) / px // mm
			ang := math.Atan2(dy, dx) * 180 / math.Pi
			if ang < 0 {
				ang += 360
			}
			sd, bd := 0.0, 0.0
			if mode != "nominal" {
				sd, bd = shaftField.At(ang), boreField.At(ang)
			}
			shaftR := DisplayRadius(shaftNominalR, sd, scale)
			boreR := DisplayRadius(boreNominalR, bd, scale)
			trueClear := (boreNominalR + bd) - (shaftNominalR + sd)
			col := colBg
			switch {
			case mode == "assembly" && r*px >= ringIn && r*px <= ringOut:
				col = rgba(clearanceRGB(trueClear))
			case r > housingOuterR:
				col = colBg
			case mode == "shaft":
				if r <= shaftR {
					col = colShaft
				}
			case mode == "housing":
				if r > boreR {
					col = colHousing
				}
			case r > boreR:
				col = colHousing
			case r > shaftR:
				col = colBg
			default:
				col = colShaft
			}
			// surface highlight rings coloured by true deviation
			if mode == "shaft" || mode == "assembly" {
				if math.Abs(r-shaftR)*px < 2.2 {
					col = rgba(devRGB(sd, shaftTol))
				}
			}
			if mode == "housing" || mode == "assembly" {
				if math.Abs(r-boreR)*px < 2.2 {
					col = rgba(devRGB(bd, boreTol))
				}
			}
			if mode == "nominal" && (math.Abs(r-shaftNominalR)*px < 1 || math.Abs(r-boreNominalR)*px < 1) {
				col = colEdge
			}
			img.SetRGBA(x, y, col)
		}
	}
	return img
}

// rasterDetail renders the unwrapped strip around the worst angle.
func rasterDetail(samples []Sample, a Analysis, scale float64) *image.RGBA {
	const w, h = 1100, 500
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	half := 30.0
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, sm := range samples {
		d := math.Mod(sm.AngleDeg-a.WorstAngleDeg+540, 360) - 180
		if math.Abs(d) > half {
			continue
		}
		ds := DisplayRadius(shaftNominalR, sm.ShaftDev, scale)
		db := DisplayRadius(boreNominalR, sm.BoreDev, scale)
		lo = math.Min(lo, math.Min(ds, db))
		hi = math.Max(hi, math.Max(ds, db))
	}
	lo -= 0.02
	hi += 0.02
	mapY := func(r float64) int { return int(float64(h-40) + (r-lo)/(hi-lo)*(40.0-(h-40))) }
	for x := 0; x < w; x++ {
		ang := math.Mod(a.WorstAngleDeg-half+float64(x)/float64(w-1)*2*half+360, 360)
		sd, bd := shaftField.At(ang), boreField.At(ang)
		ys := mapY(DisplayRadius(shaftNominalR, sd, scale))
		yb := mapY(DisplayRadius(boreNominalR, bd, scale))
		yLo, yHi := ys, yb
		if yb < ys {
			yLo, yHi = yb, ys
		}
		clr := (boreNominalR + bd) - (shaftNominalR + sd) // TRUE clearance
		band := rgba(clearanceRGB(clr))
		for y := 0; y < h; y++ {
			col := colBg
			if math.Abs(sd) > shaftTol || math.Abs(bd) > boreTol {
				col = color.RGBA{243, 232, 255, 255}
			}
			if y >= yLo && y <= yHi {
				col = band
			}
			if y == ys || y == ys+1 {
				col = rgba(rgb{29, 78, 216})
			}
			if y == yb || y == yb-1 {
				col = rgba(rgb{109, 40, 217})
			}
			img.SetRGBA(x, y, col)
		}
	}
	return img
}
