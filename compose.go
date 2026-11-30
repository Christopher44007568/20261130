package main

import "fmt"

const (
	canvasW = 1920
	canvasH = 1380
	panelW  = 592
	panelH  = 438
)

var (
	bgColor     = C(0.050, 0.055, 0.063)
	panelColor  = C(0.068, 0.075, 0.083)
	borderColor = C(0.165, 0.180, 0.194)
	textColor   = C(0.840, 0.825, 0.770)
	mutedColor  = C(0.470, 0.485, 0.485)
	amberColor  = C(0.840, 0.565, 0.205)
	cyanColor   = C(0.310, 0.650, 0.720)
)

func buildStudy() (*Image, error) {
	img := NewImage(canvasW, canvasH)
	fillImage(img, bgColor)
	drawHeader(img)

	scene := buildScene()
	positions := [6]int{48, 662, 1276}
	for i, minute := range momentMinutes {
		x := positions[i%3]
		y := 154
		if i >= 3 {
			y = 614
		}
		panel := renderPanel(scene, minute, panelW, panelH)
		drawPanelCard(img, x, y, panel, i, minute)
	}
	drawTimelineChart(img)
	drawFooter(img)
	return img, nil
}

func drawHeader(img *Image) {
	drawText(img, 48, 21, "SOLAR GEOMETRY / SHANGHAI", 2, amberColor)
	drawText(img, 48, 39, "DAYLIGHT / SHADOW STUDY", 5, textColor)
	drawText(img, 48, 89, "CONTINUOUS SUN PATH / SOFT SHADOWS / GLASS TRANSMISSION", 2, mutedColor)

	xr := canvasW - 48
	drawTextRight(img, xr, 20, "31.23°N / 121.47°E", 2, amberColor)
	drawTextRight(img, xr, 41, "2026.11.30 / UTC+8", 2, mutedColor)
	drawTextRight(img, xr, 62, "SUNRISE 06:34 / SUNSET 16:52", 2, amberColor)

	drawLine(img, 48, 111, 1872, 111, borderColor, 1)
	drawLine(img, 48, 111, 285, 111, amberColor, 0.75)
}

func drawPanelCard(img *Image, x, y int, panel *Image, frame, minute int) {
	fillRounded(img, x-2, y-2, panelW+4, panelH+4, 10, borderColor)
	fillRounded(img, x, y, panelW, panelH, 9, panelColor)
	pasteRounded(img, x, y, panel, 9)

	fillRectAlpha(img, x, y, panelW, 58, C(0.005, 0.008, 0.010), 0.12)
	fillRectAlpha(img, x, y+panelH-61, panelW, 61, C(0.005, 0.008, 0.010), 0.73)
	drawLine(img, x+16, y+panelH-61, x+54, y+panelH-61, amberColor, 0.9)

	timeText := fmt.Sprintf("%02d:%02d", minute/60, minute%60)
	drawText(img, x+19, y+13, timeText, 4, C(0.10, 0.09, 0.075))
	drawText(img, x+17, y+11, timeText, 4, C(0.925, 0.910, 0.855))

	sun := solarPosition(float64(minute))
	alt := fmt.Sprintf("ALT %+.1f°", sun.Altitude)
	az := fmt.Sprintf("AZ %.0f°", sun.Azimuth)
	drawTextRight(img, x+panelW-14, y+14, alt, 2, C(0.19, 0.18, 0.16))
	drawTextRight(img, x+panelW-16, y+12, alt, 2, C(0.84, 0.82, 0.76))
	drawTextRight(img, x+panelW-16, y+31, az, 2, amberColor)

	drawText(img, x+16, y+panelH-50, "SOUTH ELEVATION / COURTYARD", 2,
		C(0.800, 0.790, 0.745))
	ratio := fmt.Sprintf("SHADOW %.1fX", shadowLengthRatio(sun.Altitude))
	drawTextRight(img, x+panelW-16, y+panelH-50, ratio, 2, amberColor)
	frameText := fmt.Sprintf("FRAME %02d / 06", frame+1)
	drawTextRight(img, x+panelW-16, y+panelH-30, frameText, 2, C(0.56, 0.56, 0.54))

	strokeRounded(img, x-2, y-2, panelW+4, panelH+4, 10, borderColor, 0.68)
}

func drawTextRight(img *Image, right, y int, s string, scale int, c Color) {
	drawText(img, right-textWidth(s, scale), y, s, scale, c)
}
