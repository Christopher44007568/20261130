package render

import (
	"fmt"
	"io"
	"math"

	"roomcheck/internal/check"
	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

// Options controls which annotations appear in a render.
type Options struct {
	ShowSweep  bool
	ShowRoutes bool
	Highlight  map[string]bool
	Title      string
}

// TopView renders the full room plan.
func TopView(w io.Writer, s *layout.Scene, rep *check.Report, opt Options) {
	min, max := s.RoomPolygon().Bounds()
	pad := 0.6
	min = min.Add(geom.V(-pad, -pad))
	max = max.Add(geom.V(pad, pad))
	c := NewCanvas(w, min, max, 1000, 30, DefaultPalette())
	c.Begin(opt.Title)

	room := s.RoomPolygon()
	c.Polygon(room, c.pal.RoomFill, c.pal.Wall, 4)

	if opt.ShowRoutes {
		for _, route := range s.Routes {
			for i := 0; i+1 < len(route.Points); i++ {
				c.Line(route.Points[i], route.Points[i+1], c.pal.Route, 2.5, "8 6")
			}
			for _, p := range route.Points {
				c.Circle(p, 0.06, c.pal.Route, c.pal.Route)
			}
		}
	}

	if opt.ShowSweep {
		for i := range s.Doors {
			d := &s.Doors[i]
			c.Sector(d.SweepSector(), c.pal.Sweep, c.pal.Sweep)
		}
	}

	for i := range s.Doors {
		d := &s.Doors[i]
		drawDoor(c, d, opt.Highlight)
	}

	for i := range s.Furniture {
		f := &s.Furniture[i]
		fill := c.pal.Furniture
		if f.Fixed {
			fill = c.pal.FixedFill
		}
		stroke := "#1565c0"
		if opt.Highlight[f.ID] {
			stroke = c.pal.Conflict
			c.Polygon(f.OBB().Polygon(), "none", c.pal.Conflict, 4)
		}
		c.OBB(f.OBB(), fill, stroke, f.ID)
	}

	highlightPoints(rep, c)
	legend(c, opt)
	c.End()
}

// DoorZoom renders an enlarged crop around one door, including the leaf at
// every sampled angle, the sweep wedge and nearby conflicts.
func DoorZoom(w io.Writer, s *layout.Scene, doorID string, rep *check.Report) {
	d := findDoor(s, doorID)
	if d == nil {
		return
	}
	radius := d.Width + 0.5
	min := d.Hinge.Add(geom.V(-radius, -radius))
	max := d.Hinge.Add(geom.V(radius, radius))
	c := NewCanvas(w, min, max, 900, 30, DefaultPalette())
	c.Begin(fmt.Sprintf("Door %s zoom (%.0f-%.0f deg)", d.ID, d.ClosedAngle, d.OpenAngle))

	c.Polygon(s.RoomPolygon(), c.pal.RoomFill, c.pal.Wall, 3)
	c.Sector(d.SweepSector(), c.pal.Sweep, c.pal.Sweep)

	from, to := d.SweepAngles()
	step := check.SampleStepDeg * 4
	if to < from {
		step = -step
	}
	for angle := from; (step > 0 && angle <= to) || (step < 0 && angle >= to); angle += step {
		c.Polygon(d.LeafOBB(angle).Polygon(), "none", c.pal.Warn, 0.8)
	}
	drawDoor(c, d, nil)

	for i := range s.Furniture {
		f := &s.Furniture[i]
		if boxNear(f.OBB(), d.Hinge, radius) {
			stroke := "#1565c0"
			if conflictsWith(rep, d.ID, f.ID) {
				stroke = c.pal.Conflict
			}
			c.OBB(f.OBB(), c.pal.Furniture, stroke, f.ID)
		}
	}

	for _, v := range rep.Violations {
		if v.DoorID == d.ID && v.Point != nil {
			c.Point(*v.Point, severityColor(c.pal, v.Severity))
		}
	}
	c.End()
}

func drawDoor(c *Canvas, d *layout.Door, highlight map[string]bool) {
	closed := d.LeafAtClosed()
	open := d.LeafAtOpen()
	stroke := c.pal.Door
	if highlight != nil && highlight[d.ID] {
		stroke = c.pal.Conflict
	}
	c.Polygon(closed.Polygon(), c.pal.Door, stroke, 2)
	c.Polygon(open.Polygon(), c.pal.Door, stroke, 2)
	c.Circle(d.Hinge, 0.05, stroke, stroke)
	free := d.Hinge.Add(geom.V(math.Cos(geom.Rad(d.OpenAngle)), math.Sin(geom.Rad(d.OpenAngle))).Scale(d.Width))
	c.Line(d.Hinge, free, stroke, 1.5, "3 3")
}

func highlightPoints(rep *check.Report, c *Canvas) {
	for _, v := range rep.Violations {
		if v.Point == nil {
			continue
		}
		c.Point(*v.Point, severityColor(c.pal, v.Severity))
	}
	for _, rr := range rep.RouteResults {
		if !rr.Pass {
			c.Circle(rr.WorstAt, rr.RequiredWidth/2, "none", c.pal.Conflict)
		}
	}
}

func legend(c *Canvas, opt Options) {
	type item struct {
		color, label string
	}
	items := []item{
		{c.pal.Wall, "outer wall"},
		{c.pal.Furniture, "furniture"},
		{c.pal.Door, "door leaf (closed/open)"},
		{c.pal.Conflict, "blocking conflict"},
		{c.pal.Warn, "warning / plan clash"},
	}
	if opt.ShowSweep {
		items = append(items[:3], append([]item{{c.pal.Sweep, "door sweep wedge"}}, items[3:]...)...)
	}
	if opt.ShowRoutes {
		items = append(items, item{c.pal.Route, "circulation route"})
	}
	x, y := 16.0, c.Height()-16-float64(len(items))*18
	for i, item := range items {
		ly := y + float64(i)*18
		fmt.Fprintf(c.w, `<rect x="%.0f" y="%.0f" width="14" height="14" fill="%s"/>`, x, ly, item.color)
		fmt.Fprintf(c.w, `<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="12" fill="%s">%s</text>`+"\n",
			x+20, ly+12, c.pal.Text, item.label)
	}
}

func severityColor(pal Palette, sev check.Severity) string {
	if sev == check.SevBlock {
		return pal.Conflict
	}
	return pal.Warn
}

func findDoor(s *layout.Scene, id string) *layout.Door {
	for i := range s.Doors {
		if s.Doors[i].ID == id {
			return &s.Doors[i]
		}
	}
	return nil
}

func boxNear(o geom.OBB, p geom.Vec2, radius float64) bool {
	for _, c := range o.Corners() {
		if geom.Dist(c, p) <= radius {
			return true
		}
	}
	return false
}

func conflictsWith(rep *check.Report, doorID, furnitureID string) bool {
	for _, v := range rep.Violations {
		if v.DoorID == doorID && v.ItemB == furnitureID {
			return true
		}
	}
	return false
}
