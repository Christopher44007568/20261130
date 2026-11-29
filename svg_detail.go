package main

import (
	"fmt"
	"math"
)

// renderDetail unwraps the fit interface around the worst angle into a
// strip: x = angle, y = display radius. Band colour and all callouts
// use TRUE values; only the geometry is magnified (identically for
// both parts, about each nominal radius).
func renderDetail(samples []Sample, a Analysis, scale float64) string {
	s := newSVG(1100, 620)
	half := 30.0
	center := a.WorstAngleDeg
	s.text(24, 36, "t", "start", "局部超差区 Detail: out-of-tolerance zone")
	s.text(24, 56, "s", "start",
		fmt.Sprintf("围绕最差角 %.2f° 展开 ±%.0f° ｜ 几何放大 ×%.0f ｜ 颜色与标注=真实值", center, half, scale))
	type pt struct{ ang, sd, bd, clr float64 }
	var pts []pt
	for _, sm := range samples {
		d := math.Mod(sm.AngleDeg-center+540, 360) - 180
		if math.Abs(d) <= half {
			pts = append(pts, pt{d, sm.ShaftDev, sm.BoreDev, sm.Clearance})
		}
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range pts {
		ds := DisplayRadius(shaftNominalR, p.sd, scale)
		db := DisplayRadius(boreNominalR, p.bd, scale)
		lo = math.Min(lo, math.Min(ds, db))
		hi = math.Max(hi, math.Max(ds, db))
	}
	lo = math.Min(lo, DisplayRadius(shaftNominalR, -shaftTol, scale)) - 0.02
	hi = math.Max(hi, DisplayRadius(boreNominalR, boreTol, scale)) + 0.02
	x0, x1 := 90.0, 1060.0
	y0, y1 := 480.0, 90.0
	mapX := func(d float64) float64 { return x0 + (d+half)/(2*half)*(x1-x0) }
	mapY := func(r float64) float64 { return y0 + (r-lo)/(hi-lo)*(y1-y0) }
	shade := func(isShaft bool) {
		runStart, prev := math.Inf(1), -half
		flush := func(end float64) {
			if runStart <= end {
				xa, xb := mapX(runStart), mapX(end)
				fmt.Fprintf(&s.buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#7e22ce" fill-opacity="0.08"/>`,
					xa, y1, xb-xa, y0-y1)
			}
			runStart = math.Inf(1)
		}
		for _, p := range pts {
			dv, tol := p.bd, boreTol
			if isShaft {
				dv, tol = p.sd, shaftTol
			}
			if math.Abs(dv) > tol {
				if runStart == math.Inf(1) {
					runStart = p.ang
				}
				prev = p.ang
			} else if runStart != math.Inf(1) {
				flush(prev)
			}
		}
		flush(prev)
	}
	shade(true)
	shade(false)
	tolLine := func(nominal, sign, tol float64, col string) {
		y := mapY(DisplayRadius(nominal, sign*tol, scale))
		s.line(x0, y, x1, y, fmt.Sprintf(`stroke="%s" stroke-width="1" stroke-dasharray="6 4"`, col))
	}
	tolLine(shaftNominalR, 1, shaftTol, "#93c5fd")
	tolLine(shaftNominalR, -1, shaftTol, "#93c5fd")
	tolLine(boreNominalR, 1, boreTol, "#c4b5fd")
	tolLine(boreNominalR, -1, boreTol, "#c4b5fd")
	for i := 0; i+1 < len(pts); i++ {
		p, q := pts[i], pts[i+1]
		xa, xb := mapX(p.ang), mapX(q.ang)
		ysA := mapY(DisplayRadius(shaftNominalR, p.sd, scale))
		ybA := mapY(DisplayRadius(boreNominalR, p.bd, scale))
		ysB := mapY(DisplayRadius(shaftNominalR, q.sd, scale))
		ybB := mapY(DisplayRadius(boreNominalR, q.bd, scale))
		d := fmt.Sprintf("M %.2f %.2f L %.2f %.2f L %.2f %.2f L %.2f %.2f Z", xa, ysA, xb, ysB, xb, ybB, xa, ybA)
		s.path(d, fmt.Sprintf(`fill="%s" fill-opacity="0.55" stroke="none"`, clearanceColor((p.clr+q.clr)/2)))
	}
	stroke := func(get func(p pt) float64, col string) {
		d := ""
		for i, p := range pts {
			cmd := "L"
			if i == 0 {
				cmd = "M"
			}
			d += fmt.Sprintf("%s %.2f %.2f ", cmd, mapX(p.ang), mapY(get(p)))
		}
		s.path(d, fmt.Sprintf(`fill="none" stroke="%s" stroke-width="2"`, col))
	}
	stroke(func(p pt) float64 { return DisplayRadius(shaftNominalR, p.sd, scale) }, "#1d4ed8")
	stroke(func(p pt) float64 { return DisplayRadius(boreNominalR, p.bd, scale) }, "#6d28d9")
	for _, p := range pts {
		if math.Abs(math.Mod(p.ang+half, 10)) > 0.13 {
			continue
		}
		x := mapX(p.ang)
		yb := mapY(DisplayRadius(boreNominalR, p.bd, scale))
		cls := "ok"
		if p.clr < 0 {
			cls = "warn"
		}
		s.text(x, yb-8, cls, "middle", fmt.Sprintf("%+.4f", p.clr))
		s.line(x, yb-4, x, yb+2, `stroke="#64748b" stroke-width="0.6"`)
	}
	s.line(x0, y0, x1, y0, `stroke="#94a3b8" stroke-width="1"`)
	for d := -half; d <= half; d += 10 {
		x := mapX(d)
		s.line(x, y0, x, y0+5, `stroke="#94a3b8" stroke-width="1"`)
		s.text(x, y0+20, "s", "middle", fmt.Sprintf("%.0f°", math.Mod(center+d+360, 360)))
	}
	s.text(x0, y0+44, "s", "start", "蓝线=轴表面 ｜ 紫线=孔表面 ｜ 紫底=超差区 ｜ 虚线=公差限 ｜ 带色=真实间隙（红=干涉）")
	s.text(x0, y0+66, "v", "start",
		fmt.Sprintf("该区真实间隙 [%.4f, %.4f] mm；放大 ×%.0f 后配合分类不变（见 report.json scaleInvariantFit）",
			a.MinClearanceMM, a.MaxClearanceMM, scale))
	return s.String()
}
