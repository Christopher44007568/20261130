package main

import (
	"image/color"
)

var (
	colOcean     = color.RGBA{18, 42, 76, 255}
	colLand      = color.RGBA{196, 188, 160, 255}
	colGraticule = color.RGBA{90, 120, 160, 255}
	colBoundary  = color.RGBA{150, 170, 200, 255}
	colRoute     = color.RGBA{235, 90, 60, 255}
	colPole      = color.RGBA{255, 220, 90, 255}
)

// RenderGlobal draws the equirectangular comparison view. Land polygons
// are rendered with wrapped copies (lon +-360) so rings that cross the
// antimeridian (Antarctica) fill seamlessly; lines are split at the
// antimeridian in geographic space before projection.
func RenderGlobal(path string) error {
	const W, H = 1440, 720
	c := NewCanvas(W, H, colOcean)
	sx := float64(W) / 360
	sy := float64(H) / 180
	toPix := func(x, y float64) XY {
		return XY{X: (x + 180) * sx, Y: (y + 90) * sy}
	}
	// Land: unwrapped linear projection, three horizontal copies.
	for _, p := range Coastlines {
		for _, shift := range []float64{-360, 0, 360} {
			pts := make([]XY, len(p))
			for i, g := range p {
				pts[i] = toPix(g.Lon+shift, -g.Lat)
			}
			c.FillPolygon(pts, colLand)
		}
	}
	// Graticule: split at the antimeridian, then draw each run with
	// unwrapped longitude (plus wrapped copies) so no segment ever
	// jumps across the map.
	meridians, parallels := Graticule(30, 30, 2)
	for _, line := range append(meridians, parallels...) {
		for _, run := range SplitAntimeridian(line) {
			for _, shift := range []float64{-360, 0, 360} {
				pts := make([]XY, len(run))
				for i, g := range run {
					pts[i] = toPix(g.Lon+shift, -g.Lat)
				}
				c.Polyline(pts, 1, colGraticule)
			}
		}
	}
	// Routes: great-circle sampling + antimeridian split. No streaks.
	for _, r := range Routes {
		gc := GreatCircle(r.A, r.B, 1)
		for _, run := range SplitAntimeridian(gc) {
			for _, shift := range []float64{-360, 0, 360} {
				pts := make([]XY, len(run))
				for i, g := range run {
					pts[i] = toPix(g.Lon+shift, -g.Lat)
				}
				c.Polyline(pts, 3, colRoute)
			}
		}
		for _, g := range []GeoPt{r.A, r.B} {
			xy, _ := Equirectangular{}.Forward(g)
			p := toPix(xy.X, xy.Y)
			c.Disk(p.X, p.Y, 4, colPole)
		}
	}
	return c.SavePNG(path)
}

// RenderPolar draws an azimuthal stereographic view centred on a pole.
// Coastlines are clipped to the visible latitude band (boundary fallback
// for fills); lines that leave the domain are cut at the boundary circle
// by bisection (boundary fallback for strokes). Meridians converge at the
// exact pole point.
func RenderPolar(path string, north bool) error {
	const W, H = 1000, 1000
	const latEdge = 15.0
	c := NewCanvas(W, H, colOcean)
	proj := PolarStereo{North: north, LatEdge: latEdge}
	R := proj.EdgeRadius()
	scale := (float64(W)/2 - 20) / R
	cx, cy := float64(W)/2, float64(H)/2
	toPix := func(xy XY) XY {
		return XY{X: cx + xy.X*scale, Y: cy + xy.Y*scale}
	}
	// Land: clip polygons to the visible band, then project and fill.
	for _, p := range Coastlines {
		var clipped []GeoPt
		if north {
			clipped = ClipPolygonLat(p, latEdge, true)
		} else {
			clipped = ClipPolygonLat(p, -latEdge, false)
		}
		if len(clipped) < 3 {
			continue
		}
		pts := make([]XY, 0, len(clipped))
		for _, g := range clipped {
			if xy, ok := proj.Forward(g); ok {
				pts = append(pts, toPix(xy))
			}
		}
		if len(pts) >= 3 {
			c.FillPolygon(pts, colLand)
		}
	}
	// Graticule with boundary fallback on strokes.
	meridians, parallels := Graticule(30, 15, 1)
	for _, line := range append(meridians, parallels...) {
		for _, run := range ClipPolyline(proj, line) {
			pts := make([]XY, len(run))
			for i, xy := range run {
				pts[i] = toPix(xy)
			}
			c.Polyline(pts, 1, colGraticule)
		}
	}
	// Routes: great circles clipped to the visible cap.
	for _, r := range Routes {
		gc := GreatCircle(r.A, r.B, 1)
		for _, run := range ClipPolyline(proj, gc) {
			pts := make([]XY, len(run))
			for i, xy := range run {
				pts[i] = toPix(xy)
			}
			c.Polyline(pts, 3, colRoute)
		}
		for _, g := range []GeoPt{r.A, r.B} {
			if xy, ok := proj.Forward(g); ok {
				p := toPix(xy)
				c.Disk(p.X, p.Y, 4, colPole)
			}
		}
	}
	// Boundary circle and the converged pole marker.
	c.Circle(cx, cy, R*scale, 2, colBoundary)
	c.Disk(cx, cy, 4, colPole)
	return c.SavePNG(path)
}
