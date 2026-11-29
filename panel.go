package main

import (
	"image"
	"image/color"
)

const (
	canvasW = 1280
	canvasH = 880
	panelW  = canvasW
	panelH  = canvasH
	barW    = 170
	bgR     = uint8(14)
	bgG     = uint8(18)
	bgB     = uint8(24)
)

var bgColor = [3]uint8{bgR, bgG, bgB}

func newCanvas() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = bgR
		img.Pix[i+1] = bgG
		img.Pix[i+2] = bgB
		img.Pix[i+3] = 255
	}
	return img
}

// drawColorBar paints the shared temperature scale on the right of a panel.
// The same Scale instance backs all three views, so colors stay comparable.
func drawColorBar(img *image.RGBA, sc Scale, title string) {
	x0 := panelW - barW + 34
	y0, y1 := 96, panelH-110
	white := [3]uint8{228, 232, 236}

	drawText(img, x0-6, 34, 2, title, white)

	for y := y0; y <= y1; y++ {
		norm := 1 - float64(y-y0)/float64(y1-y0)
		c := sc.Color(sc.Temperature(norm))
		for x := x0; x < x0+34; x++ {
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = c.R, c.G, c.B, 255
		}
	}

	ticks := 5
	for i := 0; i < ticks; i++ {
		f := float64(i) / float64(ticks-1)
		ty := y1 - int(f*float64(y1-y0))
		for x := x0 + 34; x < x0+44; x++ {
			img.Set(x, ty, color.RGBA{R: white[0], G: white[1], B: white[2], A: 255})
		}
		t := sc.MinC + f*(sc.MaxC-sc.MinC)
		label := formatTemp(t)
		drawText(img, x0+50, ty-7, 2, label, white)
	}
}

// formatTemp renders e.g. 65.7 deg C using only glyphs in the bitmap font.
func formatTemp(t float64) string {
	whole := int(t)
	tenths := int((t-float64(whole))*10 + 0.5)
	if tenths == 10 {
		whole++
		tenths = 0
	}
	return itoa(whole) + "." + string(rune('0'+tenths)) + "°C"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
