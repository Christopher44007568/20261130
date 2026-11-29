package render

import (
	"math"
	"sort"

	"siteanim/engine"
	"siteanim/schedule"
)

// Renderer draws frames with one fixed camera and palette.
type Renderer struct {
	Cam     Camera
	Pal     Palette
	World   [6]float64 // full-schedule bounds, used for the ground grid
	gridGap float64
}

// NewRenderer fits a camera to the complete schedule so the viewpoint never
// shifts between frames.
func NewRenderer(s *schedule.Schedule, w, h, margin int) *Renderer {
	minX, minY, minZ, maxX, maxY, maxZ := WorldBounds(s)
	return &Renderer{
		Cam:     FitCamera(minX, minY, minZ, maxX, maxY, maxZ, w, h, margin),
		Pal:     DefaultPalette(),
		World:   [6]float64{minX, minY, minZ, maxX, maxY, maxZ},
		gridGap: 4,
	}
}

// Frame renders one engine frame onto a fresh canvas.
func (r *Renderer) Frame(f engine.Frame, w, h int, label string) *Canvas {
	c := NewCanvas(w, h)
	c.Fill(r.Pal.Background)
	r.drawGroundGrid(c)
	r.drawShadows(c, f.ShadowCasters)
	r.drawComponents(c, f.Visible)
	r.drawHeader(c, label, f.Installed)
	return c
}

func (r *Renderer) drawGroundGrid(c *Canvas) {
	minX, minY := r.World[0], r.World[1]
	maxX, maxY := r.World[3], r.World[4]
	x0 := math.Floor(minX/r.gridGap) * r.gridGap
	y0 := math.Floor(minY/r.gridGap) * r.gridGap
	for x := x0; x <= maxX; x += r.gridGap {
		c.StrokeLine(r.Cam.Project(x, minY, 0), r.Cam.Project(x, maxY, 0), r.Pal.Grid)
	}
	for y := y0; y <= maxY; y += r.gridGap {
		c.StrokeLine(r.Cam.Project(minX, y, 0), r.Cam.Project(maxX, y, 0), r.Pal.Grid)
	}
}

// drawShadows projects the ground footprint of each installed component.
// Uninstalled components are simply absent from casters, so they can never
// contribute a shadow.
func (r *Renderer) drawShadows(c *Canvas, casters []schedule.Component) {
	for _, cmp := range casters {
		p0 := r.Cam.Project(cmp.X, cmp.Y, 0)
		p1 := r.Cam.Project(cmp.X+cmp.DX, cmp.Y, 0)
		p2 := r.Cam.Project(cmp.X+cmp.DX, cmp.Y+cmp.DY, 0)
		p3 := r.Cam.Project(cmp.X, cmp.Y+cmp.DY, 0)
		c.FillPolygon([]Point{p0, p1, p2, p3}, r.Pal.Shadow)
	}
}

type box struct {
	component schedule.Component
	depth     float64
	faces     [3][]Point
	base      RGBA
}

func (r *Renderer) drawComponents(c *Canvas, comps []schedule.Component) {
	boxes := make([]box, 0, len(comps))
	for _, cmp := range comps {
		boxes = append(boxes, r.buildBox(cmp))
	}
	// Painter's algorithm: high screen-Y boxes are nearer and drawn later.
	sort.SliceStable(boxes, func(i, j int) bool {
		if boxes[i].depth != boxes[j].depth {
			return boxes[i].depth < boxes[j].depth
		}
		return boxes[i].component.Sequence < boxes[j].component.Sequence
	})
	for _, b := range boxes {
		shades := r.Pal.FaceShade
		c.FillPolygon(b.faces[0], shade(b.base, shades[0]))
		c.FillPolygon(b.faces[1], shade(b.base, shades[1]))
		c.FillPolygon(b.faces[2], shade(b.base, shades[2]))
		for _, face := range b.faces {
			c.StrokePolygon(face, r.Pal.Edge)
		}
	}
}

func (r *Renderer) buildBox(cmp schedule.Component) box {
	x0, y0, z0 := cmp.X, cmp.Y, cmp.Z
	x1, y1, z1 := cmp.X+cmp.DX, cmp.Y+cmp.DY, cmp.Z+cmp.DZ

	v000 := r.Cam.Project(x0, y0, z0)
	v100 := r.Cam.Project(x1, y0, z0)
	v110 := r.Cam.Project(x1, y1, z0)
	v010 := r.Cam.Project(x0, y1, z0)
	v001 := r.Cam.Project(x0, y0, z1)
	v101 := r.Cam.Project(x1, y0, z1)
	v111 := r.Cam.Project(x1, y1, z1)
	v011 := r.Cam.Project(x0, y1, z1)

	// Depth is taken at the ground footprint center, not the box center:
	// vertical extent must not change front-to-back ordering, otherwise a
	// tall rear column could be painted over a short front component.
	base := r.Cam.Project((x0+x1)/2, (y0+y1)/2, 0)
	return box{
		component: cmp,
		depth:     base.X + base.Y,
		base:      r.Pal.Phase[cmp.Phase],
		faces: [3][]Point{
			{v001, v101, v111, v011}, // top
			{v100, v110, v111, v101}, // east (right)
			{v010, v000, v001, v011}, // north (left)
		},
	}
}

func (r *Renderer) drawHeader(c *Canvas, label string, installed int) {
	panelH := 26
	c.Rect(0, 0, c.Width(), panelH, r.Pal.Panel)
	c.DrawText(10, 5, 2, label, r.Pal.Text)
	counter := itoa(installed)
	c.DrawText(c.Width()-TextWidth(counter, 2)-12, 5, 2, counter, r.Pal.Text)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
