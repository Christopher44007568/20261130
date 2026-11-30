package main

import (
	"math"

	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/raster"
	"ensglobe/render"
	"ensglobe/svg"
	"ensglobe/wind"
)

type preview struct {
	im     *raster.Image
	scene  render.Scene
	clip   raster.Clip
	circle bool
}

func newPreview(size int, scene render.Scene, circle bool) *preview {
	im := raster.New(size, size)
	st := scene.Style
	im.Fill(raster.Color{R: float64(st.Background.R) / 255, G: float64(st.Background.G) / 255, B: float64(st.Background.B) / 255, A: 1})
	var cl raster.Clip
	if circle {
		cl = raster.DiscClip(scene.Camera.Origin.X, scene.Camera.Origin.Y, scene.Camera.Scale)
		im.Disc(scene.Camera.Origin.X, scene.Camera.Origin.Y, scene.Camera.Scale,
			raster.Color{R: float64(st.Ocean.R) / 255, G: float64(st.Ocean.G) / 255, B: float64(st.Ocean.B) / 255, A: 1},
			raster.Clip{}, false)
	} else {
		cl = raster.RectClip(0, 0, float64(size), float64(size))
	}
	return &preview{im: im, scene: scene, clip: cl, circle: circle}
}

func (p *preview) toPt(v geo.Vec3) raster.Pt {
	q := p.scene.Camera.Project(p.scene.Camera.ToCamera(v))
	return raster.Pt{X: q.X, Y: q.Y}
}

func (p *preview) runs(line []geo.LatLon) [][]raster.Pt {
	path := p.scene.Camera.WorldPath(densify(line, geo.Rad(2)))
	screenRuns := p.scene.Camera.ProjectedPolyline(path)
	out := make([][]raster.Pt, len(screenRuns))
	for i, run := range screenRuns {
		for _, q := range run {
			out[i] = append(out[i], raster.Pt{X: q.X, Y: q.Y})
		}
	}
	return out
}

func densify(points []geo.LatLon, maxAngle float64) []geo.LatLon {
	if len(points) < 2 {
		return points
	}
	var out []geo.LatLon
	out = append(out, points[0])
	for i := 1; i < len(points); i++ {
		a, b := points[i-1].Vec(), points[i].Vec()
		parts := int(math.Ceil(geo.Angular(a, b) / maxAngle))
		if parts < 1 {
			parts = 1
		}
		for k := 1; k <= parts; k++ {
			out = append(out, geo.Slerp(a, b, float64(k)/float64(parts)).LatLon())
		}
	}
	return out
}

func rgb(c svg.RGB, alpha float64) raster.Color {
	return raster.Color{R: float64(c.R) / 255, G: float64(c.G) / 255, B: float64(c.B) / 255, A: alpha}
}

func (p *preview) graticule() {
	col := rgb(p.scene.Style.Graticule, 0.5)
	for lon := -180; lon < 180; lon += 30 {
		var line []geo.LatLon
		for lat := -90; lat <= 90; lat += 2 {
			line = append(line, geo.LatLon{Lat: float64(lat), Lon: float64(lon)})
		}
		p.im.Polyline(p.runs(line), 0.9, col, p.clip, true)
	}
	for lat := -60; lat <= 60; lat += 30 {
		var line []geo.LatLon
		for lon := -180; lon <= 180; lon += 2 {
			line = append(line, geo.LatLon{Lat: float64(lat), Lon: float64(lon)})
		}
		p.im.Polyline(p.runs(line), 0.9, col, p.clip, true)
	}
}

func (p *preview) windBarbs(step float64) {
	minS, maxS := wind.Bounds()
	for lat := -75; lat <= 75; lat += int(step) {
		for lon := -180; lon < 180; lon += int(step) {
			pt := geo.LatLon{Lat: float64(lat), Lon: float64(lon)}
			if !p.scene.Camera.Visible(pt) {
				continue
			}
			v := p.scene.Wind.Evaluate(pt)
			speed := v.Speed()
			if speed < 1 {
				continue
			}
			t := geo.Clamp((speed-minS)/(maxS-minS), 0, 1)
			p.barb(pt, v, svg.Ramp(t))
		}
	}
}

func (p *preview) barb(pt geo.LatLon, v wind.Vector, c svg.RGB) {
	lonR := geo.Rad(pt.Lon)
	east := geo.Vec3{X: -math.Sin(lonR), Y: math.Cos(lonR), Z: 0}
	north := east.Cross(pt.Vec()).Normalized()
	speed := v.Speed()
	dir := east.Scale(v.U / speed).Add(north.Scale(v.V / speed)).Normalized()
	center := pt.Vec()
	length := 0.022 + 0.020*(speed/42)
	tail := center.Add(dir.Scale(-length)).Normalized()
	tip := center.Add(dir.Scale(length)).Normalized()
	side := center.Cross(dir).Normalized()
	left := tip.Add(dir.Scale(-0.014)).Add(side.Scale(0.008)).Normalized()
	right := tip.Add(dir.Scale(-0.014)).Add(side.Scale(-0.008)).Normalized()
	col := rgb(c, 0.9)
	p.im.Line(p.toPt(tail), p.toPt(tip), 1.4, col, p.clip, true)
	p.im.Polygon([]raster.Pt{p.toPt(tip), p.toPt(left), p.toPt(right)}, rgb(c, 0.95), p.clip, true)
}

func (p *preview) tracks() {
	for _, outlier := range []bool{true, false} {
		for _, m := range p.scene.Members {
			if m.Outlier != outlier {
				continue
			}
			line := make([]geo.LatLon, len(m.Samples))
			for i, s := range m.Samples {
				line[i] = s.Pos
			}
			col := rgb(memberColor(m.ID, len(p.scene.Members)), 0.42)
			width := 1.3
			if outlier {
				col.A, width = 0.22, 0.9
			}
			p.im.Polyline(p.runs(line), width, col, p.clip, true)
		}
	}
}

func memberColor(id, n int) svg.RGB {
	return svg.HSV(float64(id)/float64(n), 0.78, 0.85)
}

func (p *preview) band() {
	col := rgb(p.scene.Style.Band, 0.32)
	ribbon := render.Ribbon(render.BuildBand(p.scene.Stats, 6))
	n := len(ribbon.Left)
	world := append([]geo.Vec3{}, ribbon.Left...)
	for i := n - 1; i >= 0; i-- {
		world = append(world, ribbon.Right[i])
	}
	cam := make([]geo.Vec3, len(world))
	for i, v := range world {
		cam[i] = p.scene.Camera.ToCamera(v)
	}
	if clipped := render.ClipPolygon(cam); len(clipped) >= 3 {
		pts := make([]raster.Pt, len(clipped))
		for j, v := range clipped {
			q := p.scene.Camera.Project(v)
			pts[j] = raster.Pt{X: q.X, Y: q.Y}
		}
		p.im.Polygon(pts, col, p.clip, true)
	}
}

func (p *preview) mean() {
	var line []geo.LatLon
	for _, st := range p.scene.Stats {
		if st.HasValue {
			line = append(line, st.Mean.LatLon())
		}
	}
	p.im.Polyline(p.runs(line), 3.2, rgb(p.scene.Style.Mean, 1), p.clip, true)
	var first, last *ensemble.Stats
	for i := range p.scene.Stats {
		if !p.scene.Stats[i].HasValue {
			continue
		}
		if first == nil {
			first = &p.scene.Stats[i]
		}
		last = &p.scene.Stats[i]
	}
	p.marker(first.Mean, p.scene.Style.Start)
	p.marker(last.Mean, p.scene.Style.End)
	for _, st := range p.scene.Stats {
		if st.HasValue {
			p.marker(st.Mean, svg.RGB{R: 232, G: 232, B: 226})
		}
	}
}

func (p *preview) marker(v geo.Vec3, c svg.RGB) {
	cam := p.scene.Camera.ToCamera(v)
	if cam.Z < 0 {
		return
	}
	q := p.scene.Camera.Project(cam)
	p.im.Disc(q.X, q.Y, 3.2, rgb(c, 1), p.clip, true)
}

// RegionIndicator mirrors render.Scene.DrawRegionIndicator using dashed
// screen segments so the preview and SVG communicate the same zoom window.
func (p *preview) RegionIndicator(b render.RegionBounds) {
	lat0 := b.Center.Lat - geo.Deg(b.Half)
	lat1 := b.Center.Lat + geo.Deg(b.Half)
	lon0 := b.Center.Lon - geo.Deg(b.Half)
	lon1 := b.Center.Lon + geo.Deg(b.Half)
	var box []geo.LatLon
	add := func(lat, lon float64) {
		for lon > 180 {
			lon -= 360
		}
		for lon < -180 {
			lon += 360
		}
		box = append(box, geo.LatLon{Lat: geo.Clamp(lat, -89, 89), Lon: lon})
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		add(lat0+(lat1-lat0)*f, lon0)
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		add(lat1, lon0+(lon1-lon0)*f)
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		add(lat1-(lat1-lat0)*f, lon1)
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		add(lat0, lon1-(lon1-lon0)*f)
	}
	col := raster.Color{R: 0.91, G: 0.79, B: 0.35, A: 0.95}
	runs := p.runs(box)
	for _, run := range runs {
		for i := 1; i < len(run); i++ {
			if i%2 == 0 {
				p.im.Line(run[i-1], run[i], 1.6, col, p.clip, true)
			}
		}
	}
}
