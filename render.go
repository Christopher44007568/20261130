package wall

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

const (
	LabelBarH = 30 // pixels of label bar above each view
	CellGap   = 4  // gap between quad cells
)

var (
	colBar    = color.RGBA{24, 26, 30, 255}
	colText   = color.RGBA{235, 235, 235, 255}
	colZebraA = color.RGBA{255, 60, 40, 255}
	colZebraB = color.RGBA{20, 20, 20, 255}
)

// toSRGB converts a linear [0,1] value to an 8-bit sRGB code.
func toSRGB(v float64) uint8 {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	var s float64
	if v <= 0.0031308 {
		s = 12.92 * v
	} else {
		s = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(s * 255))
}

// blitFrame draws f into dst rect r, preserving aspect (letterboxed),
// converting linear to sRGB. When zebra is on, saturated pixels get a
// diagonal stripe overlay so blown highlights stay obvious after
// normalization.
func blitFrame(dst *image.RGBA, r image.Rectangle, f *Frame, zebra bool) {
	// Fill letterbox background.
	draw.Draw(dst, r, &image.Uniform{color.Black}, image.Point{}, draw.Src)

	scale := math.Min(float64(r.Dx())/float64(f.W), float64(r.Dy())/float64(f.H))
	w := int(math.Round(float64(f.W) * scale))
	h := int(math.Round(float64(f.H) * scale))
	ox := r.Min.X + (r.Dx()-w)/2
	oy := r.Min.Y + (r.Dy()-h)/2

	for dy := 0; dy < h; dy++ {
		sy := int(float64(dy) / scale)
		if sy >= f.H {
			sy = f.H - 1
		}
		for dx := 0; dx < w; dx++ {
			sx := int(float64(dx) / scale)
			if sx >= f.W {
				sx = f.W - 1
			}
			i := sy*f.W + sx
			if zebra && f.Sat[i] && (dx+dy)%12 < 6 {
				if (dx+dy)%12 < 3 {
					dst.SetRGBA(ox+dx, oy+dy, colZebraA)
				} else {
					dst.SetRGBA(ox+dx, oy+dy, colZebraB)
				}
				continue
			}
			dst.SetRGBA(ox+dx, oy+dy, color.RGBA{
				toSRGB(f.Pix[i*3+0]),
				toSRGB(f.Pix[i*3+1]),
				toSRGB(f.Pix[i*3+2]),
				255,
			})
		}
	}
}

// timecode formats seconds as HH:MM:SS.mmm.
func timecode(t float64) string {
	if t < 0 {
		t = 0
	}
	h := int(t) / 3600
	m := int(t) / 60 % 60
	s := int(t) % 60
	ms := int(math.Round((t - math.Floor(t)) * 1000))
	if ms == 1000 {
		ms = 0
		s++
	}
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}

// label composes the per-camera status line.
func label(f *Frame, norm *Normalizer) string {
	c := f.Cam
	return fmt.Sprintf("%s %dx%d %gFPS TC %s EXP X%.2f>X%.2f",
		c.Name, c.W, c.H, c.FPS, timecode(f.Time), c.Gain, c.Gain*norm.Gain(c))
}

// drawView renders one labeled camera view into dst rect r.
func drawView(dst *image.RGBA, r image.Rectangle, f *Frame, norm *Normalizer, zebra bool) {
	bar := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+LabelBarH)
	draw.Draw(dst, bar, &image.Uniform{colBar}, image.Point{}, draw.Src)
	DrawText(dst, r.Min.X+8, r.Min.Y+8, label(f, norm), 2, colText)
	imgRect := image.Rect(r.Min.X, r.Min.Y+LabelBarH, r.Max.X, r.Max.Y)
	blitFrame(dst, imgRect, f, zebra)
}

// QuadWall renders the 2x2 director wall at reference time t.
// Every cell uses the same sync rule and normalization, so all feeds
// show the same instant of the action in comparable exposure.
func QuadWall(cams []*Camera, norm *Normalizer, frames []*Frame, cellW, cellH int, zebra bool) *image.RGBA {
	wallW := 2*cellW + 3*CellGap
	wallH := 2*(cellH+LabelBarH) + 3*CellGap
	wall := image.NewRGBA(image.Rect(0, 0, wallW, wallH))
	draw.Draw(wall, wall.Rect, &image.Uniform{color.RGBA{10, 10, 12, 255}}, image.Point{}, draw.Src)
	for i, f := range frames {
		row, col := i/2, i%2
		x0 := CellGap + col*(cellW+CellGap)
		y0 := CellGap + row*(cellH+LabelBarH+CellGap)
		r := image.Rect(x0, y0, x0+cellW, y0+cellH+LabelBarH)
		drawView(wall, r, f, norm, zebra)
	}
	return wall
}

// SingleView renders one camera full-screen (the "iso" output a director
// cuts to). It uses the same sync rule and normalization as the wall,
// so the action stays on the same time point across the cut.
func SingleView(f *Frame, norm *Normalizer, outW, outH int, zebra bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, outW, outH+LabelBarH))
	draw.Draw(img, img.Rect, &image.Uniform{color.RGBA{10, 10, 12, 255}}, image.Point{}, draw.Src)
	drawView(img, img.Rect, f, norm, zebra)
	return img
}
