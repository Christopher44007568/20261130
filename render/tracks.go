package render

import (
	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/svg"
)

// DrawTracks renders all members. Outliers are drawn first with thinner, more
// transparent strokes so they remain visible but can never cover the main
// bundle; regular members get a second, stronger pass.
func (s Scene) DrawTracks(c *svg.Canvas) {
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	for _, outlier := range []bool{true, false} {
		for _, m := range s.Members {
			if m.Outlier != outlier {
				continue
			}
			color := memberColor(m.ID, len(s.Members))
			opacity, width := 0.42, 1.3
			if outlier {
				opacity, width = 0.22, 0.9
			}
			attrs := svg.Fmt(
				`fill="none" stroke="%s" stroke-width="%.2f" stroke-opacity="%.2f" stroke-linecap="round" stroke-linejoin="round"`,
				color, width, opacity)
			s.drawMember(c, m, attrs)
		}
	}
	c.CloseGroup()
}

func (s Scene) drawMember(c *svg.Canvas, m ensemble.Member, attrs string) {
	line := make([]geo.LatLon, len(m.Samples))
	for i, sm := range m.Samples {
		line[i] = sm.Pos
	}
	path := s.Camera.WorldPath(densify(line, geo.Rad(1.5)))
	runs := s.Camera.ProjectedPolyline(path)
	if d := polylinePath(runs); d != "" {
		c.Path(d, attrs)
	}
}

// DrawBand builds the uncertainty envelope as one continuous strip. Left and
// right boundary points are derived per aligned frame from the local tangent
// normal, then each inter-frame cell is clipped independently in camera
// space. Clipping per cell prevents the strip from stretching across the
// globe when its track crosses the visible limb; sharing boundary vertices
// between adjacent cells keeps the envelope smooth instead of zig-zagging.
func (s Scene) DrawBand(c *svg.Canvas) {
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	attrs := svg.Fmt(`fill="%s" fill-opacity="0.32" stroke="none"`, s.Style.Band)
	ribbon := Ribbon(BuildBand(s.Stats, 6))
	for _, poly := range s.clipRibbon(ribbon) {
		screen := make([]svg.Pt, len(poly))
		for j, p := range poly {
			screen[j] = svg.Pt{X: p.X, Y: p.Y}
		}
		c.Polygon(screen, attrs)
	}
	c.CloseGroup()
}

// clipRibbon walks the envelope as one polygon: forward along the left edge,
// then backward along the right edge. Camera-space clipping splits it into
// pieces only when the track crosses the visible limb, so interior frame
// boundaries never introduce fill seams.
func (s Scene) clipRibbon(ribbon BandRibbon) [][]Point {
	n := len(ribbon.Left)
	if n < 2 {
		return nil
	}
	world := make([]geo.Vec3, 0, 2*n)
	world = append(world, ribbon.Left...)
	for i := n - 1; i >= 0; i-- {
		world = append(world, ribbon.Right[i])
	}
	cam := make([]geo.Vec3, len(world))
	for i, v := range world {
		cam[i] = s.Camera.ToCamera(v)
	}
	clipped := ClipPolygon(cam)
	if len(clipped) < 3 {
		return nil
	}
	return [][]Point{s.Camera.ProjectPolygon(clipped)}
}

// DrawMean paints the white consensus track on top of the envelope, plus the
// time-aligned start and end markers.
func (s Scene) DrawMean(c *svg.Canvas) {
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	var line []geo.LatLon
	for _, st := range s.Stats {
		if st.HasValue {
			line = append(line, st.Mean.LatLon())
		}
	}
	if len(line) >= 2 {
		path := s.Camera.WorldPath(densify(line, geo.Rad(1.5)))
		runs := s.Camera.ProjectedPolyline(path)
		if d := polylinePath(runs); d != "" {
			attrs := svg.Fmt(
				`fill="none" stroke="%s" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"`,
				s.Style.Mean)
			c.Path(d, attrs)
		}
	}
	first, last := firstLastStats(s.Stats)
	s.marker(c, first.Mean, s.Style.Start, 7)
	s.marker(c, last.Mean, s.Style.End, 7)
	c.CloseGroup()
}

func (s Scene) marker(c *svg.Canvas, v geo.Vec3, color svg.RGB, r float64) {
	cam := s.Camera.ToCamera(v)
	if cam.Z < 0 {
		return
	}
	p := s.Camera.Project(cam)
	c.Circle(p.X, p.Y, r, svg.Fmt(`fill="%s" stroke="#0c1a2c" stroke-width="1.2"`, color))
}

func firstLastStats(stats []ensemble.Stats) (ensemble.Stats, ensemble.Stats) {
	var first, last ensemble.Stats
	for _, st := range stats {
		if st.HasValue {
			if !first.HasValue {
				first = st
			}
			last = st
		}
	}
	return first, last
}
