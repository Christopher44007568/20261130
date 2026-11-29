package monitor

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

func drawMonitorHUD(dst *image.RGBA, frame image.Rectangle, params Params) {
	if frame.Empty() {
		return
	}
	pad := max(12, frame.Dx()/80)
	hudScale := 2
	if frame.Dx() < 640 {
		hudScale = 1
	}
	bigScale := hudScale + 1

	drawFrameBorder(dst, frame)
	if params.Thirds {
		drawThirds(dst, frame)
	}
	if params.Center {
		drawCenterCross(dst, frame)
	}

	action := SafeRect(frame, 0.90)
	title := SafeRect(frame, 0.80)
	if params.SafeFrame {
		strokeRect(dst, action, withAlpha(colAction, 205), 2)
		strokeRect(dst, title, withAlpha(colTitle, 210), 1)
	}

	leftX := frame.Min.X + pad
	topY := frame.Min.Y + pad
	DrawTextShadow(dst, leftX, topY, "FRAME "+params.Aspect.String(), hudScale, colFrame)

	statusY := topY + 10*hudScale + 8
	fillCircle(dst, leftX+4, statusY+4, max(3, hudScale+1), color.RGBA{255, 72, 67, 255})
	statusX := leftX + 14
	DrawTextShadow(dst, statusX, statusY, "REC", hudScale, color.RGBA{255, 116, 108, 255})
	statusX += TextWidth("REC", hudScale) + 14
	if params.SafeFrame {
		DrawTextShadow(dst, statusX, statusY, "ACTION 90", hudScale, colAction)
		statusX += TextWidth("ACTION 90", hudScale) + 12
		DrawTextShadow(dst, statusX, statusY, "TITLE 80", hudScale, colTitle)
	} else {
		DrawTextShadow(dst, statusX, statusY, "SAFE OFF", hudScale, colMuted)
	}

	rightX := frame.Max.X - pad
	drawRightAligned(dst, rightX, topY, "ASPECT "+params.Aspect.String(), hudScale, colMuted)
	drawRightAligned(dst, rightX, topY+10*hudScale+12, params.Lens.Name, hudScale, colMagenta)
	drawRightAligned(dst, rightX, topY+20*hudScale+18,
		fmt.Sprintf("%.0f MM", params.Lens.FocalMM), bigScale, colText)
	drawRightAligned(dst, rightX, topY+32*hudScale+22,
		fmt.Sprintf("LENS %d/%d", LensIndex(params.Lens.ID), len(Lenses)), hudScale, colMuted)

	drawFocusRuler(dst, frame, params, hudScale)
}

func drawFrameBorder(dst *image.RGBA, frame image.Rectangle) {
	strokeRect(dst, frame, withAlpha(colFrame, 230), 2)
	tick := max(18, min(frame.Dx(), frame.Dy())/20)
	col := colFrame
	for _, corner := range [][2]int{
		{frame.Min.X, frame.Min.Y},
		{frame.Max.X, frame.Min.Y},
		{frame.Min.X, frame.Max.Y},
		{frame.Max.X, frame.Max.Y},
	} {
		x, y := corner[0], corner[1]
		sx, sy := 1, 1
		if x == frame.Max.X {
			sx = -1
		}
		if y == frame.Max.Y {
			sy = -1
		}
		x0, x1 := x, x+sx*tick
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		y0, y1 := y, y+sy*tick
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		fillRect(dst, image.Rect(x0, y, x1, y+4), col)
		fillRect(dst, image.Rect(x, y0, x+4, y1), col)
	}
}

func drawThirds(dst *image.RGBA, frame image.Rectangle) {
	col := color.RGBA{130, 207, 235, 82}
	for i := 1; i < 3; i++ {
		x := frame.Min.X + frame.Dx()*i/3
		dashedLine(dst, x, frame.Min.Y, x, frame.Max.Y, col, 8, 9)
		y := frame.Min.Y + frame.Dy()*i/3
		dashedLine(dst, frame.Min.X, y, frame.Max.X, y, col, 8, 9)
	}
}

func drawCenterCross(dst *image.RGBA, frame image.Rectangle) {
	cx := frame.Min.X + frame.Dx()/2
	cy := frame.Min.Y + frame.Dy()/2
	arm := max(10, min(frame.Dx(), frame.Dy())/40)
	col := color.RGBA{242, 248, 242, 185}
	line(dst, cx-arm, cy, cx+arm, cy, col, 1)
	line(dst, cx, cy-arm, cx, cy+arm, col, 1)
	fillCircle(dst, cx, cy, 2, col)
}

func drawFocusRuler(dst *image.RGBA, frame image.Rectangle, params Params, scale int) {
	pad := max(12, frame.Dx()/80)
	panelW := min(frame.Dx()-2*pad, 900)
	panelH := max(58, 34+9*scale)
	panel := image.Rect(
		frame.Min.X+(frame.Dx()-panelW)/2,
		frame.Max.Y-pad-panelH,
		frame.Min.X+(frame.Dx()+panelW)/2,
		frame.Max.Y-pad,
	)
	fillRect(dst, panel, color.RGBA{4, 8, 12, 188})
	strokeRect(dst, panel, color.RGBA{120, 224, 255, 92}, 1)

	label := "FOCUS " + FormatDistance(params.FocusM)
	DrawTextShadow(dst, panel.Min.X+10, panel.Min.Y+8, label, scale, colCyan)

	if panel.Dx() > 520 {
		near, far := depthOfField(params.Lens, params.FocusM)
		dof := fmt.Sprintf("DOF %.2f - %s", near, FormatDistance(far))
		drawRightAligned(dst, panel.Max.X-10, panel.Min.Y+8, dof, 1, colMuted)
	}

	ruler := NewFocusScale()
	x0 := panel.Min.X + 14
	x1 := panel.Max.X - 14
	baseline := panel.Min.Y + 10*scale + 22
	line(dst, x0, baseline, x1, baseline, withAlpha(colCyan, 170), 1)

	near, far := depthOfField(params.Lens, params.FocusM)
	if panelW > 400 && !math.IsInf(near, 1) {
		bx0 := focusX(near, x0, x1, ruler)
		bx1 := focusX(far, x0, x1, ruler)
		if bx1-bx0 < 3 {
			bx1 = bx0 + 3
		}
		fillRect(dst, image.Rect(bx0, baseline-3, bx1, baseline+4), color.RGBA{98, 224, 255, 64})
		line(dst, bx0, baseline-5, bx0, baseline+8, withAlpha(colCyan, 150), 1)
		if !math.IsInf(far, 1) {
			line(dst, bx1, baseline-5, bx1, baseline+8, withAlpha(colCyan, 150), 1)
		}
	}

	ticks := focusTicks(panelW)
	lastLabelRight := x0 - 100
	for _, tick := range ticks {
		x := focusX(tick, x0, x1, ruler)
		line(dst, x, baseline-4, x, baseline+4, withAlpha(colCyan, 150), 1)
		tickLabel := focusTickLabel(tick)
		labelLeft := x - TextWidth(tickLabel, 1)/2
		if math.IsInf(tick, 1) {
			labelLeft = x1 - TextWidth(tickLabel, 1)
		}
		if labelLeft >= lastLabelRight+8 || math.IsInf(tick, 1) {
			DrawTextShadow(dst, labelLeft, baseline+7, tickLabel, 1, colMuted)
			lastLabelRight = labelLeft + TextWidth(tickLabel, 1)
		}
	}

	focusK := focusX(params.FocusM, x0, x1, ruler)
	line(dst, focusK, baseline-14, focusK, baseline+3, colAccent, 2)
	fillTriangle(dst, focusK, baseline-16, focusK-6, baseline-25, focusK+6, baseline-25, colAccent)
}

func focusTicks(panelWidth int) []float64 {
	if panelWidth < 430 {
		return []float64{MinFocusM, 1, 3, 10, math.Inf(1)}
	}
	if panelWidth < 650 {
		return []float64{MinFocusM, 0.7, 1, 2, 3, 5, 10, math.Inf(1)}
	}
	return []float64{MinFocusM, 0.5, 0.7, 1, 1.5, 2, 3, 5, 10, 20, math.Inf(1)}
}

func focusX(distance float64, x0, x1 int, scale FocusScale) int {
	position := scale.Position(distance)
	return x0 + int(math.Round(position*float64(x1-x0)))
}

func focusTickLabel(distance float64) string {
	if math.IsInf(distance, 1) {
		return "INF"
	}
	if distance < 1 {
		return fmt.Sprintf("%.1f", distance)
	}
	return fmt.Sprintf("%.0f", distance)
}

func drawRightAligned(dst *image.RGBA, right, y int, text string, scale int, col color.RGBA) {
	DrawTextShadow(dst, right-TextWidth(text, scale), y, text, scale, col)
}

// depthOfField uses a full-frame circle of confusion to keep the ruler tied
// to the selected lens' aperture as well as its focal length.
func depthOfField(lens Lens, focus float64) (near, far float64) {
	focal := lens.FocalMM / 1000
	aperture := max(1.0, lens.Aperture)
	coc := 0.029 / 1000
	hyperfocal := focal*focal/(aperture*coc) + focal
	if math.IsInf(focus, 1) || focus >= hyperfocal {
		return hyperfocal, math.Inf(1)
	}
	near = focus * (hyperfocal - focal) / (hyperfocal + focus - 2*focal)
	far = focus * (hyperfocal - focal) / (hyperfocal - focus)
	if far < 0 {
		far = math.Inf(1)
	}
	return near, far
}
