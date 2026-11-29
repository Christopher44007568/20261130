package main

import "math"

const eps = 1e-9

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (p Point) Add(q Point) Point        { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) Sub(q Point) Point        { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Scale(s float64) Point    { return Point{p.X * s, p.Y * s} }
func (p Point) Dot(q Point) float64      { return p.X*q.X + p.Y*q.Y }
func (p Point) Cross(q Point) float64    { return p.X*q.Y - p.Y*q.X }
func (p Point) Length() float64          { return math.Hypot(p.X, p.Y) }
func (p Point) Distance(q Point) float64 { return p.Sub(q).Length() }

func (p Point) Unit() Point {
	d := p.Length()
	if d < eps {
		return Point{}
	}
	return p.Scale(1 / d)
}

func polar(origin Point, length, degrees float64) Point {
	r := degrees * math.Pi / 180
	return Point{origin.X + length*math.Cos(r), origin.Y + length*math.Sin(r)}
}

func normalizeDeg(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg > 180 {
		deg -= 360
	}
	if deg <= -180 {
		deg += 360
	}
	return deg
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

type Rect struct {
	Min Point `json:"min"`
	Max Point `json:"max"`
}

func (r Rect) Width() float64  { return r.Max.X - r.Min.X }
func (r Rect) Height() float64 { return r.Max.Y - r.Min.Y }
func (r Rect) Center() Point {
	return Point{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2}
}

func (r Rect) Inset(d float64) Rect {
	return Rect{
		Min: Point{r.Min.X + d, r.Min.Y + d},
		Max: Point{r.Max.X - d, r.Max.Y - d},
	}
}

func (r Rect) Contains(p Point) bool {
	return p.X >= r.Min.X && p.X <= r.Max.X && p.Y >= r.Min.Y && p.Y <= r.Max.Y
}

func (r Rect) Expanded(d float64) Rect {
	return Rect{
		Min: Point{r.Min.X - d, r.Min.Y - d},
		Max: Point{r.Max.X + d, r.Max.Y + d},
	}
}

func pointSegmentDistance(p, a, b Point) float64 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den < eps {
		return p.Distance(a)
	}
	t := clamp(p.Sub(a).Dot(ab)/den, 0, 1)
	return p.Distance(a.Add(ab.Scale(t)))
}

func segmentDistance(a, b, c, d Point) float64 {
	if segmentsIntersect(a, b, c, d) {
		return 0
	}
	return math.Min(
		math.Min(pointSegmentDistance(a, c, d), pointSegmentDistance(b, c, d)),
		math.Min(pointSegmentDistance(c, a, b), pointSegmentDistance(d, a, b)),
	)
}

func segmentsIntersect(a, b, c, d Point) bool {
	o1 := b.Sub(a).Cross(c.Sub(a))
	o2 := b.Sub(a).Cross(d.Sub(a))
	o3 := d.Sub(c).Cross(a.Sub(c))
	o4 := d.Sub(c).Cross(b.Sub(c))
	return (o1 > eps && o2 < -eps || o1 < -eps && o2 > eps) &&
		(o3 > eps && o4 < -eps || o3 < -eps && o4 > eps)
}

func rectEdges(r Rect) [][2]Point {
	return [][2]Point{
		{r.Min, Point{r.Max.X, r.Min.Y}},
		{Point{r.Max.X, r.Min.Y}, r.Max},
		{r.Max, Point{r.Min.X, r.Max.Y}},
		{Point{r.Min.X, r.Max.Y}, r.Min},
	}
}

func segmentRectDistance(a, b Point, r Rect) float64 {
	if r.Contains(a) || r.Contains(b) {
		return 0
	}
	best := math.Inf(1)
	for _, edge := range rectEdges(r) {
		best = math.Min(best, segmentDistance(a, b, edge[0], edge[1]))
	}
	return best
}

func segmentCircleDistance(a, b Point, center Point, radius float64) float64 {
	return math.Max(0, pointSegmentDistance(center, a, b)-radius)
}
