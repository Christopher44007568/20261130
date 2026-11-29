package main

import (
	"fmt"
	"math"
)

// renderNominal draws the assembly at nominal dimensions (no deviation).
func renderNominal() string {
	s := newSVG(560, 600)
	cx, cy := 280.0, 300.0
	px := 8.0 // px per mm, uniform: scaling cannot change the fit
	s.text(24, 36, "t", "start", "名义模型 Nominal model")
	s.text(24, 56, "s", "start", "轴 Ø40 / 轴承孔 Ø40.036 ｜ 单位 mm ｜ 未叠加偏差")
	// housing, bore, shaft
	s.circle(cx, cy, housingOuterR*px, `fill="#d8dee7" stroke="#64748b" stroke-width="1.2"`)
	s.circle(cx, cy, boreNominalR*px, `fill="#ffffff" stroke="#334155" stroke-width="1" stroke-dasharray="5 4"`)
	s.circle(cx, cy, shaftNominalR*px, `fill="#a9bdd6" stroke="#475569" stroke-width="1.2"`)
	// centre lines
	s.line(cx-housingOuterR*px-14, cy, cx+housingOuterR*px+14, cy, `stroke="#94a3b8" stroke-width="0.7" stroke-dasharray="10 4 2 4"`)
	s.line(cx, cy-housingOuterR*px-14, cx, cy+housingOuterR*px+14, `stroke="#94a3b8" stroke-width="0.7" stroke-dasharray="10 4 2 4"`)
	// radial callouts
	x1, y1 := polar(cx, cy, shaftNominalR*px, 35)
	s.line(cx, cy, x1, y1, `stroke="#475569" stroke-width="1"`)
	s.text((cx+x1)/2-6, (cy+y1)/2, "s", "end", fmt.Sprintf("R%.3f 轴", shaftNominalR))
	x2, y2 := polar(cx, cy, boreNominalR*px, 125)
	s.line(cx, cy, x2, y2, `stroke="#64748b" stroke-width="1"`)
	s.text((cx+x2)/2+8, (cy+y2)/2, "s", "start", fmt.Sprintf("R%.3f 孔", boreNominalR))
	x3, y3 := polar(cx, cy, housingOuterR*px, 215)
	s.line(cx, cy, x3, y3, `stroke="#64748b" stroke-width="1"`)
	s.text((cx+x3)/2+8, (cy+y3)/2, "s", "start", fmt.Sprintf("R%.1f 外形", housingOuterR))
	// nominal clearance note
	s.text(24, 580, "v", "start", fmt.Sprintf("名义半径间隙 = %.3f - %.3f = %.3f mm", boreNominalR, shaftNominalR, boreNominalR-shaftNominalR))
	return s.String()
}

// renderPart draws one part with its exaggerated deviation field.
// Geometry is magnified about the nominal radius; colours come from
// TRUE signed deviations, so magnification never changes the reading.
func renderPart(name string, isBore bool, nominalR, tol float64, field DeviationField, samples []Sample, scale float64) string {
	s := newSVG(640, 700)
	cx, cy := 320.0, 340.0
	maxDev := 0.0
	for _, h := range field {
		maxDev += math.Abs(h.Amplitude)
	}
	maxR := nominalR + scale*maxDev
	px := 250.0 / maxR
	if isBore {
		maxR = housingOuterR
		px = 250.0 / maxR
	}
	title := "单件：轴偏差场 Shaft deviation field"
	if isBore {
		title = "单件：轴承孔偏差场 Bore deviation field"
	}
	s.text(24, 36, "t", "start", title)
	s.text(24, 56, "s", "start", fmt.Sprintf("%s ｜ 名义 R%.3f ｜ 公差 ±%.3f ｜ 偏差显示放大 ×%.0f（真实值不变）", name, nominalR, tol, scale))

	// tolerance band (display-scaled about nominal, same convention)
	rOut := (nominalR + scale*tol) * px
	rIn := (nominalR - scale*tol) * px
	s.circle(cx, cy, rOut, `fill="#7e22ce" fill-opacity="0.10"`)
	s.circle(cx, cy, rIn, `fill="#f8fafc"`)

	// exaggerated surface polygon
	n := len(samples)
	d := ""
	for i := 0; i <= n; i++ {
		sm := samples[i%n]
		dev := sm.ShaftDev
		if isBore {
			dev = sm.BoreDev
		}
		x, y := polar(cx, cy, DisplayRadius(nominalR, dev, scale)*px, sm.AngleDeg)
		if i == 0 {
			d = fmt.Sprintf("M %.2f %.2f", x, y)
		} else {
			d += fmt.Sprintf(" L %.2f %.2f", x, y)
		}
	}
	if isBore {
		s.circle(cx, cy, housingOuterR*px, `fill="#d8dee7" stroke="#64748b" stroke-width="1.2"`)
		s.path(d+" Z", `fill="#ffffff" stroke="none"`)
	} else {
		s.path(d+" Z", `fill="#a9bdd6" stroke="none"`)
	}

	// nominal reference circle
	s.circle(cx, cy, nominalR*px, `fill="none" stroke="#334155" stroke-width="1" stroke-dasharray="5 4"`)

	// coloured surface strokes, colour = true deviation (every 2nd sample)
	for i := 0; i < n; i += 2 {
		s0, s1 := samples[i], samples[(i+2)%n]
		d0, d1 := s0.ShaftDev, s1.ShaftDev
		if isBore {
			d0, d1 = s0.BoreDev, s1.BoreDev
		}
		r0 := DisplayRadius(nominalR, d0, scale) * px
		seg := arcPath(cx, cy, r0, s0.AngleDeg, s1.AngleDeg)
		s.path(seg, fmt.Sprintf(`fill="none" stroke="%s" stroke-width="3"`, devColor((d0+d1)/2, tol)))
	}

	// out-of-tolerance range markers
	step := 360.0 / float64(n)
	ootFlag := Sample.ShaftOOT
	if isBore {
		ootFlag = Sample.BoreOOT
	}
	for _, rg := range flagRanges(samples, step, ootFlag) {
		mid := rg.StartDeg + math.Mod(rg.EndDeg-rg.StartDeg+360, 360)/2
		x, y := polar(cx, cy, (maxR+14)*px, mid)
		anchor := "middle"
		s.text(x, y, "vio", anchor, fmt.Sprintf("超差 %.1f°–%.1f°", rg.StartDeg, rg.EndDeg))
		s.path(arcPath(cx, cy, (maxR+6)*px, rg.StartDeg, rg.EndDeg+step), `fill="none" stroke="#7e22ce" stroke-width="4" stroke-linecap="round"`)
	}

	// legend + stats
	s.text(24, 640, "s", "start", "表面着色：蓝=公差内（浅→深 = -tol→+tol）｜ 紫=超差 ｜ 虚线=名义圆 ｜ 紫带=公差带")
	devMin, devMax := math.Inf(1), math.Inf(-1)
	for _, sm := range samples {
		dv := sm.ShaftDev
		if isBore {
			dv = sm.BoreDev
		}
		devMin, devMax = math.Min(devMin, dv), math.Max(devMax, dv)
	}
	s.text(24, 664, "v", "start", fmt.Sprintf("真实偏差范围 [%+.4f, %+.4f] mm（正=沿外法向，两件一致）", devMin, devMax))
	return s.String()
}
