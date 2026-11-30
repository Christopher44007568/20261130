package main

import (
	"image"
	"image/color"
)

const (
	panelGutter = 8
	titleHeight = 26
	legendRows  = 9
	legendRowH  = 14
)

var panelTitle = map[ColorMode]string{
	ModeTrueColor: "TRUE COLOR",
	ModeIntensity: "INTENSITY",
	ModeClass:     "CLASSIFICATION",
}

var titleColor = RGB{235, 238, 245}

// panelModes is the fixed left-to-right order of the triptych.
var panelModes = [3]ColorMode{ModeTrueColor, ModeIntensity, ModeClass}

// BuildTriptych renders true-color, intensity and classification panels from
// a single shared fragment buffer, then labels them and appends a legend.
func BuildTriptych(points []Point, cam Camera, radius int) *image.RGBA {
	fb := buildFragmentBuffer(points, cam, radius)

	legendHeight := legendRows * legendRowH
	panelW := cam.Width
	panelH := titleHeight + cam.Height + legendHeight
	totalW := panelW*3 + panelGutter*2
	canvas := image.NewRGBA(image.Rect(0, 0, totalW, panelH))

	fill := color.RGBA{backgroundColor.R, backgroundColor.G, backgroundColor.B, 255}
	for y := 0; y < panelH; y++ {
		for x := 0; x < totalW; x++ {
			canvas.Set(x, y, fill)
		}
	}

	for i, mode := range panelModes {
		offsetX := i * (panelW + panelGutter)
		img := fb.Composite(points, NewColorer(mode, points))
		for y := 0; y < cam.Height; y++ {
			for x := 0; x < panelW; x++ {
				canvas.Set(offsetX+x, titleHeight+y, img.At(x, y))
			}
		}
		title := panelTitle[mode]
		scale := 2
		if textWidth(title, scale) > panelW-10 {
			scale = 1
		}
		drawText(canvas, offsetX+6, 6, scale, title, titleColor)
		if mode == ModeClass {
			drawLegend(canvas, offsetX, titleHeight+cam.Height+4, panelW)
		}
	}
	return canvas
}

func drawLegend(img *image.RGBA, x0, y0, width int) {
	classes := []Class{
		ClassGround, ClassRoadMarking, ClassVegLow, ClassVegMed,
		ClassVegHigh, ClassBuilding, ClassPole, ClassUnclassified, ClassCreated,
	}
	for i, class := range classes {
		y := y0 + i*legendRowH
		swatch := classPalette(class)
		for dy := 0; dy < 9; dy++ {
			for dx := 0; dx < 14; dx++ {
				img.Set(x0+8+dx, y+dy, color.RGBA{swatch.R, swatch.G, swatch.B, 255})
			}
		}
		drawText(img, x0+28, y+1, 1, ClassName(class), titleColor)
	}
	note := "VEG ALPHA " + percentText(vegAlpha)
	drawText(img, x0+width-textWidth(note, 1)-8, y0+legendRows*legendRowH-legendRowH+1, 1, note, RGB{170, 178, 190})
}

func percentText(v float64) string {
	whole := int(v*100 + 0.5)
	if whole < 10 {
		return "0" + itoa(whole) + " PCT"
	}
	return itoa(whole) + " PCT"
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [12]byte
	pos := len(buf)
	for v > 0 {
		pos--
		buf[pos] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[pos:])
}
