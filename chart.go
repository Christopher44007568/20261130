package main

import (
	"fmt"
	"math"
)

const (
	chartX0 = 48
	chartY0 = 1078
	chartW  = 1824
	chartH  = 258
	plotX0  = 116
	plotX1  = 1816
	plotY0  = 1136
	plotY1  = 1272
	axisMin = -20.0
	axisMax = 40.0
)

func drawTimelineChart(img *Image) {
	fillRounded(img, chartX0, chartY0, chartW, chartH, 10, panelColor)
	fillRectAlpha(img, chartX0+2, chartY0+2, chartW-4, chartH-4,
		C(0.018, 0.022, 0.028), 0.18)
	strokeRounded(img, chartX0, chartY0, chartW, chartH, 10, borderColor, 0.75)

	drawText(img, 70, 1097, "SOLAR ALTITUDE / CONTINUOUS DAY", 3, textColor)
	drawChartLegend(img)
	drawChartGrid(img)
	drawSunCurve(img)
	drawShadowCurve(img)
	drawMomentMarkers(img)
}

func drawChartLegend(img *Image) {
	y := 1105
	x := 1292
	drawLine(img, x, y+7, x+19, y+7, amberColor, 0.95)
	drawText(img, x+27, y, "ALTITUDE", 2, mutedColor)

	x += 132
	drawLine(img, x, y+7, x+19, y+7, cyanColor, 0.95)
	drawText(img, x+27, y, "SHADOW", 2, mutedColor)

	x += 115
	drawCircle(img, x+4, y+7, 3, amberColor, 1)
	drawText(img, x+15, y, "6 MOMENTS", 2, mutedColor)

	drawText(img, 1840-textWidth("06:34 / 16:52", 2), y,
		"06:34 / 16:52", 2, amberColor)
}

func drawChartGrid(img *Image) {
	for alt := -20.0; alt <= 40; alt += 10 {
		y := int(altY(alt))
		drawDashedLine(img, plotX0, y, plotX1, y, 3, 7,
			C(0.27, 0.29, 0.30), 0.45)
		if alt >= 0 {
			label := fmt.Sprintf("%.0f°", alt)
			drawTextRight(img, plotX0-18, y-6, label, 2, mutedColor)
		}
	}
	for minute := 6 * 60; minute <= 18*60; minute += 120 {
		x := int(timeX(minute))
		drawLine(img, x, plotY0, x, plotY1, C(0.255, 0.270, 0.280), 0.35)
	}
	drawLine(img, plotX0, plotY1, plotX1, plotY1, borderColor, 0.9)
}

func drawSunCurve(img *Image) {
	var prevX, prevY float64
	havePrev := false
	for minute := 6*60 + 10; minute <= 17*60+20; minute++ {
		sun := solarPosition(float64(minute))
		if sun.Altitude < -0.85 {
			havePrev = false
			continue
		}
		x, y := timeX(minute), altY(sun.Altitude)
		if havePrev {
			drawLine(img, int(prevX), int(prevY), int(x), int(y),
				C(0.36, 0.26, 0.12), 0.45)
			drawLine(img, int(prevX), int(prevY-1), int(x), int(y-1),
				amberColor, 0.95)
		}
		prevX, prevY, havePrev = x, y, true
	}
}

func drawShadowCurve(img *Image) {
	var prevX, prevY float64
	havePrev := false
	for minute := sunriseMin; minute <= sunsetMin; minute++ {
		sun := solarPosition(float64(minute))
		if sun.Altitude <= 0.15 {
			havePrev = false
			continue
		}
		ratio := math.Min(shadowLengthRatio(sun.Altitude), 18)
		x := timeX(minute)
		y := plotY0 + clampFloat(ratio/18, 0, 1)*(plotY1-plotY0)
		if havePrev {
			drawLine(img, int(prevX), int(prevY), int(x), int(y), cyanColor, 0.82)
		}
		prevX, prevY, havePrev = x, y, true
	}
	drawText(img, plotX0+3, plotY0+2, "0X", 1, C(0.36, 0.55, 0.58))
	drawTextRight(img, plotX1, plotY1-10, "18X", 1, C(0.36, 0.55, 0.58))
}

func drawMomentMarkers(img *Image) {
	minuteLabelY := plotY1 + 13
	for i, minute := range momentMinutes {
		sun := solarPosition(float64(minute))
		x := int(timeX(minute))
		y := int(altY(sun.Altitude))
		drawCircle(img, x, y, 4, amberColor, 0.95)
		drawCircle(img, x, y, 2, C(0.99, 0.92, 0.73), 1)

		label := fmt.Sprintf("%02d:%02d", minute/60, minute%60)
		drawText(img, x-textWidth(label, 2)/2, minuteLabelY, label, 2,
			C(0.67, 0.66, 0.62))

		if i == 0 || i == len(momentMinutes)-1 {
			mx := int(timeX(minute))
			drawLine(img, mx, y+8, mx, plotY1-1,
				C(0.72, 0.51, 0.23), 0.23)
		}
	}
	drawDashedLine(img, int(timeX(sunriseMin)), plotY0,
		int(timeX(sunriseMin)), plotY1, 3, 5, amberColor, 0.38)
	drawDashedLine(img, int(timeX(sunsetMin)), plotY0,
		int(timeX(sunsetMin)), plotY1, 3, 5, amberColor, 0.38)

	for m := 6 * 60; m <= 18*60; m += 5 {
		if m%60 == 0 {
			continue
		}
		x := int(timeX(m))
		h := 2
		if m%10 == 0 {
			h = 4
		}
		drawLine(img, x, plotY1+1, x, plotY1+h,
			C(0.25, 0.27, 0.28), 0.42)
	}
}

func timeX(minute int) float64 {
	return plotX0 + (float64(minute)-360)/720*float64(plotX1-plotX0)
}

func altY(alt float64) float64 {
	return plotY1 - (alt-axisMin)/(axisMax-axisMin)*float64(plotY1-plotY0)
}

func drawFooter(img *Image) {
	drawLine(img, 48, 1347, 1872, 1347, borderColor, 0.9)
	drawText(img, 48, 1356, "GENERATED IN GO / STANDARD LIBRARY ONLY", 2, mutedColor)
	right := "SUN DISK 14 SAMPLES / GLASS T 0.30 / CONTINUOUS 1-MINUTE TIMELINE"
	drawText(img, 1872-textWidth(right, 2), 1356, right, 2, amberColor)
}
