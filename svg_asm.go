package main

import (
	"fmt"
	"math"
)

// renderAssembly draws both parts plus a coloured clearance map ring.
// Ring colour always encodes TRUE clearance; the ring is a display-only
// gauge placed outside the housing.
func renderAssembly(samples []Sample, a Analysis, scale float64) string {
	s := newSVG(760, 820)
	cx, cy := 380.0, 400.0
	px := 300.0 / (housingOuterR + 14)
	s.text(24, 36, "t", "start", "装配体彩色间隙图 Assembly clearance map")
	s.text(24, 56, "s", "start", fmt.Sprintf("偏差显示放大 ×%.0f ｜ 颜色=真实间隙（红=干涉 黄=近零 绿=正常）", scale))
	s.circle(cx, cy, housingOuterR*px, `fill="#d8dee7" stroke="#64748b" stroke-width="1.2"`)
	n := len(samples)
	borePath, shaftPath := "", ""
	for i := 0; i <= n; i++ {
		sm := samples[i%n]
		xb, yb := polar(cx, cy, DisplayRadius(boreNominalR, sm.BoreDev, scale)*px, sm.AngleDeg)
		xs, ys := polar(cx, cy, DisplayRadius(shaftNominalR, sm.ShaftDev, scale)*px, sm.AngleDeg)
		if i == 0 {
			borePath = fmt.Sprintf("M %.2f %.2f", xb, yb)
			shaftPath = fmt.Sprintf("M %.2f %.2f", xs, ys)
		} else {
			borePath += fmt.Sprintf(" L %.2f %.2f", xb, yb)
			shaftPath += fmt.Sprintf(" L %.2f %.2f", xs, ys)
		}
	}
	s.path(borePath+" Z", `fill="#ffffff" stroke="#64748b" stroke-width="1"`)
	s.path(shaftPath+" Z", `fill="#a9bdd6" stroke="#475569" stroke-width="1.2"`)
	s.circle(cx, cy, boreNominalR*px, `fill="none" stroke="#334155" stroke-width="0.8" stroke-dasharray="4 4"`)
	s.circle(cx, cy, shaftNominalR*px, `fill="none" stroke="#334155" stroke-width="0.8" stroke-dasharray="4 4"`)
	ringR := (housingOuterR + 7) * px
	for i := 0; i < n; i += 2 {
		s0, s1 := samples[i], samples[(i+2)%n]
		s.path(arcPath(cx, cy, ringR, s0.AngleDeg, s1.AngleDeg),
			fmt.Sprintf(`fill="none" stroke="%s" stroke-width="10"`, clearanceColor((s0.Clearance+s1.Clearance)/2)))
	}
	step := 360.0 / float64(n)
	for _, rg := range a.InterferenceRanges {
		s.path(arcPath(cx, cy, ringR+12, rg.StartDeg, rg.EndDeg+step),
			`fill="none" stroke="#b91c1c" stroke-width="3" stroke-dasharray="6 3"`)
		mid := rg.StartDeg + math.Mod(rg.EndDeg-rg.StartDeg+360, 360)/2
		x, y := polar(cx, cy, ringR+26, mid)
		s.text(x, y, "warn", "middle", fmt.Sprintf("干涉 %.1f°–%.1f°", rg.StartDeg, rg.EndDeg))
	}
	wx, wy := polar(cx, cy, ringR+4, a.WorstAngleDeg)
	s.line(cx, cy, wx, wy, `stroke="#b91c1c" stroke-width="1.4" stroke-dasharray="3 3"`)
	s.text(wx+6, wy-6, "warn", "start", fmt.Sprintf("最差 %.2f°  c=%.4f", a.WorstAngleDeg, a.MinClearanceMM))
	lx, ly, lw := 60.0, 756.0, 300.0
	for i := 0; i < 100; i++ {
		c := -0.032 + float64(i)/99*(0.052+0.032)
		s.line(lx+float64(i)*lw/100, ly, lx+float64(i)*lw/100, ly+12,
			fmt.Sprintf(`stroke="%s" stroke-width="1.2"`, clearanceColor(c)))
	}
	s.text(lx, ly+28, "s", "start", "-0.032")
	s.text(lx+lw/2, ly+28, "s", "middle", "0.000")
	s.text(lx+lw, ly+28, "s", "end", "+0.052")
	s.text(lx+lw+16, ly+12, "s", "start", "真实间隙 mm")
	s.text(420, 768, "v", "start",
		fmt.Sprintf("间隙 [%.4f, %.4f] mm ｜ 干涉 %d/%d 样本（%.1f%%）", a.MinClearanceMM, a.MaxClearanceMM, a.InterferenceSamples, a.Sampling, 100*a.InterferenceFraction))
	s.text(420, 790, "s", "start", "外圈色环为显示量规；分类始终基于未放大真实值")
	return s.String()
}
