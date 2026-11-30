package render

import (
	"math"

	"ensglobe/geo"
	"ensglobe/svg"
	"ensglobe/wind"
)

// DrawWind paints a regular grid of tangent-plane barbs. Each barb is a
// short shaft plus triangular head, oriented in the local east/north frame;
// hidden-hemisphere grid cells are culled before projection.
func (s Scene) DrawWind(c *svg.Canvas, step float64) {
	minS, maxS := wind.Bounds()
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	for lat := -75; lat <= 75; lat += int(step) {
		for lon := -180; lon < 180; lon += int(step) {
			p := geo.LatLon{Lat: float64(lat), Lon: float64(lon)}
			if !s.Camera.Visible(p) {
				continue
			}
			v := s.Wind.Evaluate(p)
			speed := v.Speed()
			if speed < 1 {
				continue
			}
			t := geo.Clamp((speed-minS)/(maxS-minS), 0, 1)
			color := svg.Ramp(t)
			s.drawBarb(c, p, v, color)
		}
	}
	c.CloseGroup()
}

func (s Scene) drawBarb(c *svg.Canvas, p geo.LatLon, v wind.Vector, color svg.RGB) {
	lonR := geo.Rad(p.Lon)
	east := geo.Vec3{X: -math.Sin(lonR), Y: math.Cos(lonR), Z: 0}
	north := east.Cross(p.Vec()).Normalized()
	speed := v.Speed()
	dir := east.Scale(v.U / speed).Add(north.Scale(v.V / speed)).Normalized()
	center := p.Vec()
	shaftLen := 0.022 + 0.020*(speed/42)
	tail := center.Add(dir.Scale(-shaftLen)).Normalized()
	tip := center.Add(dir.Scale(shaftLen)).Normalized()
	// Head wings are angled back from the tip along the shaft.
	side := center.Cross(dir).Normalized()
	back := dir.Scale(-1)
	wing := 0.010
	left := tip.Add(back.Scale(wing * 1.4)).Add(side.Scale(wing * 0.8)).Normalized()
	right := tip.Add(back.Scale(wing * 1.4)).Add(side.Scale(-wing * 0.8)).Normalized()

	cam := func(v geo.Vec3) Point { return s.Camera.Project(s.Camera.ToCamera(v)) }
	pa, pb := cam(tail), cam(tip)
	shaft := svg.Fmt(`stroke="%s" stroke-width="1.4" stroke-linecap="round" opacity="0.9"`, color)
	c.Line(pa.X, pa.Y, pb.X, pb.Y, shaft)
	c.Polygon([]svg.Pt{
		{X: pb.X, Y: pb.Y},
		{X: cam(left).X, Y: cam(left).Y},
		{X: cam(right).X, Y: cam(right).Y},
	}, svg.Fmt(`fill="%s" opacity="0.95"`, color))
}
