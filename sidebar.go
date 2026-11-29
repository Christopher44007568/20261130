package main

import (
	"fmt"
	"image/color"
	"math"
	"sort"
)

func drawSidebar(c *Canvas, r *Report) {
	c.Text(float64(sideX+22), 168, "COVERAGE METRICS", 2, colInk)
	c.Text(float64(sideX+22), 190, fmt.Sprintf("THRESHOLD >= %.2f / FLOOR AREA", r.Threshold), 1, colMuted)

	drawMetricCard(c, float64(sideX+18), 210, 147, 96, "COVERED", fmt.Sprintf("%.1f%%", r.Stats.CoveredPct), colAccent)
	drawMetricCard(c, float64(sideX+177), 210, 147, 96, "BLIND", fmt.Sprintf("%.1f%%", r.Stats.BlindPct), colDanger)
	drawStatsStrip(c, float64(sideX+18), 318, 306, 82, r)

	sectionY := 426.0
	c.Text(float64(sideX+22), sectionY, "SENSOR CONTRIBUTION", 2, colInk)

	if r.Mode == ViewSingle {
		drawSingleSensorSummary(c, r, 460)
		drawFrustumProfile(c, r, float64(sideX+18), 524, 306, 340)
		return
	}
	drawSensorRows(c, r, 458, 40)
	drawModelNotes(c, r, float64(sideX+18), 672, 306, 192)
}

func drawMetricCard(c *Canvas, x, y, w, h float64, label, value string, accent color.NRGBA) {
	c.RoundedRect(x, y, w, h, 12, colPanel2)
	c.StrokeRoundedRect(x, y, w, h, 12, 1, color.NRGBA{R: 99, G: 132, B: 138, A: 44})
	c.FillRect(x+13, y+14, 3, 10, accent)
	c.Text(x+22, y+14, label, 1, colMuted)
	c.Text(x+14, y+40, value, 3, accent)
	c.Line(x+14, y+h-16, x+w-14, y+h-16, 1, withAlpha(accent, 38))
}

func drawStatsStrip(c *Canvas, x, y, w, h float64, r *Report) {
	c.RoundedRect(x, y, w, h, 12, colPanel2)
	c.StrokeRoundedRect(x, y, w, h, 12, 1, color.NRGBA{R: 99, G: 132, B: 138, A: 40})
	overlap := 0.0
	if r.Stats.TargetArea > 0 {
		overlap = r.Stats.RedundantArea / r.Stats.TargetArea
	}
	wallLoss := 0.0
	if r.Stats.TargetArea > 0 {
		wallLoss = r.Stats.BlockedArea / r.Stats.TargetArea
	}
	items := []struct {
		label string
		value string
		bar   float64
		col   color.NRGBA
	}{
		{"MEAN Q", fmt.Sprintf("%.2f", r.Stats.MeanQuality), r.Stats.MeanQuality, qualityInk(r.Stats.MeanQuality)},
		{"OVERLAP", fmt.Sprintf("%.1f%%", overlap*100), overlap, colAccent2},
		{"WALL LOSS", fmt.Sprintf("%.1f%%", wallLoss*100), wallLoss, colWarn},
	}
	colW := w / 3
	for i, item := range items {
		ix := x + float64(i)*colW + 12
		c.Text(ix, y+13, item.label, 1, colFaint)
		c.Text(ix, y+28, item.value, 2, item.col)
		drawBar(c, ix, y+58, colW-24, 4, item.bar, item.col)
		if i > 0 {
			c.Line(x+float64(i)*colW, y+14, x+float64(i)*colW, y+h-14, 1,
				color.NRGBA{R: 100, G: 130, B: 136, A: 28})
		}
	}
}

func drawSingleSensorSummary(c *Canvas, r *Report, y float64) {
	if len(r.Sensors) == 0 || len(r.Stats.Sensors) == 0 {
		return
	}
	s := r.Sensors[0]
	st := r.Stats.Sensors[0]
	col := SensorColor(r.Active)
	c.FillRect(float64(sideX+22), y, 3, 42, col)
	c.Text(float64(sideX+34), y+1, s.Name, 2, col)
	c.Text(float64(sideX+34), y+24, sensorSummary(s), 1, colMuted)
	c.TextRight(float64(sideX+sideW-22), y+1, fmt.Sprintf("%.1f M2", st.CoveredArea), 2, colInk)
	c.TextRight(float64(sideX+sideW-22), y+25, fmt.Sprintf("%.1f M2 WALL LOSS", st.BlockedArea), 1, colWarn)
}

func drawSensorRows(c *Canvas, r *Report, y, step float64) {
	for i, st := range r.Stats.Sensors {
		colIndex := i
		for _, sensor := range r.Sensors {
			if sensor.Name == st.Name {
				colIndex = sensorIndexInScene(r.Scene, sensor.Name)
				break
			}
		}
		col := SensorColor(colIndex)
		focus := colIndex == r.Active
		rowY := y + float64(i)*step
		if focus {
			c.RoundedRect(float64(sideX+16), rowY-6, 310, step-4, 7, rgba("#13282d", 220))
			c.FillRect(float64(sideX+17), rowY-6, 2, step-4, col)
		}
		c.Text(float64(sideX+26), rowY, st.Name, 1, col)
		pct := 0.0
		if r.Stats.TargetArea > 0 {
			pct = st.CoveredArea / r.Stats.TargetArea
		}
		drawBar(c, float64(sideX+47), rowY+1, 128, 5, pct, col)
		c.TextRight(float64(sideX+sideW-22), rowY, fmt.Sprintf("%.0f%%", pct*100), 1, colInk)
		c.Text(float64(sideX+47), rowY+13, fmt.Sprintf("%.1fM2 VISIBLE", st.CoveredArea), 1, colFaint)
		c.TextRight(float64(sideX+sideW-22), rowY+13,
			fmt.Sprintf("%.1fM2 CLIPPED", st.BlockedArea), 1, colFaint)
	}
}

func drawModelNotes(c *Canvas, r *Report, x, y, w, h float64) {
	c.RoundedRect(x, y, w, h, 12, colPanel2)
	c.StrokeRoundedRect(x, y, w, h, 12, 1, color.NRGBA{R: 99, G: 132, B: 138, A: 40})
	c.Text(x+14, y+15, "FIELD LOGIC", 1, colMuted)
	lines := []string{
		"HEAT = MAX QUALITY PER CELL",
		"WALLS CLIP RAYS BELOW TOP",
		"RANGE + OFF-AXIS + INCIDENCE",
		"WHITE CONTOUR = 2+ SENSORS",
	}
	if r.Mode == ViewBlind {
		lines = []string{
			fmt.Sprintf("REQ THRESHOLD = %.2f", r.Threshold),
			"HATCH = UNRESOLVED FLOOR",
			"WALLS STILL BLOCK COVERAGE",
			"ORIENTATION CHANGES FIELD",
		}
	}
	for i, line := range lines {
		ly := y + 43 + float64(i)*25
		c.FillCircle(x+16, ly+4, 2, withAlpha(colAccent, 150))
		c.Text(x+26, ly, line, 1, colMuted)
	}
	c.Line(x+14, y+h-42, x+w-14, y+h-42, 1, color.NRGBA{R: 100, G: 130, B: 136, A: 30})
	c.Text(x+14, y+h-29, "UNCOVERED FLOOR", 1, colFaint)
	c.TextRight(x+w-14, y+h-29, fmt.Sprintf("%.1f M2", r.Stats.BlindArea), 1, colDanger)
}

type wallProjection struct {
	Distance float64
	Wall     Wall
}

func drawFrustumProfile(c *Canvas, r *Report, x, y, w, h float64) {
	c.RoundedRect(x, y, w, h, 12, colPanel2)
	c.StrokeRoundedRect(x, y, w, h, 12, 1, color.NRGBA{R: 99, G: 132, B: 138, A: 42})
	c.Text(x+14, y+15, "FRUSTUM / SECTION", 1, colInk)
	c.TextRight(x+w-14, y+17, "ALONG AIM", 1, colFaint)
	if len(r.Sensors) == 0 {
		return
	}
	s := r.Sensors[0]
	c.Text(x+14, y+34, fmt.Sprintf("H %.2fM  /  %.0f DEG  /  R %.1fM", s.Pos.Z, s.Pitch, s.Range), 1, colMuted)

	chartX := x + 18
	chartY := y + 54
	chartW := w - 36
	chartH := h - 88
	maxDist := math.Max(s.Range, 1)
	maxHeight := math.Max(3.4, s.Pos.Z+0.6)

	drawProfileScene(c, r, s, chartX, chartY, chartW, chartH, maxDist, maxHeight)
	c.Text(chartX, chartY+chartH+12, "0", 1, colFaint)
	c.TextRight(chartX+chartW, chartY+chartH+12, fmt.Sprintf("%.1fM", maxDist), 1, colFaint)
	c.Text(chartX+2, chartY-1, fmt.Sprintf("%.1fM", maxHeight), 1, colFaint)
}

func drawProfileScene(c *Canvas, r *Report, s Sensor, x, y, w, h, maxDist, maxHeight float64) {
	groundY := y + h
	toP := func(dist, height float64) Vec2 {
		return Vec2{x + dist/maxDist*w, groundY - height/maxHeight*h}
	}
	c.FillRect(x, y, w, h, rgba("#071418", 210))
	c.Line(x, groundY, x+w, groundY, 2, colWallEdge)
	c.Line(x, y, x, groundY, 1, rgba("#6c8d93", 75))

	hits := rayWalls(Vec2{s.Pos.X, s.Pos.Y}, math.Cos(s.Yaw*degToRad), math.Sin(s.Yaw*degToRad), 14, r.Scene.Walls)
	sort.Slice(hits, func(i, j int) bool { return hits[i].Distance < hits[j].Distance })
	for _, hit := range hits {
		if hit.Distance > maxDist*1.15 {
			continue
		}
		p := toP(hit.Distance, hit.Wall.Height)
		bottom := toP(hit.Distance, 0)
		if bottom.X < x-5 || bottom.X > x+w+5 {
			continue
		}
		c.FillRect(p.X-4, p.Y, 8, bottom.Y-p.Y, colWall)
		c.Line(p.X, p.Y, p.X, bottom.Y, 1, colWallEdge)
		c.Text(p.X+6, p.Y-9, fmt.Sprintf("%.1fM", hit.Wall.Height), 1, colFaint)
	}

	dirH := Vec2{math.Cos(s.Yaw * degToRad), math.Sin(s.Yaw * degToRad)}
	var endpoints []Vec2
	for i := 0; i <= 26; i++ {
		angle := s.Pitch - s.VFOV*0.5 + s.VFOV*float64(i)/26
		if angle <= 2 || angle >= 89 {
			continue
		}
		dist := s.Pos.Z / math.Tan(angle*degToRad)
		if dist > s.Range {
			continue
		}
		floorPoint := Vec3{s.Pos.X + dirH.X*dist, s.Pos.Y + dirH.Y*dist, 0}
		end := toP(dist, 0)
		col := withAlpha(HeatColor(0.36+0.35*(1-math.Abs(angle-s.Pitch)/(s.VFOV*0.5))), 75)
		if _, hit, blocked := FirstWallHit(s.Pos, floorPoint, r.Scene.Walls); blocked {
			end = toP(hit.T*dist, hit.Height)
			col = rgba("#ffb15e", 105)
		}
		endpoints = append(endpoints, end)
		start := toP(0, s.Pos.Z)
		c.Line(start.X, start.Y, end.X, end.Y, 1, col)
	}
	if len(endpoints) > 1 {
		poly := append([]Vec2{toP(0, s.Pos.Z)}, endpoints...)
		c.FillPolygon(poly, rgba("#59e0c7", 10))
	}

	centerDist := s.Pos.Z / math.Tan(s.Pitch*degToRad)
	if centerDist <= s.Range {
		center := toP(centerDist, 0)
		pivot := toP(0, s.Pos.Z)
		c.DashedLine(pivot.X, pivot.Y, center.X, center.Y, 1, 4, 5, withAlpha(colAccent, 110))
		c.Circle(center.X, center.Y, 4, 1, colAccent)
	}
	pivot := toP(0, s.Pos.Z)
	c.FillCircle(pivot.X, pivot.Y, 5, SensorColor(r.Active))
	c.Circle(pivot.X, pivot.Y, 8, 1, withAlpha(SensorColor(r.Active), 100))
}

func rayWalls(origin Vec2, dx, dy, maxDist float64, walls []Wall) []wallProjection {
	dir := Vec2{dx, dy}.Normalize()
	end := origin.Add(dir.Scale(maxDist))
	var out []wallProjection
	for _, wall := range walls {
		t, _, ok := SegmentSegment(origin, end, wall.A, wall.B)
		if !ok || t <= 1e-5 {
			continue
		}
		out = append(out, wallProjection{Distance: t * maxDist, Wall: wall})
	}
	return out
}
