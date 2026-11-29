package main

import (
	"fmt"
	"math"
)

const (
	ink       = "#e8f1f4"
	muted     = "#7f9aa6"
	muted2    = "#55717e"
	panelBG   = "#12232e"
	panelEdge = "#264352"
)

func (s *svgCanvas) card(x, y, w, h float64) {
	s.rect(x, y, w, h, 10, panelBG, panelEdge, 1, 1)
}

func drawHeatPanel(s *svgCanvas, path *CablePath, req RouteRequest, result *RouteResult, x, y, w, h float64) {
	s.card(x, y, w, h)
	s.text(x+16, y+26, 13, 700, ink, "start", "BEND HEATMAP")
	s.monoText(x+w-16, y+26, 9, muted, "end", fmt.Sprintf("Rmin %.1f mm", req.Config.MinBendRadius*1000))

	stripX := x + 18
	stripY := y + 42
	stripW := w - 36
	stripH := 16.0
	for i := 0; i+1 < len(path.Samples); i++ {
		a, b := path.Samples[i], path.Samples[i+1]
		x1 := stripX + stripW*a.S/path.Length
		x2 := stripX + stripW*b.S/path.Length
		fill := rgbHexColor(heatColor((a.Heat + b.Heat) * 0.5))
		s.printf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s"/>`,
			x1, stripY, math.Max(0.6, x2-x1+0.4), stripH, fill)
	}
	s.rect(stripX, stripY, stripW, stripH, 4, "none", "#3f5e6c", 1, 1)
	s.monoText(stripX, stripY-5, 7, muted2, "start", "CONNECTOR")
	s.monoText(stripX+stripW, stripY-5, 7, muted2, "end", "CONNECTOR")

	plotL := x + 52
	plotR := x + w - 18
	plotT := y + 102
	plotB := y + 184
	for i := 0; i <= 4; i++ {
		u := float64(i) / 4
		yy := plotB - u*(plotB-plotT)
		s.line(plotL, yy, plotR, yy, "#284653", 0.8, 0.75)
		s.monoText(plotL-8, yy+3, 8, muted, "end", fmt.Sprintf("%.1f", u))
	}
	s.line(plotL, plotT, plotL, plotB, "#456675", 1, 0.9)
	s.line(plotL, plotB, plotR, plotB, "#456675", 1, 0.9)
	s.dashedLine(plotL, plotT, plotR, plotT, "#e74c3c", 1.1, 0.75)
	s.monoText(plotR, plotT-5, 8, "#ff8b79", "end", "AT LIMIT")

	peak := 0.0
	peakS := 0.0
	prevX, prevY := plotL, plotB
	for _, sample := range path.Samples {
		px := plotL + (plotR-plotL)*sample.S/path.Length
		py := plotB - clamp01(sample.Heat)*(plotB-plotT)
		fill := rgbHexColor(heatColor(sample.Heat))
		s.line(prevX, prevY, px, py, fill, 2.4, 0.98)
		prevX, prevY = px, py
		if sample.Heat > peak {
			peak, peakS = sample.Heat, sample.S
		}
	}
	px := plotL + (plotR-plotL)*peakS/path.Length
	py := plotB - clamp01(peak)*(plotB-plotT)
	s.circle(px, py, 3.4, rgbHexColor(heatColor(peak)), "#0d1720", 1.2, 1)
	labelX := px + 7
	anchor := "start"
	if labelX > plotR-60 {
		labelX, anchor = px-7, "end"
	}
	s.monoText(labelX, py-6, 8, "#ffb0a2", anchor, fmt.Sprintf("peak %.2f @ %.0f mm", peak, peakS*1000))

	s.monoText(plotL, y+208, 8, muted, "start", "0")
	s.monoText((plotL+plotR)/2, y+208, 8, muted, "middle", "ARC LENGTH")
	s.monoText(plotR, y+208, 8, muted, "end", fmt.Sprintf("%.0f mm", path.Length*1000))
	clearance := result.Collisions.MinClearance * 1000
	s.monoText(x+18, y+230, 8, "#87b6c7", "start",
		fmt.Sprintf("MIN CLEARANCE %.2f mm   |   COLLISIONS %d   |   REROUTES %d",
			clearance, result.Collisions.Collisions, result.RerouteSteps))
}

func rgbHexColor(c Color) string {
	return rgbHex(int(math.Round(c.R)), int(math.Round(c.G)), int(math.Round(c.B)))
}

func drawSectionsPanel(s *svgCanvas, path *CablePath, req RouteRequest, mesh *TubeMesh, x, y, w, h float64) {
	s.card(x, y, w, h)
	s.text(x+16, y+26, 13, 700, ink, "start", "CROSS-SECTIONS")
	s.monoText(x+w-16, y+26, 9, muted, "end", fmt.Sprintf("RADIAL SEGMENTS %d", mesh.RadialSegments))

	idxs := []int{0, len(path.Samples) * 34 / 100, len(path.Samples) * 67 / 100, len(path.Samples) - 1}
	cards := [4][2]float64{
		{x + 14, y + 42}, {x + 195, y + 42},
		{x + 14, y + 202}, {x + 195, y + 202},
	}
	cardW, cardH := 163.0, 150.0
	for i, idx := range idxs {
		sample := path.Samples[clampInt(idx, 0, len(path.Samples)-1)]
		cx0, cy0 := cards[i][0], cards[i][1]
		s.rect(cx0, cy0, cardW, cardH, 7, "#0e1c25", "#244351", 1, 1)
		cx, cy := cx0+53, cy0+67
		col := heatColor(sample.Heat)
		fill := rgbHexColor(col)
		const outerR = 34.0
		s.circle(cx, cy, outerR, fill, fill, 0.1, 0.18)
		s.circle(cx, cy, outerR, "none", fill, 2.1, 1)
		s.circle(cx, cy, outerR-4, "none", "#97aab2", 1.1, 0.72)
		s.circle(cx, cy, outerR-9, "#14262f", "#506d79", 1, 1)

		copper := rgbHex(181, 112, 56)
		strandR := (outerR - 12) * 0.48
		s.circle(cx, cy, strandR+4.7, copper, "#d59159", 0.8, 1)
		for k := 0; k < 6; k++ {
			a := 2 * math.Pi * float64(k) / 6
			sx := cx + math.Cos(a)*strandR*0.56
			sy := cy + math.Sin(a)*strandR*0.56
			s.circle(sx, sy, strandR*0.36, copper, "#d59159", 0.65, 1)
		}
		s.circle(cx, cy, 1.4, "#ffd6a8", "#ffd6a8", 0.4, 1)

		labelX := cx0 + 98
		s.monoText(labelX, cy0+19, 9, ink, "start", fmt.Sprintf("s = %.0f mm", sample.S*1000))
		s.monoText(labelX, cy0+38, 8, muted, "start", fmt.Sprintf("D = %.1f mm", req.CableRadius*2000))
		radiusText := "R = straight"
		if !math.IsInf(sample.Radius, 1) {
			radiusText = fmt.Sprintf("R = %.1f mm", sample.Radius*1000)
		}
		s.monoText(labelX, cy0+56, 8, muted, "start", radiusText)
		s.monoText(labelX, cy0+74, 8, fill, "start", fmt.Sprintf("heat %.2f", sample.Heat))
		s.monoText(labelX, cy0+92, 8, muted2, "start", "strands: 7")
		s.line(cx-outerR-6, cy, cx+outerR+6, cy, "#65c7e8", 0.9, 0.65)
		s.line(cx, cy-outerR-6, cx, cy+outerR+6, "#65c7e8", 0.9, 0.42)
		s.monoText(cx0+8, cy0+cardH-10, 7, muted2, "start", "T normal to section")
	}
	s.monoText(x+16, y+h-12, 8, muted2, "start",
		"7-STRAND CORE | 14 mm OD JACKET | HEAT = Rmin / LOCAL R")
}
