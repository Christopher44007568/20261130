package main

import "fmt"

func (r *renderer) sceneCard() {
	d := r.doc
	d.roundedRect(32, 132, 1120, 836, 18,
		"fill", "url(#panel)", "stroke", "#1d3047", "stroke-width", "1.2")
	d.text(56, 166, 18, "#eef4fb", "700", "start", "Reachability map")
	d.text(56, 185, 11, "#71869c", "400", "start",
		"Live planar geometry, collision-free envelope and motion-safe target planning")
	r.sceneBadge(862, 151, "#38bdf8", "SAFE ENVELOPE")
	r.sceneBadge(1004, 151, "#fb7185", "2 DANGER ZONES")

	d.rect(64, 220, 1040, 640, "fill", "#050c16")
	d.rect(64, 220, 1040, 640, "fill", "url(#gridMinor)")
	d.rect(64, 220, 1040, 640, "fill", "url(#gridMajor)")
	r.plotGrid()
	r.axes()

	d.raw(`<g clip-path="url(#plotClip)">` + "\n")
	r.rangeRings()
	r.envelope()
	r.dangerZones()
	r.fence()
	r.plannedMotion()
	r.robot()
	r.targets()
	r.sceneLabels()
	d.raw("</g>\n")
	d.rect(64, 220, 1040, 640, "fill", "none", "stroke", "#28405a", "stroke-width", "1")
	r.legend()
}

func (r *renderer) plotGrid() {
	d, v := r.doc, r.view
	d.raw(`<g opacity=".62">` + "\n")
	for x := 0.0; x <= r.scene.World.Max.X; x += 10 {
		p := v.point(Point{x, r.scene.World.Min.Y})
		major := int(x)%40 == 0
		width := 0.65
		if major {
			width = 1
		}
		d.line(p.X, 220, p.X, 860, "stroke", "#24415b", "stroke-width", num(width))
	}
	for y := 0.0; y <= r.scene.World.Max.Y; y += 10 {
		p := v.point(Point{r.scene.World.Min.X, y})
		major := int(y)%40 == 0
		width := 0.65
		if major {
			width = 1
		}
		d.line(64, p.Y, 1104, p.Y, "stroke", "#24415b", "stroke-width", num(width))
	}
	d.raw("</g>\n")
}

func (r *renderer) sceneBadge(x, y float64, color, label string) {
	r.doc.roundedRect(x, y, 132, 24, 12,
		"fill", color, "fill-opacity", ".07", "stroke", color, "stroke-opacity", ".26")
	r.doc.circle(x+13, y+12, 3, "fill", color)
	r.doc.text(x+22, y+15.5, 9, color, "700", "start", label, "letter-spacing", ".65")
}

func (r *renderer) axes() {
	d, v := r.doc, r.view
	for x := 0.0; x <= 240; x += 40 {
		p := v.point(Point{x, 0})
		d.line(p.X, 220, p.X, 230, "stroke", "#3e5b76", "stroke-width", "1")
		d.text(p.X, 842, 10, "#71869b", "600", "middle", fmt.Sprintf("%.0f", x))
	}
	for y := 40.0; y <= 160; y += 40 {
		p := v.point(Point{0, y})
		d.line(64, p.Y, 74, p.Y, "stroke", "#3e5b76", "stroke-width", "1")
		d.text(78, p.Y+3, 10, "#71869b", "600", "start", fmt.Sprintf("%.0f", y))
	}
	d.text(1084, 838, 10, "#71869b", "700", "end", "X / cm", "letter-spacing", "1")
	d.text(78, 234, 10, "#71869b", "700", "start", "Y / cm", "letter-spacing", "1")
}

func (r *renderer) rangeRings() {
	d, v := r.doc, r.view
	base := v.point(r.scene.Base)
	for _, radius := range []float64{36, 66, 84} {
		rp := v.scale(radius)
		opacity := ".24"
		dash := "3 7"
		if radius == 84 {
			opacity = ".36"
			dash = "7 7"
		}
		d.circle(base.X, base.Y, rp, "fill", "none", "stroke", "#5c7892",
			"stroke-width", "1", "stroke-dasharray", dash, "opacity", opacity)
		if radius != 36 {
			d.text(base.X+rp-8, base.Y+4, 9, "#68829a", "600", "end",
				fmt.Sprintf("%.0f cm", radius), "opacity", ".72")
		}
	}
	d.line(base.X-9, base.Y, base.X+9, base.Y, "stroke", "#66809a", "stroke-width", ".8", "opacity", ".6")
	d.line(base.X, base.Y-9, base.X, base.Y+9, "stroke", "#66809a", "stroke-width", ".8", "opacity", ".6")
}

func (r *renderer) envelope() {
	d, v := r.doc, r.view
	env := r.report.Envelope
	if len(env.RawHull) >= 3 {
		d.polygon(v.points(env.RawHull),
			"fill", "none", "stroke", "#64748b", "stroke-width", "1",
			"stroke-dasharray", "7 6", "stroke-opacity", ".36")
	}
	if len(env.Hull) >= 3 {
		d.polygon(v.points(env.Hull),
			"fill", "url(#envelopeWash)", "stroke", "#38bdf8",
			"stroke-width", "2", "stroke-opacity", ".92",
			"filter", "url(#softGlow)")
	}
	if len(env.SafePoints) == 0 {
		return
	}
	stride := len(env.SafePoints)/4300 + 1
	d.raw(`<g fill="#7dd3fc" opacity=".27">` + "\n")
	for i := 0; i < len(env.SafePoints); i += stride {
		p := v.point(env.SafePoints[i])
		d.add(`<circle cx="%s" cy="%s" r="1.05"/>`+"\n", num(p.X), num(p.Y))
	}
	d.raw("</g>\n")
}

func (r *renderer) dangerZones() {
	d, v := r.doc, r.view
	for index, obstacle := range r.scene.Obstacles {
		clipID := fmt.Sprintf("dangerClip%d", index)
		switch obstacle.Kind {
		case ObstacleCircle:
			c := v.point(obstacle.Center)
			hazardR := v.scale(obstacle.HazardRadius)
			bodyR := v.scale(obstacle.Radius)
			d.raw(fmt.Sprintf(
				`<defs><clipPath id="%s"><circle cx="%s" cy="%s" r="%s"/></clipPath></defs>`+"\n",
				clipID, num(c.X), num(c.Y), num(hazardR)))
			d.circle(c.X, c.Y, hazardR, "fill", "#74171f", "fill-opacity", ".52")
			d.raw(fmt.Sprintf(`<g clip-path="url(#%s)">`+"\n", clipID))
			for offset := -2 * hazardR; offset <= 2*hazardR; offset += 11 {
				d.line(c.X-hazardR, c.Y+offset, c.X+hazardR, c.Y+offset-2*hazardR,
					"stroke", "#fb7185", "stroke-width", "1.5", "opacity", ".43")
			}
			d.raw("</g>\n")
			d.circle(c.X, c.Y, hazardR, "fill", "none",
				"stroke", "#fb7185", "stroke-width", "1.5",
				"stroke-dasharray", "5 4", "stroke-opacity", ".95")
			d.circle(c.X, c.Y, bodyR, "fill", "#111c2b", "stroke", "#b4535d",
				"stroke-width", "1.4")
			d.circle(c.X, c.Y, bodyR*0.48, "fill", "none", "stroke", "#cbd5e1",
				"stroke-width", "1", "opacity", ".5")
			d.line(c.X-bodyR*0.22, c.Y, c.X+bodyR*0.22, c.Y,
				"stroke", "#cbd5e1", "stroke-width", "1.2", "opacity", ".72")
		case ObstacleRectangle:
			min := v.point(obstacle.HazardBounds.Min)
			max := v.point(obstacle.HazardBounds.Max)
			height := max.Y - min.Y
			d.raw(fmt.Sprintf(
				`<defs><clipPath id="%s"><rect x="%s" y="%s" width="%s" height="%s"/></clipPath></defs>`+"\n",
				clipID, num(min.X), num(min.Y), num(max.X-min.X), num(max.Y-min.Y)))
			d.rect(min.X, min.Y, max.X-min.X, max.Y-min.Y,
				"fill", "#74171f", "fill-opacity", ".52")
			d.raw(fmt.Sprintf(`<g clip-path="url(#%s)">`+"\n", clipID))
			for offset := -height; offset <= height; offset += 11 {
				d.line(min.X, min.Y+offset, max.X, min.Y+offset-(max.X-min.X),
					"stroke", "#fb7185", "stroke-width", "1.5", "opacity", ".43")
			}
			d.raw("</g>\n")
			d.rect(min.X, min.Y, max.X-min.X, max.Y-min.Y,
				"fill", "none", "stroke", "#fb7185", "stroke-width", "1.5",
				"stroke-dasharray", "5 4")
			bodyMin := v.point(obstacle.Bounds.Min)
			bodyMax := v.point(obstacle.Bounds.Max)
			d.roundedRect(bodyMin.X, bodyMin.Y, bodyMax.X-bodyMin.X, bodyMax.Y-bodyMin.Y, 2,
				"fill", "#111c2b", "stroke", "#b4535d", "stroke-width", "1.3")
			d.line(bodyMin.X+8, bodyMin.Y+10, bodyMax.X-8, bodyMin.Y+10,
				"stroke", "#64748b", "stroke-width", "1", "opacity", ".45")
		}
	}
}

func (r *renderer) fence() {
	d, v := r.doc, r.view
	min := v.point(r.scene.Fence.Min)
	max := v.point(r.scene.Fence.Max)
	w, h := max.X-min.X, max.Y-min.Y
	d.roundedRect(min.X, min.Y, w, h, 5, "fill", "none", "stroke", "#ef4444",
		"stroke-width", "13", "stroke-opacity", ".08")
	d.roundedRect(min.X, min.Y, w, h, 5, "fill", "none", "stroke", "#fbbf24",
		"stroke-width", "2.4", "filter", "url(#tinyGlow)")
	safe := r.scene.SafeFenceBounds()
	smin := v.point(safe.Min)
	smax := v.point(safe.Max)
	d.roundedRect(smin.X, smin.Y, smax.X-smin.X, smax.Y-smin.Y, 3,
		"fill", "none", "stroke", "#fbbf24", "stroke-width", "1",
		"stroke-dasharray", "3 7", "stroke-opacity", ".42")
	for _, p := range []Point{
		{min.X, min.Y}, {max.X, min.Y}, {min.X, max.Y}, {max.X, max.Y},
	} {
		d.roundedRect(p.X-5, p.Y-5, 10, 10, 2, "fill", "#fbbf24")
		d.circle(p.X, p.Y, 2, "fill", "#3b2a08")
	}
	d.text(min.X+18, min.Y+19, 10, "#fbbf24", "700", "start",
		"SAFETY FENCE  ·  2.8 CM CLEARANCE", "letter-spacing", "1.1")
}

func (r *renderer) plannedMotion() {
	if len(r.report.Targets) == 0 || !r.report.Targets[0].Reachable {
		return
	}
	plan := r.report.Targets[0]
	d, v := r.doc, r.view
	from := v.point(r.report.CurrentEnd)
	to := v.point(plan.Position)
	d.line(from.X, from.Y, to.X, to.Y,
		"stroke", "#4ade80", "stroke-width", "2", "stroke-dasharray", "4 6",
		"stroke-linecap", "round", "opacity", ".9")
	if len(plan.PlannedPoseDeg) == len(r.scene.LinkLengths) {
		joints := ForwardKinematics(r.scene.Base, r.scene.LinkLengths, plan.PlannedPoseDeg)
		d.raw(`<g opacity=".42">` + "\n")
		for i := 0; i+1 < len(joints); i++ {
			a, b := v.point(joints[i]), v.point(joints[i+1])
			d.line(a.X, a.Y, b.X, b.Y, "stroke", "#4ade80", "stroke-width", "2.2",
				"stroke-dasharray", "4 5", "stroke-linecap", "round")
		}
		d.raw("</g>\n")
	}
}

func (r *renderer) robot() {
	d, v := r.doc, r.view
	joints := r.report.CurrentJoints
	if len(joints) < 2 {
		return
	}
	colors := []string{"#fb923c", "#facc15", "#22d3ee"}
	for i := 0; i+1 < len(joints); i++ {
		a, b := v.point(joints[i]), v.point(joints[i+1])
		d.line(a.X, a.Y, b.X, b.Y, "stroke", colors[i%len(colors)],
			"stroke-width", "24", "stroke-linecap", "round", "opacity", ".14")
		d.line(a.X, a.Y, b.X, b.Y, "stroke", "#02060c", "stroke-width", "18",
			"stroke-linecap", "round")
		d.line(a.X, a.Y, b.X, b.Y, "stroke", colors[i%len(colors)], "stroke-width", "12",
			"stroke-linecap", "round")
		d.line(a.X, a.Y, b.X, b.Y, "stroke", "#f8fafc", "stroke-width", "1.8",
			"stroke-linecap", "round", "opacity", ".5")
	}
	base := v.point(joints[0])
	d.circle(base.X, base.Y, 21, "fill", "#08111d", "stroke", "#dbeafe", "stroke-width", "2.2")
	d.circle(base.X, base.Y, 12, "fill", "#17263a", "stroke", "#7dd3fc", "stroke-width", "2")
	d.circle(base.X, base.Y, 4, "fill", "#f8fafc")
	for i := 1; i+1 < len(joints); i++ {
		p := v.point(joints[i])
		d.circle(p.X, p.Y, 11, "fill", "#08111d", "stroke", "#e2e8f0", "stroke-width", "2")
		d.circle(p.X, p.Y, 4.5, "fill", colors[(i-1)%len(colors)])
	}
	end := v.point(joints[len(joints)-1])
	d.circle(end.X, end.Y, 13, "fill", "#08111d", "stroke", "#f8fafc", "stroke-width", "2")
	d.circle(end.X, end.Y, 7, "fill", "none", "stroke", "#f8fafc",
		"stroke-width", "1", "stroke-dasharray", "2 2")
	d.circle(end.X, end.Y, 2.5, "fill", "#f8fafc")
}

func (r *renderer) targets() {
	d, v := r.doc, r.view
	for _, plan := range r.report.Targets {
		p := v.point(plan.Position)
		color := "#fb7185"
		if plan.Reachable {
			color = "#4ade80"
		}
		d.circle(p.X, p.Y, 15, "fill", color, "fill-opacity", ".12",
			"stroke", color, "stroke-width", "1", "stroke-opacity", ".38")
		d.circle(p.X, p.Y, 9, "fill", "#07111b", "stroke", color, "stroke-width", "2.2")
		d.line(p.X-4, p.Y, p.X+4, p.Y, "stroke", color, "stroke-width", "1.4")
		d.line(p.X, p.Y-4, p.X, p.Y+4, "stroke", color, "stroke-width", "1.4")
		if !plan.Reachable {
			d.circle(p.X, p.Y, 20, "fill", "none", "stroke", color,
				"stroke-width", "1.5", "stroke-dasharray", "5 4",
				"filter", "url(#tinyGlow)")
			d.line(p.X+11, p.Y-11, p.X+17, p.Y-17, "stroke", color, "stroke-width", "1")
			d.line(p.X+17, p.Y-11, p.X+11, p.Y-17, "stroke", color, "stroke-width", "1")
		}
	}
}
