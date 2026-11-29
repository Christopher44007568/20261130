package render

import (
	"math"

	"sonarviz/internal/sonar"
)

type Camera struct {
	Yaw   float64
	Pitch float64
}

type Projector struct {
	Camera     Camera
	View       Rect
	Scale      float64
	CenterU    float64
	CenterV    float64
	ScreenCX   float64
	ScreenCY   float64
	boundsZero bool
}

func DefaultCamera() Camera {
	return Camera{
		Yaw:   -38 * math.Pi / 180,
		Pitch: 24 * math.Pi / 180,
	}
}

func NewProjector(points []sonar.Point, track []sonar.Pose, view Rect, camera Camera) Projector {
	p := Projector{
		Camera:   camera,
		View:     view,
		ScreenCX: float64(view.X) + float64(view.W)/2,
		ScreenCY: float64(view.Y) + float64(view.H)/2,
	}
	minU, maxU := math.Inf(1), math.Inf(-1)
	minV, maxV := math.Inf(1), math.Inf(-1)
	include := func(x, y, z float64) {
		u, v, _ := p.cameraPoint(x, y, z)
		minU = math.Min(minU, u)
		maxU = math.Max(maxU, u)
		minV = math.Min(minV, v)
		maxV = math.Max(maxV, v)
	}
	for _, point := range points {
		if !point.Rejected {
			include(point.X, point.Y, point.Z)
		}
	}
	for _, pose := range track {
		include(pose.X, pose.Y, pose.Z)
	}
	if math.IsInf(minU, 1) {
		include(-1, -1, -1)
		include(1, 1, 1)
		p.boundsZero = true
	}
	spanU := math.Max(maxU-minU, 1e-6)
	spanV := math.Max(maxV-minV, 1e-6)
	p.CenterU = (minU + maxU) / 2
	p.CenterV = (minV + maxV) / 2
	p.Scale = math.Min(float64(view.W)/spanU, float64(view.H)/spanV) * 0.84
	return p
}

func (p Projector) cameraPoint(x, y, z float64) (u, v, depth float64) {
	cy, sy := math.Cos(p.Camera.Yaw), math.Sin(p.Camera.Yaw)
	cp, sp := math.Cos(p.Camera.Pitch), math.Sin(p.Camera.Pitch)
	depth = cy*x + sy*y
	u = -sy*x + cy*y
	v = cp*z - sp*depth
	return u, v, depth
}

func (p Projector) Project(x, y, z float64) (screenX, screenY, depth float64) {
	u, v, depth := p.cameraPoint(x, y, z)
	screenX = p.ScreenCX + (u-p.CenterU)*p.Scale
	screenY = p.ScreenCY - (v-p.CenterV)*p.Scale
	return screenX, screenY, depth
}

func (p Projector) DrawTriad(c *Canvas, x, y, length int) {
	axes := []struct {
		name string
		vec  [3]float64
		col  Color
	}{
		{"X", [3]float64{1, 0, 0}, RGB(95, 183, 255)},
		{"Y", [3]float64{0, 1, 0}, RGB(79, 221, 166)},
		{"Z", [3]float64{0, 0, 1}, RGB(255, 195, 93)},
	}
	for _, axis := range axes {
		u, v, _ := p.cameraPoint(axis.vec[0], axis.vec[1], axis.vec[2])
		norm := math.Hypot(u, v)
		if norm < 1e-9 {
			continue
		}
		x1 := x + int(math.Round(u/norm*float64(length)))
		y1 := y - int(math.Round(v/norm*float64(length)))
		c.Line(x, y, x1, y1, axis.col)
		c.Line(x1, y1, x1+sign(x-x1)*4, y1+sign(y-y1)*4, axis.col)
		c.Line(x1, y1, x1-sign(x-x1)*4, y1+sign(y-y1)*4, axis.col)
		c.Text(x1+5, y1-4, axis.name, 1, axis.col)
	}
}

func sign(v int) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
