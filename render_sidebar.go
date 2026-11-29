package main

import "fmt"

func (r *renderer) sidebar() {
	d := r.doc
	d.roundedRect(1168, 132, 400, 836, 18,
		"fill", "url(#panel)", "stroke", "#1d3047", "stroke-width", "1.2")
	r.sidebarHeader(1192, 164, "WORKSPACE STATUS", "LIVE")
	r.statusPanel()
	r.targetsPanel()
	r.safetyPanel()
	r.jointsPanel()
	d.text(1192, 950, 8.5, "#4e6277", "500", "start",
		"DETERMINISTIC FRAME 001  ·  PURE SVG OUTPUT")
}

func (r *renderer) sidebarHeader(x, y float64, title, meta string) {
	d := r.doc
	d.text(x, y, 12, "#dbe7f3", "700", "start", title, "letter-spacing", "1.2")
	if meta != "" {
		d.text(1544, y, 9, "#38bdf8", "700", "end", meta, "letter-spacing", "1")
	}
	d.line(x, y+10, 1544, y+10, "stroke", "#1b2c42", "stroke-width", "1")
}

func (r *renderer) statusPanel() {
	d := r.doc
	env := r.report.Envelope
	d.roundedRect(1192, 188, 352, 124, 12,
		"fill", "#091523", "stroke", "#1d3650", "stroke-width", "1")
	d.circle(1218, 218, 13, "fill", "#4ade80", "fill-opacity", ".1",
		"stroke", "#4ade80", "stroke-width", "1.2")
	d.path("M 1212 218 L 1216 222 L 1224 213",
		"fill", "none", "stroke", "#4ade80", "stroke-width", "2",
		"stroke-linecap", "round", "stroke-linejoin", "round")
	d.text(1240, 216, 13, "#f8fafc", "700", "start", "CURRENT POSE CLEAR")
	d.text(1240, 233, 9.5, "#8297ac", "500", "start",
		"Chain, tool and sweep remain inside the fence")
	d.line(1206, 247, 1530, 247, "stroke", "#1d3147", "stroke-width", "1")
	r.metric(1206, 263, "TARGETS", fmt.Sprintf("%d / %d", r.report.ReachableCount, len(r.report.Targets)))
	r.metric(1310, 263, "SAFE AREA", compact(env.Area)+" cm²")
	r.metric(1448, 263, "SAMPLES", fmt.Sprintf("%d", env.SafeSampleCount))
	d.text(1206, 302, 8.5, "#60758a", "600", "start",
		fmt.Sprintf("%.1f%% safe  ·  %s deterministic poses",
			100*float64(env.SafeSampleCount)/float64(env.SampleCount), comma(env.SampleCount)))
}

func (r *renderer) metric(x, y float64, label, value string) {
	r.doc.text(x, y, 8.5, "#6f849b", "700", "start", label, "letter-spacing", "1")
	r.doc.text(x, y+18, 15, "#f8fafc", "750", "start", value)
}

func (r *renderer) targetsPanel() {
	r.sidebarHeader(1192, 330, "TARGET MATRIX", fmt.Sprintf("%d BLOCKED", r.report.UnreachableCount))
	y := 344.0
	for _, plan := range r.report.Targets {
		color := "#fb7185"
		status := "UNREACHABLE"
		reason := fmt.Sprintf("Outside safe envelope by %.1f cm", plan.EnvelopeDistance)
		detail := "No joint solution intersects the safe field"
		if plan.Reachable {
			color = "#4ade80"
			status = "REACHABLE"
			reason = fmt.Sprintf("IK error %.2f cm  ·  %.1f° sweep", plan.IKError, plan.SweepDeg)
			detail = fmt.Sprintf("%d sampled transitions  ·  clearance %.1f cm",
				plan.MotionSteps, plan.Clearance)
		}
		r.targetCard(1192, y, plan, color, status, reason, detail)
		y += 106
	}
}

func (r *renderer) targetCard(x, y float64, plan TargetPlan, color, status, line1, line2 string) {
	d := r.doc
	d.roundedRect(x, y, 352, 94, 10,
		"fill", "#091523", "stroke", "#1d3249", "stroke-width", "1")
	d.roundedRect(x, y+10, 3, 74, 1.5, "fill", color)
	d.circle(x+22, y+25, 5, "fill", color, "fill-opacity", ".16",
		"stroke", color, "stroke-width", "1.2")
	d.circle(x+22, y+25, 1.5, "fill", color)
	d.text(x+36, y+24, 12, "#eef4fb", "700", "start", upper(plan.Name))
	d.text(x+36, y+40, 9.5, "#7890a6", "500", "start",
		fmt.Sprintf("target  %.1f, %.1f cm", plan.Position.X, plan.Position.Y))
	pillW := 84.0
	d.roundedRect(x+250, y+12, pillW, 20, 10,
		"fill", color, "fill-opacity", ".09", "stroke", color, "stroke-opacity", ".34")
	d.text(x+292, y+26, 8.5, color, "700", "middle", status, "letter-spacing", ".7")
	d.text(x+18, y+61, 9.5, "#a4b4c5", "500", "start", line1)
	d.text(x+18, y+77, 9.5, "#71879c", "500", "start", line2)
}

func (r *renderer) safetyPanel() {
	d := r.doc
	env := r.report.Envelope
	r.sidebarHeader(1192, 572, "COLLISION SAFETY", "SEALED")
	d.roundedRect(1192, 586, 352, 148, 10,
		"fill", "#091523", "stroke", "#1d3249", "stroke-width", "1")
	r.safetyRow(1210, 611, "#4ade80", "FENCE ENVELOPE", "2.8 cm clear")
	r.safetyRow(1210, 635, "#4ade80", "LINK COLLISION RADIUS", "1.6 cm")
	r.safetyRow(1210, 659, "#fb7185", "DANGER ZONES", "2 sealed")
	steps := 0
	if len(r.report.Targets) > 0 {
		steps = r.report.Targets[0].MotionSteps
	}
	r.safetyRow(1210, 683, "#4ade80", "MOTION SWEEP", fmt.Sprintf("%d poses clear", steps))
	d.line(1210, 697, 1526, 697, "stroke", "#1d3147", "stroke-width", "1")
	ratio := float64(env.SafeSampleCount) / float64(env.SampleCount)
	d.roundedRect(1210, 708, 316, 6, 3, "fill", "#14283d")
	d.roundedRect(1210, 708, 316*ratio, 6, 3, "fill", "#38bdf8")
	d.text(1210, 727, 8.5, "#6f849b", "600", "start",
		fmt.Sprintf("SAFE SAMPLE COVERAGE  %.1f%%", ratio*100))
	d.text(1526, 727, 8.5, "#6f849b", "600", "end",
		compact(env.Area)+" cm²")
}

func (r *renderer) safetyRow(x, y float64, color, label, value string) {
	d := r.doc
	d.circle(x+4, y-3, 3, "fill", color)
	d.text(x+15, y, 8.5, "#75899e", "700", "start", label, "letter-spacing", ".7")
	d.text(1526, y, 9, "#d7e2ee", "600", "end", value)
}

func (r *renderer) jointsPanel() {
	d := r.doc
	r.sidebarHeader(1192, 762, "JOINT STATE", "DEGREES")
	d.roundedRect(1192, 776, 352, 116, 10,
		"fill", "#091523", "stroke", "#1d3249", "stroke-width", "1")
	colors := []string{"#fb923c", "#facc15", "#22d3ee"}
	for i := 0; i < 3; i++ {
		x := 1210.0 + float64(i)*108
		d.circle(x+7, 799, 4, "fill", colors[i])
		d.text(x+17, 802, 8.5, "#6f849b", "700", "start", fmt.Sprintf("J%d", i+1))
		d.text(x, 825, 21, "#f8fafc", "750", "start",
			fmt.Sprintf("%.1f°", r.report.CurrentPoseDeg[i]))
		d.line(x, 838, x+88, 838, "stroke", "#1a2b3f", "stroke-width", "1")
	}
	d.text(1210, 858, 8.5, "#6f849b", "700", "start", "END EFFECTOR", "letter-spacing", ".8")
	d.text(1526, 858, 10, "#d7e2ee", "650", "end",
		fmt.Sprintf("X %.1f   Y %.1f cm", r.report.CurrentEnd.X, r.report.CurrentEnd.Y))
	d.text(1210, 877, 8.5, "#6f849b", "700", "start", "BASE FRAME", "letter-spacing", ".8")
	d.text(1526, 877, 10, "#d7e2ee", "650", "end",
		fmt.Sprintf("X %.1f   Y %.1f cm", r.report.Base.X, r.report.Base.Y))
}

func compact(v float64) string {
	if v >= 10000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func comma(v int) string {
	s := fmt.Sprintf("%d", v)
	if len(s) <= 3 {
		return s
	}
	out := make([]byte, 0, len(s)+len(s)/3)
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}
