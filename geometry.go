package main

import "math"

// Vec2 is a point or vector in screen or map space. The map uses the same
// y-down convention as image.RGBA.
type Vec2 struct {
	X float64
	Y float64
}

func (a Vec2) Add(b Vec2) Vec2         { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2         { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Mul(s float64) Vec2      { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Dot(b Vec2) float64      { return a.X*b.X + a.Y*b.Y }
func (a Vec2) Length() float64         { return math.Hypot(a.X, a.Y) }
func (a Vec2) Angle() float64          { return math.Atan2(a.Y, a.X) }
func (a Vec2) Scale(x, y float64) Vec2 { return Vec2{a.X * x, a.Y * y} }

func (a Vec2) Unit() Vec2 {
	n := a.Length()
	if n < 1e-12 {
		return Vec2{X: 1}
	}
	return Vec2{a.X / n, a.Y / n}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// Polygon is a closed simple polygon. Land silhouettes in this demo have no
// holes, which keeps both hit testing and distance queries straightforward.
type Polygon struct {
	Points []Vec2
}

func (p Polygon) contains(q Vec2) bool {
	inside := false
	for i, j := 0, len(p.Points)-1; i < len(p.Points); j, i = i, i+1 {
		a, b := p.Points[i], p.Points[j]
		crosses := (a.Y > q.Y) != (b.Y > q.Y)
		if crosses && q.X < (b.X-a.X)*(q.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
	}
	return inside
}

func (p Polygon) distanceToEdge(q Vec2) float64 {
	best := math.Inf(1)
	for i, j := 0, len(p.Points)-1; i < len(p.Points); j, i = i, i+1 {
		d := distanceToSegment(q, p.Points[j], p.Points[i])
		if d < best {
			best = d
		}
	}
	return best
}

func distanceToSegment(p, a, b Vec2) float64 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den < 1e-12 {
		return p.Sub(a).Length()
	}
	t := clamp(p.Sub(a).Dot(ab)/den, 0, 1)
	return p.Sub(a.Add(ab.Mul(t))).Length()
}

// Land is a union of polygon silhouettes. SignedClearance is positive in
// water and zero/negative on land.
type Land struct {
	Polygons []Polygon
}

func (l Land) Contains(q Vec2) bool {
	for _, p := range l.Polygons {
		if p.contains(q) {
			return true
		}
	}
	return false
}

func (l Land) SignedClearance(q Vec2) float64 {
	best := math.Inf(1)
	for _, p := range l.Polygons {
		d := p.distanceToEdge(q)
		if p.contains(q) {
			if d < best {
				best = -d
			}
		} else if d < best {
			best = d
		}
	}
	if math.IsInf(best, 1) {
		return 1e9
	}
	return best
}

// SegmentPoints returns evenly spaced points along a segment, including both
// ends. It is used by the collision sampler and by tests.
func SegmentPoints(a, b Vec2, n int) []Vec2 {
	if n < 2 {
		n = 2
	}
	out := make([]Vec2, n)
	for i := range out {
		t := float64(i) / float64(n-1)
		out[i] = Vec2{X: lerp(a.X, b.X, t), Y: lerp(a.Y, b.Y, t)}
	}
	return out
}
