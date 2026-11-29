package main

import "math"

// rect is an axis-aligned label box in screen space.
type rect struct{ x0, y0, x1, y1 float64 }

func (r rect) overlaps(o rect, pad float64) bool {
	return r.x0-pad < o.x1 && r.x1+pad > o.x0 && r.y0-pad < o.y1 && r.y1+pad > o.y0
}

// labelPlacer books already-placed label boxes and finds free spots for new
// ones. It only moves the label anchor; region geometry is never touched.
type labelPlacer struct{ boxes []rect }

func (l *labelPlacer) free(r rect, pad float64) bool {
	for _, b := range l.boxes {
		if r.overlaps(b, pad) {
			return false
		}
	}
	return true
}

// textBox estimates the screen box of a bitmap-font label centred at p.
func textBox(p Point, text string, scale int) rect {
	w := float64(textWidth(text, scale))
	h := float64(textHeight(scale))
	return rect{p.X - w/2, p.Y - h/2, p.X + w/2, p.Y + h/2}
}

// insidePoly reports whether every probe point of r (corners and edge
// midpoints), mapped back to world space, lies inside poly.
func insidePoly(r rect, poly Polygon, cam camera) bool {
	probes := []Point{
		{r.x0, r.y0}, {r.x1, r.y0}, {r.x0, r.y1}, {r.x1, r.y1},
		{(r.x0 + r.x1) / 2, r.y0}, {(r.x0 + r.x1) / 2, r.y1},
		{r.x0, (r.y0 + r.y1) / 2}, {r.x1, (r.y0 + r.y1) / 2},
	}
	for _, p := range probes {
		if !pointInPolygon(cam.toWorld(p), poly) {
			return false
		}
	}
	return true
}

// placeRegionLabel spirals outward from the region centroid until the label
// fits inside the region and clears every previously placed label. If no
// spot works the label is dropped rather than distorting the map.
func (l *labelPlacer) placeRegionLabel(c *canvas, r Region, cam camera, st Style) {
	scale := st.LabelScale * ss
	ctr := cam.toScreen(centroid(r.Poly))
	placed := false
	var box rect
	var anchor Point
	for ring := 0; ring <= 8 && !placed; ring++ {
		radius := float64(ring) * float64(textHeight(scale)) * 0.9
		steps := 1
		if ring > 0 {
			steps = 8
		}
		for k := 0; k < steps && !placed; k++ {
			a := 2 * math.Pi * float64(k) / float64(steps)
			cand := Point{ctr.X + radius*math.Cos(a), ctr.Y + radius*math.Sin(a)}
			b := textBox(cand, r.Name, scale)
			if insidePoly(b, r.Poly, cam) && l.free(b, float64(4*ss)) {
				box, anchor, placed = b, cand, true
			}
		}
	}
	if !placed {
		return
	}
	l.boxes = append(l.boxes, box)
	x := int(anchor.X) - textWidth(r.Name, scale)/2
	y := int(anchor.Y) - textHeight(scale)/2
	c.drawTextHalo(x, y, r.Name, scale, st.LabelCol, st.LabelHalo)
}

// placeStreetLabel centres a small label on a street midpoint, skipping any
// street whose label would collide with an existing one.
func (l *labelPlacer) placeStreetLabel(c *canvas, sl streetLabel, cam camera, st Style) {
	scale := (st.LabelScale - 1) * ss
	if scale < ss {
		scale = ss
	}
	p := cam.toScreen(sl.mid)
	b := textBox(p, sl.name, scale)
	if !l.free(b, float64(6*ss)) {
		return
	}
	l.boxes = append(l.boxes, b)
	x := int(p.X) - textWidth(sl.name, scale)/2
	y := int(p.Y) - textHeight(scale)/2
	c.drawTextHalo(x, y, sl.name, scale, st.LabelCol, st.LabelHalo)
}
