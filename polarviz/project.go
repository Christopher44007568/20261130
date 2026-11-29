package main

import "math"

// XY is a point in projected (map) space, in degrees-like units.
type XY struct {
	X, Y float64
}

// Projection converts a geographic point to map coordinates. ok is false
// when the point falls outside the projection's valid domain (for polar
// stereographic: beyond the boundary parallel, where the map is clipped).
type Projection interface {
	Forward(p GeoPt) (xy XY, ok bool)
}

// Equirectangular is the plate carrée projection: x = lon, y = -lat.
// It is the "before" view in which naive polylines tear at the antimeridian.
type Equirectangular struct{}

func (Equirectangular) Forward(p GeoPt) (XY, bool) {
	// Normalise to (-180, 180] so the antimeridian itself is stable:
	// both +180 and -180 map to +180, the same map edge.
	m := math.Mod(180-p.Lon, 360)
	if m < 0 {
		m += 360
	}
	lon := 180 - m
	lat := p.Lat
	if lat > 90 {
		lat = 90
	}
	if lat < -90 {
		lat = -90
	}
	return XY{X: lon, Y: -lat}, true
}

// PolarStereo is an azimuthal stereographic projection centred on a pole.
// Meridians converge exactly at the pole (map centre); the opposite
// hemisphere is cut off at the boundary parallel LatEdge, which is the
// "boundary fallback" domain limit: points beyond it report ok=false.
type PolarStereo struct {
	North   bool    // true: centred on +90, false: centred on -90
	LatEdge float64 // boundary parallel, e.g. 15 means show lat >= 15 (north)
	Lon0    float64 // longitude pointing up on the map
}

func (ps PolarStereo) Forward(p GeoPt) (XY, bool) {
	lat := p.Lat
	if lat > 90 {
		lat = 90
	}
	if lat < -90 {
		lat = -90
	}
	if ps.North && lat < ps.LatEdge-1e-9 {
		return XY{}, false
	}
	if !ps.North && lat > -ps.LatEdge+1e-9 {
		return XY{}, false
	}
	phi := lat * deg
	lam := (p.Lon - ps.Lon0) * deg
	var k float64
	if ps.North {
		k = 2 / (1 + math.Sin(phi))
	} else {
		k = 2 / (1 - math.Sin(phi))
	}
	r := k * math.Cos(phi)
	// Screen y grows downward; longitude 0 (relative to Lon0) points up.
	// Viewed from outside the globe, east longitude runs counter-
	// clockwise around the north pole and clockwise around the south
	// pole, hence the mirrored x sign.
	x := r * math.Sin(lam)
	if ps.North {
		x = -x
	}
	y := -r * math.Cos(lam)
	return XY{X: x * rad, Y: y * rad}, true
}

// EdgeRadius returns the projected radius of the boundary parallel,
// used to draw the boundary circle.
func (ps PolarStereo) EdgeRadius() float64 {
	phi := ps.LatEdge * deg
	return 2 * math.Cos(phi) / (1 + math.Sin(phi)) * rad
}

// ClipPolyline projects a geographic polyline and applies boundary
// fallback: whenever the projected curve leaves the valid domain, the run
// is terminated at the boundary (found by bisection along the segment) and
// resumed where it re-enters. Returns one or more projected runs.
func ClipPolyline(proj Projection, line []GeoPt) [][]XY {
	var runs [][]XY
	var cur []XY
	var prev GeoPt
	var prevXY XY
	prevOK := false
	flush := func() {
		if len(cur) > 1 {
			runs = append(runs, cur)
		}
		cur = nil
	}
	for i, p := range line {
		xy, ok := proj.Forward(p)
		if ok {
			if !prevOK && i > 0 {
				// Re-entering: prepend the boundary crossing point.
				entry := bisectBoundary(proj, prev, p)
				if exy, eok := proj.Forward(entry); eok {
					cur = append(cur, exy)
				}
			}
			cur = append(cur, xy)
		} else if prevOK {
			// Leaving the domain: fall back to the boundary point.
			exit := bisectBoundary(proj, p, prev)
			if exy, eok := proj.Forward(exit); eok {
				cur = append(cur, exy)
			}
			flush()
		}
		prev, prevXY, prevOK = p, xy, ok
		_ = prevXY
	}
	flush()
	return runs
}

// bisectBoundary finds the point along the segment outside->inside where
// the projection becomes valid, by bisection in geographic space.
func bisectBoundary(proj Projection, outside, inside GeoPt) GeoPt {
	a, b := outside, inside
	for i := 0; i < 40; i++ {
		m := GeoPt{Lon: (a.Lon + b.Lon) / 2, Lat: (a.Lat + b.Lat) / 2}
		if _, ok := proj.Forward(m); ok {
			b = m
		} else {
			a = m
		}
	}
	return b
}

// ClipPolygonLat cuts a geographic polygon to the valid latitude band of a
// polar view (linear interpolation along edges in lon/lat space, which is
// exact for the boundary parallel itself). keepAbove selects lat >= edge.
func ClipPolygonLat(poly []GeoPt, edge float64, keepAbove bool) []GeoPt {
	inside := func(p GeoPt) bool {
		if keepAbove {
			return p.Lat >= edge
		}
		return p.Lat <= edge
	}
	var out []GeoPt
	n := len(poly)
	for i := 0; i < n; i++ {
		a := poly[i]
		b := poly[(i+1)%n]
		ain, bin := inside(a), inside(b)
		if ain {
			out = append(out, a)
		}
		if ain != bin {
			t := (edge - a.Lat) / (b.Lat - a.Lat)
			out = append(out, GeoPt{
				Lon: a.Lon + t*(b.Lon-a.Lon),
				Lat: edge,
			})
		}
	}
	return out
}
