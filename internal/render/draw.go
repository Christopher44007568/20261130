package render

import (
	"image"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
)

// DrawText renders an uppercase string with the 5x7 font, scaled by `scale`.
func DrawText(img *image.NRGBA, x, y, scale int, c color.RGB, text string) {
	for _, r := range text {
		glyph, ok := font5x7[r]
		if !ok {
			glyph = font5x7[' ']
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if glyph[row]&(1<<(4-col)) == 0 {
					continue
				}
				fillRect(img, chart.Rect{
					X0: x + col*scale,
					Y0: y + row*scale,
					X1: x + (col+1)*scale,
					Y1: y + (row+1)*scale,
				}, c)
			}
		}
		x += 6 * scale
	}
}

// TextWidth returns the pixel width a string will occupy.
func TextWidth(text string, scale int) int { return len(text) * 6 * scale }

// DrawRect strokes a one-pixel (scaled) rectangle.
func DrawRect(img *image.NRGBA, r chart.Rect, c color.RGB, thickness int) {
	for t := 0; t < thickness; t++ {
		fillRect(img, chart.Rect{X0: r.X0 + t, Y0: r.Y0 + t, X1: r.X1 - t, Y1: r.Y0 + t + 1}, c)
		fillRect(img, chart.Rect{X0: r.X0 + t, Y0: r.Y1 - t - 1, X1: r.X1 - t, Y1: r.Y1 - t}, c)
		fillRect(img, chart.Rect{X0: r.X0 + t, Y0: r.Y0 + t, X1: r.X0 + t + 1, Y1: r.Y1 - t}, c)
		fillRect(img, chart.Rect{X0: r.X1 - t - 1, Y0: r.Y0 + t, X1: r.X1 - t, Y1: r.Y1 - t}, c)
	}
}

// FillRect paints a solid rectangle.
func FillRect(img *image.NRGBA, r chart.Rect, c color.RGB) { fillRect(img, r, c) }

func fillRect(img *image.NRGBA, r chart.Rect, c color.RGB) {
	b := img.Bounds()
	if r.X0 < b.Min.X {
		r.X0 = b.Min.X
	}
	if r.Y0 < b.Min.Y {
		r.Y0 = b.Min.Y
	}
	if r.X1 > b.Max.X {
		r.X1 = b.Max.X
	}
	if r.Y1 > b.Max.Y {
		r.Y1 = b.Max.Y
	}
	for y := r.Y0; y < r.Y1; y++ {
		for x := r.X0; x < r.X1; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
}

// BlendRect paints a translucent overlay (alpha 0-1).
func BlendRect(img *image.NRGBA, r chart.Rect, c color.RGB, alpha float64) {
	b := img.Bounds()
	for y := max(r.Y0, b.Min.Y); y < min(r.Y1, b.Max.Y); y++ {
		for x := max(r.X0, b.Min.X); x < min(r.X1, b.Max.X); x++ {
			i := img.PixOffset(x, y)
			img.Pix[i] = mixChan(img.Pix[i], c.R, alpha)
			img.Pix[i+1] = mixChan(img.Pix[i+1], c.G, alpha)
			img.Pix[i+2] = mixChan(img.Pix[i+2], c.B, alpha)
		}
	}
}

func mixChan(a, b uint8, alpha float64) uint8 {
	v := float64(a)*(1-alpha) + float64(b)*alpha + 0.5
	return uint8(max(0, min(255, int(v))))
}

// HeatColor maps a Delta E value (0-50+) to a blue-green-yellow-red ramp.
func HeatColor(de float64) color.RGB {
	t := de / 40
	if t > 1 {
		t = 1
	}
	// Piecewise ramp: blue -> cyan -> green -> yellow -> red.
	stops := []color.RGB{
		{R: 30, G: 60, B: 180}, {R: 0, G: 180, B: 220}, {R: 40, G: 180, B: 70},
		{R: 240, G: 210, B: 40}, {R: 220, G: 50, B: 40},
	}
	pos := t * float64(len(stops)-1)
	idx := int(pos)
	if idx >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	f := pos - float64(idx)
	a, b := stops[idx], stops[idx+1]
	return color.RGB{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*f),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*f),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*f),
	}
}
