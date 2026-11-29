package main

import "fmt"

var (
	colHUD   = rgb(215, 220, 230)
	colHUDBg = withAlpha(rgb(12, 14, 18), 210)
)

// drawHUD adds title, legend, scale bar and the bottom-up orientation
// marker. It always draws in screen space on the final (downsampled) image.
func drawHUD(cv *Canvas, s *Scene, cam Camera, opt renderOptions) {
	cv.FillRect(0, 0, float64(cv.W), 24, colHUDBg)
	mode := "SHADED"
	if opt.Wireframe {
		mode = "WIREFRAME OVERLAY"
	}
	orient := "BOTTOM-UP (REFLECTED)"
	if !cam.BottomUp {
		orient = "TOP (PLAN)"
	}
	title := fmt.Sprintf("%s - %s VIEW - %s - LOD %d", opt.Title, orient, mode, cam.LOD())
	cv.Text(8, 8, title, 1, colHUD)
	right := fmt.Sprintf("SCALE 1PX=%.2FM", 1/cam.Scale)
	cv.Text(cv.W-TextWidth(right, 1)-8, 8, right, 1, colHUD)
	drawLegend(cv, 8, 34)
	drawScaleBar(cv, cam)
	drawOrientation(cv, cam)
}

func drawLegend(cv *Canvas, x, y int) {
	w := 150
	h := len(allClasses)*13 + 20
	cv.FillRect(float64(x), float64(y), float64(x+w), float64(y+h), colHUDBg)
	cv.Rect(float64(x), float64(y), float64(x+w), float64(y+h), withAlpha(colHUD, 90), 1)
	cv.Text(x+8, y+5, "DEVICE CLASS", 1, colHUD)
	for i, cl := range allClasses {
		iy := y + 18 + i*13
		cv.FillRect(float64(x+8), float64(iy), float64(x+16), float64(iy+8), cl.Color)
		cv.Text(x+22, iy, cl.Name, 1, colHUD)
	}
}

// drawScaleBar draws a metric bar in the bottom-right corner.
func drawScaleBar(cv *Canvas, cam Camera) {
	meters := 5.0
	px := meters * cam.Scale
	for px > float64(cv.W)/3 && meters > 1 {
		meters--
		px = meters * cam.Scale
	}
	x1 := float64(cv.W) - 20
	y := float64(cv.H) - 18
	x0 := x1 - px
	cv.Line(x0, y, x1, y, colHUD, 2)
	cv.Line(x0, y-4, x0, y+4, colHUD, 2)
	cv.Line(x1, y-4, x1, y+4, colHUD, 2)
	label := fmt.Sprintf("%dM", int(meters))
	cv.Text(int(x0+x1)/2-TextWidth(label, 1)/2, int(y)-14, label, 1, colHUD)
}

// drawOrientation shows the view handedness: in the bottom-up view east
// points left on screen (the plan is mirrored), which is the whole point
// of the reflected ceiling projection.
func drawOrientation(cv *Canvas, cam Camera) {
	cx := float64(cv.W) - 44
	cy := 52.0
	cv.Ring(cx, cy, 16, withAlpha(colHUD, 160), 1.2)
	cv.Line(cx, cy+12, cx, cy-12, colHUD, 1.4)
	cv.Line(cx-4, cy-7, cx, cy-12, colHUD, 1.4)
	cv.Line(cx+4, cy-7, cx, cy-12, colHUD, 1.4)
	cv.Text(int(cx)-3, int(cy)-24, "N", 1, colHUD)
	ex := cx + 22
	if cam.BottomUp {
		ex = cx - 22
	}
	cv.Text(int(ex)-3, int(cy)-4, "E", 1, colHUD)
}
