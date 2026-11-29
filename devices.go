package main

import "math"

// drawDevicesShaded draws every device glyph on top of the glow layer.
// alpha < 1 dims the pass (used as the base of the wireframe overlay).
// Luminaires are drawn first, vents and other non-glow devices last, so a
// lamp glyph can never cover a vent position even when both coincide.
func drawDevicesShaded(cv *Canvas, s *Scene, cam Camera, lod int, alpha float64) {
	labels := &labelPlacer{}
	for _, d := range s.Devices {
		if d.Class.Glow {
			drawDevice(cv, cam, d, lod, alpha, labels)
		}
	}
	for _, d := range s.Devices {
		if !d.Class.Glow {
			drawDevice(cv, cam, d, lod, alpha, labels)
		}
	}
}

// labelPlacer declutters ID labels: a label is only drawn if its screen
// rectangle does not overlap an already-placed one.
type labelPlacer struct {
	placed []Rect
}

func (p *labelPlacer) try(r Rect) bool {
	if p == nil {
		return true
	}
	for _, q := range p.placed {
		if r.Overlaps(q) {
			return false
		}
	}
	p.placed = append(p.placed, r)
	return true
}

func fade(c RGBA, k float64) RGBA {
	c.A = uint8(float64(c.A) * k)
	return c
}

func fillOf(c RGBA) RGBA { return withAlpha(c, 60) }

// drawDevice renders one device with adaptive detail:
// LOD 0 (far): compact class-colored marker.
// LOD 1 (medium): outline glyph + tint fill.
// LOD 2 (near): full construction detail + ID label.
func drawDevice(cv *Canvas, cam Camera, d Device, lod int, alpha float64, labels *labelPlacer) {
	col := fade(d.Class.Color, alpha)
	cx, cy := cam.Project(d.Pos)
	e := d.Extent()
	x0, y0 := cam.Project(Vec2{e.Min.X, e.Min.Y})
	x1, y1 := cam.Project(Vec2{e.Max.X, e.Max.Y})
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	wpx := x1 - x0
	if lod == 0 {
		r := math.Max(1.6, math.Min(wpx/2, 5))
		if d.Class.Glow {
			cv.Disc(cx, cy, r, col)
		} else {
			cv.FillRect(cx-r, cy-r, cx+r, cy+r, col)
		}
		return
	}
	switch d.Class.Code {
	case clsPanel.Code:
		cv.FillRect(x0, y0, x1, y1, fade(fillOf(d.Class.Color), alpha))
		cv.Rect(x0, y0, x1, y1, col, 1.6)
		if lod == 2 {
			cv.Rect(x0+3, y0+3, x1-3, y1-3, fade(col, 0.6), 1)
			cv.Line(cx, y0+3, cx, y1-3, fade(col, 0.45), 1)
			cv.Line(x0+3, cy, x1-3, cy, fade(col, 0.45), 1)
		}
	case clsDown.Code:
		cv.Disc(cx, cy, wpx/2, fade(fillOf(d.Class.Color), alpha))
		cv.Ring(cx, cy, wpx/2, col, 1.6)
		if lod == 2 {
			cv.Ring(cx, cy, wpx/4, fade(col, 0.7), 1.2)
		}
	case clsLinear.Code:
		cv.FillRect(x0, y0, x1, y1, fade(withAlpha(d.Class.Color, 150), alpha))
		cv.Rect(x0, y0, x1, y1, col, 1.4)
		if lod == 2 {
			cv.Line(x0, cy, x1, cy, fade(col, 0.5), 1)
		}
	case clsSupply.Code:
		cv.FillRect(x0, y0, x1, y1, fade(fillOf(d.Class.Color), alpha))
		cv.Rect(x0, y0, x1, y1, col, 1.6)
		if lod == 2 {
			for k := 1; k <= 2; k++ {
				in := float64(k) * wpx / 6
				cv.Rect(x0+in, y0+in, x1-in, y1-in, fade(col, 0.65), 1.1)
			}
			cv.Line(x0, y0, x1, y1, fade(col, 0.4), 1)
			cv.Line(x1, y0, x0, y1, fade(col, 0.4), 1)
		}
	case clsSlot.Code:
		cv.FillRect(x0, y0, x1, y1, fade(withAlpha(d.Class.Color, 120), alpha))
		cv.Rect(x0, y0, x1, y1, col, 1.4)
		if lod == 2 {
			cv.Line(x0, (y0+y1)/2, x1, (y0+y1)/2, fade(col, 0.6), 1)
		}
	case clsReturn.Code:
		cv.FillRect(x0, y0, x1, y1, fade(fillOf(d.Class.Color), alpha))
		cv.Rect(x0, y0, x1, y1, col, 1.6)
		if lod == 2 {
			for i := 1; i < 5; i++ {
				y := y0 + (y1-y0)*float64(i)/5
				cv.Line(x0+2, y, x1-2, y, fade(col, 0.6), 1)
			}
		}
	case clsSprink.Code:
		cv.Ring(cx, cy, math.Max(wpx/2, 3), col, 1.5)
		cv.Disc(cx, cy, 1.8, col)
		if lod == 2 {
			cv.Line(cx-5, cy, cx+5, cy, fade(col, 0.7), 1)
			cv.Line(cx, cy-5, cx, cy+5, fade(col, 0.7), 1)
		}
	case clsSmoke.Code:
		cv.Ring(cx, cy, math.Max(wpx/2, 3), col, 1.5)
		if lod == 2 {
			cv.Ring(cx, cy, math.Max(wpx/4, 1.5), fade(col, 0.7), 1)
		}
	}
	// Solid anchor at the exact device position for non-luminaire classes:
	// a vent's location stays readable even inside a neighbor's highlight.
	if !d.Class.Glow {
		r := math.Max(2.5, math.Min(wpx*0.10, 6))
		cv.Disc(cx, cy, r, col)
	}
	if lod == 2 {
		lw := TextWidth(d.ID, 1)
		box := Rect{Vec2{cx + 4, cy + 4}, Vec2{cx + 4 + float64(lw) + 2, cy + 13}}
		if labels.try(box) {
			cv.FillRect(box.Min.X, box.Min.Y, box.Max.X, box.Max.Y, withAlpha(colBg, 190))
			cv.Text(int(cx)+5, int(cy)+5, d.ID, 1, fade(d.Class.Color, alpha))
		}
	}
}

// drawWireframe overlays crisp vector outlines + anchor crosses for every
// device, in classification colors, on top of the dimmed shaded pass.
func drawWireframe(cv *Canvas, s *Scene, cam Camera) {
	for _, d := range s.Devices {
		col := d.Class.Color
		e := d.Extent()
		x0, y0 := cam.Project(Vec2{e.Min.X, e.Min.Y})
		x1, y1 := cam.Project(Vec2{e.Max.X, e.Max.Y})
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		cx, cy := cam.Project(d.Pos)
		if d.Class.Code == clsDown.Code || d.Class.Code == clsSprink.Code ||
			d.Class.Code == clsSmoke.Code {
			cv.Ring(cx, cy, math.Max((x1-x0)/2, 3), col, 1.4)
		} else {
			cv.Rect(x0, y0, x1, y1, col, 1.4)
		}
		cv.Line(cx-4, cy, cx+4, cy, col, 1)
		cv.Line(cx, cy-4, cx, cy+4, col, 1)
	}
}
