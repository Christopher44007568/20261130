package main

import "math"

// Point is a 2D coordinate in world space (y grows downward, matching SVG).
type Point struct{ X, Y float64 }

// Polygon is a closed ring of points (last point implicitly connects to first).
type Polygon []Point

// Polyline is an open chain of points.
type Polyline []Point

func add(a, b Point) Point         { return Point{a.X + b.X, a.Y + b.Y} }
func sub(a, b Point) Point         { return Point{a.X - b.X, a.Y - b.Y} }
func mul(a Point, s float64) Point { return Point{a.X * s, a.Y * s} }

func dist2(a, b Point) float64 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// camera maps world coordinates to screen pixels.
type camera struct {
	scale float64
	cx    float64 // world centre
	cy    float64
	w     float64 // viewport
	h     float64
}

func fitCamera(min, max Point, w, h, margin float64) camera {
	bw := max.X - min.X
	bh := max.Y - min.Y
	s := (w - 2*margin) / bw
	if (h-2*margin)/bh < s {
		s = (h - 2*margin) / bh
	}
	return camera{scale: s, cx: (min.X + max.X) / 2, cy: (min.Y + max.Y) / 2, w: w, h: h}
}

func (c camera) toScreen(p Point) Point {
	return Point{(p.X-c.cx)*c.scale + c.w/2, (p.Y-c.cy)*c.scale + c.h/2}
}

func (c camera) toWorld(p Point) Point {
	return Point{(p.X-c.w/2)/c.scale + c.cx, (p.Y-c.h/2)/c.scale + c.cy}
}

// bbox returns the axis-aligned bounding box of a polygon.
func bbox(poly Polygon) (min, max Point) {
	min = Point{math.Inf(1), math.Inf(1)}
	max = Point{math.Inf(-1), math.Inf(-1)}
	for _, p := range poly {
		min.X = math.Min(min.X, p.X)
		min.Y = math.Min(min.Y, p.Y)
		max.X = math.Max(max.X, p.X)
		max.Y = math.Max(max.Y, p.Y)
	}
	return min, max
}

// centroid returns the area-weighted centroid of a polygon.
func centroid(poly Polygon) Point {
	var cx, cy, area float64
	n := len(poly)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		cross := poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
		area += cross
		cx += (poly[i].X + poly[j].X) * cross
		cy += (poly[i].Y + poly[j].Y) * cross
	}
	if math.Abs(area) < 1e-9 {
		return poly[0]
	}
	area *= 0.5
	return Point{cx / (6 * area), cy / (6 * area)}
}

// pointInPolygon uses the even-odd ray cast with a half-open edge rule so a
// point on a shared edge belongs to exactly one of two adjacent polygons.
func pointInPolygon(p Point, poly Polygon) bool {
	inside := false
	n := len(poly)
	j := n - 1
	for i := 0; i < n; i++ {
		if (poly[i].Y > p.Y) != (poly[j].Y > p.Y) {
			xint := (poly[j].X-poly[i].X)*(p.Y-poly[i].Y)/(poly[j].Y-poly[i].Y) + poly[i].X
			if p.X < xint {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// clipHalfPlane keeps the part of poly closer to seed a than to seed b
// (Sutherland-Hodgman against the perpendicular bisector of a and b).
func clipHalfPlane(poly Polygon, a, b Point) Polygon {
	var out Polygon
	n := len(poly)
	if n == 0 {
		return out
	}
	inside := func(p Point) float64 { return dist2(p, a) - dist2(p, b) }
	for i := 0; i < n; i++ {
		cur := poly[i]
		prev := poly[(i+n-1)%n]
		dCur, dPrev := inside(cur), inside(prev)
		if dCur <= 0 {
			if dPrev > 0 {
				t := dPrev / (dPrev - dCur)
				out = append(out, add(prev, mul(sub(cur, prev), t)))
			}
			out = append(out, cur)
		} else if dPrev <= 0 {
			t := dPrev / (dPrev - dCur)
			out = append(out, add(prev, mul(sub(cur, prev), t)))
		}
	}
	return out
}

// voronoiCell clips the bounding polygon by the bisectors of seed against
// every other seed, producing a cell whose edges are shared exactly with its
// neighbours (identical vertex coordinates on both sides).
func voronoiCell(bound Polygon, seed Point, seeds []Point) Polygon {
	cell := bound
	for _, other := range seeds {
		if other == seed {
			continue
		}
		cell = clipHalfPlane(cell, seed, other)
		if len(cell) == 0 {
			break
		}
	}
	return cell
}

// resample densifies a polyline so no segment is longer than step.
func resample(line Polyline, step float64) Polyline {
	if len(line) < 2 {
		return line
	}
	out := Polyline{line[0]}
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		d := math.Sqrt(dist2(a, b))
		n := int(math.Ceil(d / step))
		for k := 1; k <= n; k++ {
			out = append(out, add(a, mul(sub(b, a), float64(k)/float64(n))))
		}
	}
	return out
}

// clipLineToPolygon keeps the runs of a polyline that lie inside poly.
func clipLineToPolygon(line Polyline, poly Polygon, step float64) []Polyline {
	dense := resample(line, step)
	var runs []Polyline
	var cur Polyline
	for _, p := range dense {
		if pointInPolygon(p, poly) {
			cur = append(cur, p)
		} else if len(cur) > 1 {
			runs = append(runs, cur)
			cur = nil
		} else {
			cur = nil
		}
	}
	if len(cur) > 1 {
		runs = append(runs, cur)
	}
	return runs
}
