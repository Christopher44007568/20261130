package render

import (
	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/svg"
	"ensglobe/wind"
)

// DrawColorBar paints the wind-speed ramp and its numeric labels.
func (s Scene) DrawColorBar(c *svg.Canvas, x, y, w, h float64) {
	minS, maxS := wind.Bounds()
	steps := 40
	for i := 0; i < steps; i++ {
		t := 1 - float64(i)/float64(steps-1)
		color := svg.Ramp(t)
		bandH := h / float64(steps)
		c.Rect(x, y+float64(i)*bandH, w, bandH+0.6, svg.Fmt(`fill="%s"`, color))
	}
	c.Rect(x, y, w, h, `fill="none" stroke="#0a1828" stroke-width="1.5"`)
	label := svg.Fmt(`fill="#cfe0f0" font-family="sans-serif" font-size="20" text-anchor="start" dominant-baseline="middle"`)
	c.Text(x+w+10, y, svg.Fmt("%.0f m/s", maxS), label)
	c.Text(x+w+10, y+h, svg.Fmt("%.0f", minS), label)
	c.Text(x-6, y-26, "Wind", svg.Fmt(`fill="#cfe0f0" font-family="sans-serif" font-size="22" text-anchor="start"`))
}

// DrawTimeMarkers places dots at every aligned time on the consensus track.
// They make the shared time grid explicit even when member cadences differ.
func (s Scene) DrawTimeMarkers(c *svg.Canvas) {
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	for _, st := range s.Stats {
		if !st.HasValue {
			continue
		}
		cam := s.Camera.ToCamera(st.Mean)
		if cam.Z < 0 {
			continue
		}
		p := s.Camera.Project(cam)
		c.Circle(p.X, p.Y, 2.6, `fill="#0c1a2c" stroke="#e8e8e2" stroke-width="1"`)
	}
	c.CloseGroup()
}

// DrawTitle writes a panel header.
func (s Scene) DrawTitle(c *svg.Canvas, x, y float64, title string) {
	c.Text(x, y, title, svg.Fmt(
		`fill="#dbe7f5" font-family="sans-serif" font-size="28" font-weight="600"`))
}

// RegionBounds describes a zoom window for the regional panel.
type RegionBounds struct {
	Center geo.LatLon
	Half   float64
}

// ComputeRegion centers the zoom on the consensus track. The half angle is
// driven by the consensus spread rather than the most extreme outlier, so the
// zoom stays focused on the main bundle while outliers remain drawn inside
// (or visibly extending beyond) the window.
func ComputeRegion(stats []ensemble.Stats, members []ensemble.Member) RegionBounds {
	var meanSum geo.Vec3
	meanCount := 0
	for _, st := range stats {
		if st.HasValue {
			meanSum = meanSum.Add(st.Mean)
			meanCount++
		}
	}
	center, ok := geo.MeanVec([]geo.Vec3{meanSum})
	if !ok || meanCount == 0 {
		center = stats[0].Mean
	}
	maxRadius := 0.0
	for _, st := range stats {
		if st.HasValue && st.Radius > maxRadius {
			maxRadius = st.Radius
		}
	}
	// Cover the consensus path length itself plus the per-frame envelope and
	// a margin, but never let a single outlier blow the window up to a hemi-
	// sphere.
	pathHalf := 0.0
	for _, st := range stats {
		if st.HasValue {
			if a := geo.Angular(center, st.Mean); a > pathHalf {
				pathHalf = a
			}
		}
	}
	half := geo.Clamp(pathHalf+maxRadius*2.2+geo.Rad(2), geo.Rad(8), geo.Rad(30))
	return RegionBounds{Center: center.LatLon(), Half: half}
}

// DrawRegionIndicator outlines the zoom window on the global globe. The
// boundary is a latitude/longitude box sampled and clipped like any line.
func (s Scene) DrawRegionIndicator(c *svg.Canvas, b RegionBounds) {
	lat0 := b.Center.Lat - geo.Deg(b.Half)
	lat1 := b.Center.Lat + geo.Deg(b.Half)
	lon0 := b.Center.Lon - geo.Deg(b.Half)
	lon1 := b.Center.Lon + geo.Deg(b.Half)
	var box []geo.LatLon
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		box = append(box, geo.LatLon{Lat: lat0 + (lat1-lat0)*f, Lon: lon0})
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		box = append(box, geo.LatLon{Lat: lat1, Lon: lon0 + (lon1-lon0)*f})
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		box = append(box, geo.LatLon{Lat: lat1 - (lat1-lat0)*f, Lon: lon1})
	}
	for k := 0; k <= 24; k++ {
		f := float64(k) / 24
		box = append(box, geo.LatLon{Lat: lat0, Lon: lon1 - (lon1-lon0)*f})
	}
	for i := range box {
		box[i].Lon = wrapLon(box[i].Lon)
		box[i].Lat = geo.Clamp(box[i].Lat, -89, 89)
	}
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	s.drawWorldLine(c, box,
		`fill="none" stroke="#e8c95a" stroke-width="1.6" stroke-opacity="0.9" stroke-dasharray="7 6"`)
	c.CloseGroup()
}

func wrapLon(lon float64) float64 {
	for lon > 180 {
		lon -= 360
	}
	for lon < -180 {
		lon += 360
	}
	return lon
}
