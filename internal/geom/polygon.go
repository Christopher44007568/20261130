package geom

import "math"

// Polygon is a simple, counter-clockwise (or clockwise) closed vertex ring
// without a repeated closing point.
type Polygon []Vec2

// Edges returns the polygon edges as point pairs.
func (p Polygon) Edges() [][2]Vec2 {
	n := len(p)
	edges := make([][2]Vec2, n)
	for i := range p {
		edges[i] = [2]Vec2{p[i], p[(i+1)%n]}
	}
	return edges
}

// SignedArea is positive for a counter-clockwise ring.
func (p Polygon) SignedArea() float64 {
	var a float64
	for i := range p {
		b := p[(i+1)%len(p)]
		a += p[i].Cross(b)
	}
	return a / 2
}

// Area returns the absolute polygon area.
func (p Polygon) Area() float64 { return math.Abs(p.SignedArea()) }

// Bounds returns the axis-aligned bounding box (min, max).
func (p Polygon) Bounds() (Vec2, Vec2) {
	min := p[0]
	max := p[0]
	for _, q := range p[1:] {
		min = V(math.Min(min.X, q.X), math.Min(min.Y, q.Y))
		max = V(math.Max(max.X, q.X), math.Max(max.Y, q.Y))
	}
	return min, max
}

// Contains reports whether q is inside or on the boundary of the polygon.
func (p Polygon) Contains(q Vec2) bool {
	inside := false
	n := len(p)
	for i, a := range p {
		b := p[(i+1)%n]
		if PointOnSegment(q, a, b) {
			return true
		}
		if (a.Y > q.Y) != (b.Y > q.Y) {
			x := a.X + (b.X-a.X)*(q.Y-a.Y)/(b.Y-a.Y)
			if q.X < x {
				inside = !inside
			}
		}
	}
	return inside
}

// PointOnSegment reports whether q lies on segment ab.
func PointOnSegment(q, a, b Vec2) bool {
	cross := b.Sub(a).Cross(q.Sub(a))
	if math.Abs(cross) > Eps {
		return false
	}
	return math.Min(a.X, b.X)-Eps <= q.X && q.X <= math.Max(a.X, b.X)+Eps &&
		math.Min(a.Y, b.Y)-Eps <= q.Y && q.Y <= math.Max(a.Y, b.Y)+Eps
}

// PointSegmentDistance returns the minimum distance from q to segment ab.
func PointSegmentDistance(q, a, b Vec2) float64 {
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	if l2 <= Eps {
		return Dist(q, a)
	}
	t := Clamp(q.Sub(a).Dot(ab)/l2, 0, 1)
	return Dist(q, a.Add(ab.Scale(t)))
}

// BoundaryDistance returns the distance from q to the polygon boundary.
func (p Polygon) BoundaryDistance(q Vec2) float64 {
	d := math.Inf(1)
	for _, e := range p.Edges() {
		d = math.Min(d, PointSegmentDistance(q, e[0], e[1]))
	}
	return d
}

// SegmentsIntersect reports whether closed segments ab and cd share a point.
func SegmentsIntersect(a, b, c, d Vec2) bool {
	if PointOnSegment(c, a, b) || PointOnSegment(d, a, b) ||
		PointOnSegment(a, c, d) || PointOnSegment(b, c, d) {
		return true
	}
	r := b.Sub(a)
	s := d.Sub(c)
	den := r.Cross(s)
	if math.Abs(den) <= Eps {
		return false
	}
	t := c.Sub(a).Cross(s) / den
	u := c.Sub(a).Cross(r) / den
	return t > 0 && t < 1 && u > 0 && u < 1
}

// Intersects reports whether two convex polygons overlap (touch counts).
func Intersects(a, b Polygon) bool {
	for _, poly := range []Polygon{a, b} {
		for _, e := range poly.Edges() {
			axis := e[1].Sub(e[0]).Perp()
			amin, amax := project(a, axis)
			bmin, bmax := project(b, axis)
			if amax < bmin-Eps || bmax < amin-Eps {
				return false
			}
		}
	}
	return true
}

func project(p Polygon, axis Vec2) (min, max float64) {
	min = math.Inf(1)
	max = math.Inf(-1)
	for _, q := range p {
		v := q.Dot(axis)
		min = math.Min(min, v)
		max = math.Max(max, v)
	}
	return min, max
}

// Penetration returns the minimum translation distance needed to push a out of
// b along a separating axis; the vector points from b toward a. Zero means no
// overlap.
func Penetration(a, b Polygon) Vec2 {
	best := math.Inf(1)
	var bestAxis Vec2
	for _, poly := range []Polygon{a, b} {
		for _, e := range poly.Edges() {
			axis := e[1].Sub(e[0]).Perp().Norm()
			amin, amax := project(a, axis)
			bmin, bmax := project(b, axis)
			overlap := math.Min(amax, bmax) - math.Max(amin, bmin)
			if overlap < -Eps {
				return Vec2{}
			}
			if overlap < best {
				best = overlap
				bestAxis = axis
			}
		}
	}
	centerA := centroid(a)
	centerB := centroid(b)
	if centerA.Sub(centerB).Dot(bestAxis) < 0 {
		bestAxis = bestAxis.Scale(-1)
	}
	return bestAxis.Scale(best)
}

func centroid(p Polygon) Vec2 {
	var c Vec2
	for _, q := range p {
		c = c.Add(q)
	}
	return c.Scale(1 / float64(len(p)))
}
