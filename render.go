package main

import "math"

// renderOptions controls one render pass.
type renderOptions struct {
	Title     string
	Wireframe bool // dim base + crisp vector overlay
	SS        int  // supersampling factor
}

var (
	colBg       = rgb(18, 20, 26)
	colCeiling  = rgb(34, 38, 48)
	colGrid     = withAlpha(rgb(120, 140, 170), 28)
	colBeam     = withAlpha(rgb(150, 160, 180), 70)
	colColumn   = rgb(58, 64, 78)
	colOutline  = rgb(200, 208, 220)
	colGlowWarm = RGBA{255, 190, 90, 255}
)

// renderView draws the whole scene through cam and returns the final image.
func renderView(s *Scene, cam Camera, opt renderOptions) *Canvas {
	ss := opt.SS
	if ss < 1 {
		ss = 1
	}
	hi := cam
	hi.W, hi.H, hi.Scale = cam.W*ss, cam.H*ss, cam.Scale*float64(ss)
	cv := NewCanvas(hi.W, hi.H, colBg)
	// Detail level follows the *final* image scale, not the supersampled one.
	lod := cam.LOD()

	drawCeiling(cv, s, hi)
	if opt.Wireframe {
		drawDevicesShaded(cv, s, hi, lod, 0.35)
		drawWireframe(cv, s, hi)
	} else {
		drawGlow(cv, s, hi)
		drawDevicesShaded(cv, s, hi, lod, 1.0)
	}
	out := cv
	if ss > 1 {
		out = Downsample(cv, ss)
	}
	drawHUD(out, s, cam, opt)
	return out
}

func drawCeiling(cv *Canvas, s *Scene, cam Camera) {
	// Ceiling slab.
	poly := make([][2]float64, len(s.Outline))
	for i, p := range s.Outline {
		x, y := cam.Project(p)
		poly[i] = [2]float64{x, y}
	}
	cv.FillPoly(poly, colCeiling)
	// Metric grid (1 m).
	b := s.Bounds()
	for gx := math.Floor(b.Min.X); gx <= b.Max.X; gx++ {
		x0, y0 := cam.Project(Vec2{gx, b.Min.Y})
		x1, y1 := cam.Project(Vec2{gx, b.Max.Y})
		cv.Line(x0, y0, x1, y1, colGrid, 1)
	}
	for gy := math.Floor(b.Min.Y); gy <= b.Max.Y; gy++ {
		x0, y0 := cam.Project(Vec2{b.Min.X, gy})
		x1, y1 := cam.Project(Vec2{b.Max.X, gy})
		cv.Line(x0, y0, x1, y1, colGrid, 1)
	}
	// Re-stamp slab edge, beams and columns above the grid.
	cv.Polyline(cam, s.Outline, colOutline, 2, true)
	for _, bm := range s.Beams {
		cv.Polyline(cam, []Vec2{bm[0], bm[1]}, colBeam, 3, false)
	}
	for _, c := range s.Columns {
		x0, y0 := cam.Project(c.Min)
		x1, y1 := cam.Project(c.Max)
		cv.FillRect(math.Min(x0, x1), math.Min(y0, y1),
			math.Max(x0, x1), math.Max(y0, y1), colColumn)
		cv.Rect(math.Min(x0, x1), math.Min(y0, y1),
			math.Max(x0, x1), math.Max(y0, y1), colOutline, 1.5)
	}
}

// drawGlow accumulates luminaire highlights on a layer *below* the device
// glyphs. Contributions are capped and are never deposited inside the
// footprint of a non-luminaire device, so a highlight can never cover or
// shift the perceived position of a vent.
func drawGlow(cv *Canvas, s *Scene, cam Camera) {
	vents := make([]Rect, 0, len(s.Devices))
	for _, d := range s.Devices {
		if !d.Class.Glow {
			vents = append(vents, d.Extent().Inflate(0.03))
		}
	}
	for _, d := range s.Devices {
		if !d.Class.Glow {
			continue
		}
		radius := 0.55
		strength := 0.16
		if d.Class.Code == clsDown.Code {
			radius, strength = 0.34, 0.13
		}
		if d.Class.Code == clsLinear.Code {
			radius, strength = 0.40, 0.10
		}
		cx, cy := cam.Project(d.Pos)
		pr := radius * cam.Scale
		for y := int(cy - pr); y <= int(cy+pr); y++ {
			for x := int(cx - pr); x <= int(cx+pr); x++ {
				dx := (float64(x) - cx) / pr
				dy := (float64(y) - cy) / pr
				d2 := dx*dx + dy*dy
				if d2 > 1 {
					continue
				}
				// Keep glow out of vent footprints (screen-space test).
				wp := cam.Unproject(float64(x), float64(y))
				blocked := false
				for _, v := range vents {
					if v.Contains(wp) {
						blocked = true
						break
					}
				}
				if blocked {
					continue
				}
				fall := (1 - d2) * (1 - d2)
				cv.Add(x, y, colGlowWarm, strength*fall)
			}
		}
	}
}
