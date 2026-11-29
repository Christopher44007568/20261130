package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// renderPNG renders the triptych (viewpoint / visible / shadow) plus a
// horizon profile strip into a PNG file. Stdlib image/png only.
func renderPNG(path string, v *Viewshed, view float64, size int) error {
	const gap = 8
	const chartH = 110
	w := size*3 + gap*4
	h := size + gap*3 + chartH
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scale := view / float64(size)
	for p := 0; p < 3; p++ {
		x0 := gap + p*(size+gap)
		for py := 0; py < size; py++ {
			wy := v.Oy + (float64(size)/2-float64(py))*scale
			for px := 0; px < size; px++ {
				wx := v.Ox + (float64(px)-float64(size)/2)*scale
				c := cellColor(v, wx, wy, panelKind(p))
				img.SetRGBA(x0+px, gap+py, color.RGBA{c[0], c[1], c[2], 255})
			}
		}
		cx, cy := x0+size/2, gap+size/2
		for d := -6; d <= 6; d++ {
			img.SetRGBA(cx+d, cy, color.RGBA{255, 255, 255, 255})
			img.SetRGBA(cx, cy+d, color.RGBA{255, 255, 255, 255})
		}
	}
	drawHorizonStrip(img, v, gap, size+gap*2, w-2*gap, chartH)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// drawHorizonStrip draws the horizon line (elevation angle per azimuth)
// with the occluded region below the line filled.
func drawHorizonStrip(img *image.RGBA, v *Viewshed, x0, y0, w, h int) {
	minA, maxA := math.Inf(1), math.Inf(-1)
	for _, a := range v.Horizon {
		minA = math.Min(minA, a)
		maxA = math.Max(maxA, a)
	}
	pad := (maxA - minA) * 0.15
	if pad < 0.005 {
		pad = 0.005
	}
	minA, maxA = minA-pad, maxA+pad
	rowOf := func(a float64) int {
		return y0 + int((maxA-a)/(maxA-minA)*float64(h-1))
	}
	line := color.RGBA{80, 220, 255, 255}
	fill := color.RGBA{40, 44, 56, 255}
	for c := 0; c < w; c++ {
		az := 2 * math.Pi * float64(c) / float64(w)
		r := rowOf(v.horizonAt(az, maxRayDist))
		for y := r; y < y0+h; y++ {
			img.SetRGBA(x0+c, y, fill)
		}
		img.SetRGBA(x0+c, r, line)
		if r+1 < y0+h {
			img.SetRGBA(x0+c, r+1, line)
		}
	}
}
