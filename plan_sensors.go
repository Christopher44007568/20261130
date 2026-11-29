package main

import (
	"fmt"
	"image/color"
	"math"
)

func drawSensorFans(c *Canvas, pm planMap, r *Report) {
	if len(r.Sensors) == 0 {
		return
	}
	for i, sensor := range r.Sensors {
		focus := r.Mode == ViewSingle || sensorIndexInScene(r.Scene, sensor.Name) == r.Active
		if !focus && r.Mode != ViewBlind {
			continue
		}
		pts := sensorFanFootprint(sensor)
		if len(pts) < 3 {
			continue
		}
		screen := make([]Vec2, 0, len(pts))
		for _, p := range pts {
			screen = append(screen, pm.ToScreen(p))
		}
		colIndex := i
		if r.Mode == ViewSingle {
			colIndex = r.Active
		} else {
			colIndex = sensorIndexInScene(r.Scene, sensor.Name)
		}
		col := SensorColor(colIndex)
		alpha := uint8(12)
		if focus {
			alpha = 20
		}
		c.FillPolygon(screen, withAlpha(col, alpha))
		for k := 1; k < len(screen)-1; k += 4 {
			c.Line(screen[k].X, screen[k].Y, screen[k+1].X, screen[k+1].Y, 1, withAlpha(col, 58))
		}
		c.DashedLine(screen[0].X, screen[0].Y, screen[len(screen)-1].X, screen[len(screen)-1].Y,
			1, 5, 6, withAlpha(col, 96))
		c.DashedLine(screen[0].X, screen[0].Y, screen[1].X, screen[1].Y,
			1, 5, 6, withAlpha(col, 96))
	}
}

func sensorFanFootprint(s Sensor) []Vec2 {
	basis := MakeSensorBasis(s.Yaw, s.Pitch)
	points := []Vec2{{s.Pos.X, s.Pos.Y}}
	for i := 0; i <= 36; i++ {
		t := float64(i)/36 - 0.5
		h := t * s.HFOV * degToRad
		dir := basis.Forward.Add(basis.Right.Scale(math.Tan(h)))
		if dir.Z >= -1e-5 {
			continue
		}
		travel := s.Pos.Z / -dir.Z
		p := s.Pos.Add(dir.Scale(travel))
		if p.Sub(s.Pos).Length() > s.Range {
			continue
		}
		points = append(points, Vec2{p.X, p.Y})
	}
	return points
}

func drawSensors(c *Canvas, pm planMap, r *Report) {
	for i, sensor := range r.Sensors {
		colIndex := i
		if r.Mode == ViewSingle {
			colIndex = r.Active
		} else {
			colIndex = sensorIndexInScene(r.Scene, sensor.Name)
		}
		focus := r.Mode == ViewSingle || colIndex == r.Active
		col := SensorColor(colIndex)
		p := pm.ToScreen(Vec2{sensor.Pos.X, sensor.Pos.Y})
		if focus {
			drawAimCross(c, pm, sensor, col)
		}
		drawSensorMarker(c, p, sensor, col, focus)
	}
}

func drawSensorMarker(c *Canvas, p Vec2, s Sensor, col color.NRGBA, focus bool) {
	radius := 11.0
	if focus {
		radius = 14
		c.FillCircle(p.X, p.Y, 28, withAlpha(col, 10))
	}
	c.FillCircle(p.X, p.Y, radius+3, withAlpha(col, 28))
	c.FillCircle(p.X, p.Y, radius, rgb("#071619"))
	c.Circle(p.X, p.Y, radius, 2, col)

	start := -(s.Yaw + s.HFOV*0.5) * degToRad
	end := -(s.Yaw - s.HFOV*0.5) * degToRad
	c.Arc(p.X, p.Y, radius+8, start, end, 1.5, withAlpha(col, 175))

	dir := Vec2{math.Cos(-s.Yaw * degToRad), math.Sin(-s.Yaw * degToRad)}
	head := p.Add(dir.Scale(radius + 11))
	c.Line(p.X, p.Y, head.X, head.Y, 2, col)
	left := head.Add(Vec2{-dir.Y, dir.X}.Scale(4)).Add(dir.Scale(-3))
	right := head.Add(Vec2{dir.Y, -dir.X}.Scale(4)).Add(dir.Scale(-3))
	c.FillPolygon([]Vec2{head, left, right}, col)
	c.FillCircle(p.X, p.Y, 4.2, col)
	c.FillCircle(p.X, p.Y, 1.7, colInk)

	label := s.Name
	lw := float64(TextWidth(label, 1) + 12)
	lx := p.X + radius + 5
	ly := p.Y - 23
	if focus {
		c.RoundedRect(lx, ly, lw, 18, 5, rgba("#061215", 225))
		c.StrokeRoundedRect(lx, ly, lw, 18, 5, 1, withAlpha(col, 115))
		c.Text(lx+6, ly+6, label, 1, col)
	} else {
		c.Text(lx+2, ly+6, label, 1, withAlpha(col, 170))
	}
}

func sensorIndexInScene(scene Scene, name string) int {
	idx := scene.SensorIndex(name)
	if idx < 0 {
		return 0
	}
	return idx
}

func drawAimCross(c *Canvas, pm planMap, s Sensor, col color.NRGBA) {
	center := s.FootprintCenter()
	p := pm.ToScreen(Vec2{center.X, center.Y})
	if p.X < pm.X0 || p.X > pm.X0+pm.W() || p.Y < pm.Y0 || p.Y > pm.Y0+pm.H() {
		return
	}
	source := pm.ToScreen(Vec2{s.Pos.X, s.Pos.Y})
	c.DashedLine(source.X, source.Y, p.X, p.Y, 1, 4, 6, withAlpha(col, 80))
	c.Circle(p.X, p.Y, 7, 1, withAlpha(col, 120))
	c.Line(p.X-10, p.Y, p.X-4, p.Y, 1, withAlpha(col, 120))
	c.Line(p.X+4, p.Y, p.X+10, p.Y, 1, withAlpha(col, 120))
	c.Line(p.X, p.Y-10, p.X, p.Y-4, 1, withAlpha(col, 120))
	c.Line(p.X, p.Y+4, p.X, p.Y+10, 1, withAlpha(col, 120))
	c.Text(p.X+10, p.Y+8, "AIM", 1, withAlpha(col, 120))
}

func sensorSummary(s Sensor) string {
	return fmt.Sprintf("YAW %.0f / PITCH %.0f / %.0fX%.0f", s.Yaw, s.Pitch, s.HFOV, s.VFOV)
}
