package main

import "fmt"

func (r *renderer) sceneLabels() {
	d, v := r.doc, r.view
	for _, obstacle := range r.scene.Obstacles {
		switch obstacle.Kind {
		case ObstacleCircle:
			c := v.point(obstacle.Center)
			x := c.X + v.scale(obstacle.HazardRadius) + 16
			y := c.Y - 34
			d.line(c.X+v.scale(obstacle.HazardRadius)*0.72, c.Y-28, x-8, y+4,
				"stroke", "#fb7185", "stroke-width", "1", "opacity", ".58")
			d.text(x, y, 10, "#fda4af", "700", "start", "PRESS COLUMN",
				"letter-spacing", ".8", "paint-order", "stroke",
				"stroke", "#050c16", "stroke-width", "4")
			d.text(x, y+15, 9.5, "#a98b96", "500", "start",
				fmt.Sprintf("keep-out r %.1f cm", obstacle.HazardRadius))
		case ObstacleRectangle:
			hazard := v.point(obstacle.HazardBounds.Min)
			x := hazard.X - 18
			y := hazard.Y + 25
			d.line(hazard.X-7, hazard.Y+16, x+8, y-4,
				"stroke", "#fb7185", "stroke-width", "1", "opacity", ".58")
			d.text(x, y, 10, "#fda4af", "700", "end", "TOOL CABINET",
				"letter-spacing", ".8", "paint-order", "stroke",
				"stroke", "#050c16", "stroke-width", "4")
			d.text(x, y+15, 9.5, "#a98b96", "500", "end", "keep-out hazard field")
		}
	}
	r.envelopeLabel()
	r.targetLabels()
	r.robotLabel()
}

func (r *renderer) envelopeLabel() {
	d, v := r.doc, r.view
	base := v.point(r.scene.Base)
	d.text(base.X+18, base.Y-286, 10, "#7dd3fc", "700", "middle",
		"COLLISION-SAFE ENVELOPE", "letter-spacing", "1.3", "paint-order", "stroke",
		"stroke", "#050c16", "stroke-width", "4")
}

func (r *renderer) targetLabels() {
	d, v := r.doc, r.view
	if len(r.report.Targets) == 0 {
		return
	}
	for i, plan := range r.report.Targets {
		p := v.point(plan.Position)
		color := "#fb7185"
		status := "UNREACHABLE"
		if plan.Reachable {
			color = "#4ade80"
			status = "REACHABLE"
		}
		title := fmt.Sprintf("%s · %s", upper(plan.Name), status)
		if i == 0 {
			d.line(p.X, p.Y+21, p.X, p.Y+49, "stroke", color, "stroke-width", "1", "opacity", ".55")
			d.text(p.X, p.Y+67, 12, color, "750", "middle", title, "letter-spacing", ".7",
				"paint-order", "stroke", "stroke", "#050c16", "stroke-width", "4")
			detail := fmt.Sprintf("IK %.2f cm  ·  %d sweep poses  ·  %.1f°",
				plan.IKError, plan.MotionSteps, plan.SweepDeg)
			d.text(p.X, p.Y+83, 10, "#91a4ba", "500", "middle", detail)
		} else {
			d.line(p.X, p.Y-22, p.X, p.Y-48, "stroke", color, "stroke-width", "1", "opacity", ".55")
			d.text(p.X, p.Y-64, 12, color, "750", "middle", title, "letter-spacing", ".7",
				"paint-order", "stroke", "stroke", "#050c16", "stroke-width", "4")
			detail := fmt.Sprintf("outside envelope by %.1f cm", plan.EnvelopeDistance)
			d.text(p.X, p.Y-48, 10, "#91a4ba", "500", "middle", detail)
		}
	}
}

func (r *renderer) robotLabel() {
	d, v := r.doc, r.view
	if len(r.report.CurrentJoints) == 0 {
		return
	}
	p := v.point(r.report.CurrentJoints[len(r.report.CurrentJoints)-1])
	x, y := p.X+18, p.Y-26
	d.line(p.X+8, p.Y-8, x-7, y+4, "stroke", "#e2e8f0", "stroke-width", "1", "opacity", ".45")
	d.text(x, y, 10, "#f8fafc", "700", "start", "CURRENT POSE",
		"letter-spacing", "1", "paint-order", "stroke",
		"stroke", "#050c16", "stroke-width", "4")
	d.text(x, y+15, 9.5, "#91a4ba", "500", "start",
		fmt.Sprintf("%.0f° / %.0f° / %.0f°",
			r.report.CurrentPoseDeg[0], r.report.CurrentPoseDeg[1], r.report.CurrentPoseDeg[2]))
}

func upper(s string) string {
	out := []rune(s)
	for i := range out {
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] -= 'a' - 'A'
		}
	}
	return string(out)
}

func (r *renderer) legend() {
	d := r.doc
	d.line(56, 868, 1128, 868, "stroke", "#1c2c41", "stroke-width", "1")
	d.text(56, 891, 9, "#60758a", "700", "start", "MAP KEY", "letter-spacing", "1.5")
	r.legendItem(56, 915, "line", "#38bdf8", "safe envelope")
	r.legendItem(236, 915, "dots", "#7dd3fc", "collision-free samples")
	r.legendItem(454, 915, "hatch", "#fb7185", "danger zone")
	r.legendItem(612, 915, "line", "#fbbf24", "safety fence")
	r.legendItem(56, 941, "line", "#fb923c", "current pose")
	r.legendItem(220, 941, "dash", "#4ade80", "planned motion")
	r.legendItem(384, 941, "ring", "#4ade80", "reachable target")
	r.legendItem(572, 941, "ring", "#fb7185", "unreachable target")
	d.line(920, 916, 1080, 916, "stroke", "#cbd5e1", "stroke-width", "1")
	d.line(920, 910, 920, 922, "stroke", "#cbd5e1", "stroke-width", "1")
	d.line(1080, 910, 1080, 922, "stroke", "#cbd5e1", "stroke-width", "1")
	d.text(1000, 906, 9, "#91a4ba", "600", "middle", "40 cm")
	d.text(56, 958, 8.5, "#4e6277", "500", "start",
		"PURE GO GEOMETRY  ·  DETERMINISTIC HALTON SAMPLING  ·  NO GRAPHICS SDK")
}

func (r *renderer) legendItem(x, y float64, kind, color, label string) {
	d := r.doc
	switch kind {
	case "line":
		d.line(x, y-4, x+24, y-4, "stroke", color, "stroke-width", "2")
	case "dash":
		d.line(x, y-4, x+24, y-4, "stroke", color, "stroke-width", "2", "stroke-dasharray", "4 3")
	case "dots":
		for i := 0; i < 4; i++ {
			d.circle(x+4+float64(i)*6, y-4-float64(i%2)*3, 1.25, "fill", color)
		}
	case "hatch":
		d.roundedRect(x, y-11, 24, 13, 1, "fill", color, "fill-opacity", ".2", "stroke", color,
			"stroke-width", ".8", "stroke-dasharray", "2 2")
		d.line(x+4, y-1, x+12, y-9, "stroke", color, "stroke-width", "1", "opacity", ".7")
		d.line(x+10, y-1, x+18, y-9, "stroke", color, "stroke-width", "1", "opacity", ".7")
	case "ring":
		d.circle(x+11, y-4, 6, "fill", "none", "stroke", color, "stroke-width", "1.6")
		d.circle(x+11, y-4, 1.5, "fill", color)
	}
	d.text(x+34, y-1, 10, "#8fa3b8", "500", "start", label)
}
