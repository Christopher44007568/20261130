package render

import (
	"math"

	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/svg"
	"ensglobe/wind"
)

// Style groups the fixed palette so global and regional panels stay in sync.
type Style struct {
	Background svg.RGB
	Ocean      svg.RGB
	OceanEdge  svg.RGB
	Graticule  svg.RGB
	Band       svg.RGB
	Mean       svg.RGB
	Start      svg.RGB
	End        svg.RGB
}

// DefaultStyle mirrors the dark-navy reference rendering.
func DefaultStyle() Style {
	return Style{
		Background: svg.RGB{R: 10, G: 24, B: 42},
		Ocean:      svg.RGB{R: 16, G: 38, B: 66},
		OceanEdge:  svg.RGB{R: 34, G: 64, B: 102},
		Graticule:  svg.RGB{R: 70, G: 105, B: 140},
		Band:       svg.RGB{R: 168, G: 160, B: 92},
		Mean:       svg.RGB{R: 240, G: 240, B: 235},
		Start:      svg.RGB{R: 120, G: 220, B: 170},
		End:        svg.RGB{R: 235, G: 110, B: 110},
	}
}

// Scene carries everything one panel needs to render.
type Scene struct {
	Camera   Camera
	ClipPath string
	Style    Style
	Wind     wind.Field
	Aligned  ensemble.Aligned
	Stats    []ensemble.Stats
	Members  []ensemble.Member
}

// memberColor spreads saturated hues around the wheel for the ensemble lines.
func memberColor(id, n int) svg.RGB {
	h := float64(id) / float64(n)
	return svg.HSV(h, 0.78, 0.85)
}

// densify inserts great-circle samples between geographic waypoints so long
// segments follow the sphere instead of straight screen-space chords.
func densify(points []geo.LatLon, maxAngleRad float64) []geo.LatLon {
	if len(points) < 2 {
		return points
	}
	var out []geo.LatLon
	out = append(out, points[0])
	for i := 1; i < len(points); i++ {
		a, b := points[i-1].Vec(), points[i].Vec()
		angle := geo.Angular(a, b)
		parts := int(math.Ceil(angle / maxAngleRad))
		if parts < 1 {
			parts = 1
		}
		for k := 1; k <= parts; k++ {
			out = append(out, geo.Slerp(a, b, float64(k)/float64(parts)).LatLon())
		}
	}
	return out
}

// polylinePath converts clipped screen runs into an SVG path d-string.
func polylinePath(runs [][]Point) string {
	var d []byte
	for _, run := range runs {
		if len(run) < 2 {
			continue
		}
		for i, p := range run {
			cmd := 'L'
			if i == 0 {
				cmd = 'M'
			}
			d = append(d, []byte(svg.Fmt("%c%.2f %.2f ", cmd, p.X, p.Y))...)
		}
	}
	return string(d)
}

// DrawBase paints the background and the globe disc. Everything else on the
// panel is clipped to this disc (or to the rectangular regional viewport).
func (s Scene) DrawBase(c *svg.Canvas) {
	c.Rect(0, 0, float64(s.panelSize()), float64(s.panelSize()),
		svg.Fmt(`fill="%s"`, s.Style.Background))
	c.Circle(s.Camera.Origin.X, s.Camera.Origin.Y, s.Camera.Scale,
		svg.Fmt(`fill="%s" stroke="%s" stroke-width="1.5"`, s.Style.Ocean, s.Style.OceanEdge))
}

func (s Scene) panelSize() int {
	return int(math.Ceil(math.Max(s.Camera.Origin.X, s.Camera.Origin.Y)*2)) + 2
}

// DrawGraticule emits meridians and parallels, each split at the globe limb.
func (s Scene) DrawGraticule(c *svg.Canvas) {
	c.Group(svg.Fmt(`clip-path="url(#%s)"`, s.ClipPath))
	attrs := svg.Fmt(`fill="none" stroke="%s" stroke-width="0.8" stroke-opacity="0.55"`, s.Style.Graticule)
	for lon := -180; lon < 180; lon += 30 {
		var line []geo.LatLon
		for lat := -90; lat <= 90; lat += 2 {
			line = append(line, geo.LatLon{Lat: float64(lat), Lon: float64(lon)})
		}
		s.drawWorldLine(c, line, attrs)
	}
	for lat := -60; lat <= 60; lat += 30 {
		var line []geo.LatLon
		for lon := -180; lon <= 180; lon += 2 {
			line = append(line, geo.LatLon{Lat: float64(lat), Lon: float64(lon)})
		}
		s.drawWorldLine(c, line, attrs)
	}
	c.CloseGroup()
}

func (s Scene) drawWorldLine(c *svg.Canvas, line []geo.LatLon, attrs string) {
	path := s.Camera.WorldPath(densify(line, geo.Rad(2)))
	runs := s.Camera.ProjectedPolyline(path)
	if d := polylinePath(runs); d != "" {
		c.Path(d, attrs)
	}
}
