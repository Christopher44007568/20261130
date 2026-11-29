package assembly

import "math"

func (p *Part) ExplodeVector() Vec2 {
	if p.Explode == 0 {
		return Vec2{}
	}
	return p.Axis.Normalize().Rotate(p.Rotation).Mul(p.Explode)
}

func (p *Part) ToWorld(local Vec2, exploded bool) Vec2 {
	w := local.Rotate(p.Rotation).Add(p.Center)
	if exploded {
		w = w.Add(p.ExplodeVector())
	}
	return w
}

func (p *Part) Polygon(exploded bool) []Vec2 {
	local := p.Shape.Outline()
	out := make([]Vec2, 0, len(local))
	for _, v := range local {
		out = append(out, p.ToWorld(v, exploded))
	}
	return out
}

func (p *Part) WorldCenter(exploded bool) Vec2 {
	return p.ToWorld(Vec2{}, exploded)
}

func (s Shape) Outline() []Vec2 {
	switch lower(s.Kind) {
	case "polygon":
		out := make([]Vec2, len(s.Points))
		copy(out, s.Points)
		return out
	case "rect":
		hw, hh := s.Width/2, s.Height/2
		return []Vec2{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
	case "circle":
		const steps = 40
		out := make([]Vec2, 0, steps)
		for i := 0; i < steps; i++ {
			a := 2 * math.Pi * float64(i) / steps
			out = append(out, Vec2{math.Cos(a) * s.Radius, math.Sin(a) * s.Radius})
		}
		return out
	case "gear":
		depth := s.ToothDepth
		if depth <= 0 {
			depth = s.Radius * 0.18
		}
		inner := s.Radius - depth
		step := 2 * math.Pi / float64(s.Teeth)
		out := make([]Vec2, 0, s.Teeth*4)
		for i := 0; i < s.Teeth; i++ {
			for _, sample := range []struct {
				at float64
				r  float64
			}{
				{0.00, s.Radius},
				{0.34, s.Radius},
				{0.50, inner},
				{0.84, inner},
			} {
				a := step*float64(i) + step*sample.at
				out = append(out, Vec2{math.Cos(a) * sample.r, math.Sin(a) * sample.r})
			}
		}
		return out
	default:
		return nil
	}
}

func lower(s string) string {
	out := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}

type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

func RectFromCenter(c Vec2, w, h float64) Rect {
	return Rect{c.X - w/2, c.Y - h/2, w, h}
}

func RectFromPoints(points []Vec2) Rect {
	if len(points) == 0 {
		return Rect{}
	}
	minX, maxX := points[0].X, points[0].X
	minY, maxY := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		minX = math.Min(minX, p.X)
		maxX = math.Max(maxX, p.X)
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}
	return Rect{minX, minY, maxX - minX, maxY - minY}
}

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) Center() Vec2    { return Vec2{r.X + r.W/2, r.Y + r.H/2} }

func (r Rect) Expand(n float64) Rect {
	return Rect{r.X - n, r.Y - n, r.W + 2*n, r.H + 2*n}
}

func (r Rect) Contains(p Vec2) bool {
	return p.X >= r.X && p.X <= r.Right() && p.Y >= r.Y && p.Y <= r.Bottom()
}

func (r Rect) ContainsRect(o Rect) bool {
	return o.X >= r.X && o.Y >= r.Y && o.Right() <= r.Right() && o.Bottom() <= r.Bottom()
}

func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.Right() && r.Right() > o.X && r.Y < o.Bottom() && r.Bottom() > o.Y
}

func (r Rect) IntersectsSegment(a, b Vec2) bool {
	if r.Contains(a) || r.Contains(b) {
		return true
	}
	corners := [4]Vec2{{r.X, r.Y}, {r.Right(), r.Y}, {r.Right(), r.Bottom()}, {r.X, r.Bottom()}}
	for i := 0; i < 4; i++ {
		if _, _, ok := segmentIntersection(a, b, corners[i], corners[(i+1)%4]); ok {
			return true
		}
	}
	return false
}

func (r Rect) IntersectsPolygon(poly []Vec2) bool {
	if len(poly) < 3 {
		return false
	}
	for _, p := range poly {
		if r.Contains(p) {
			return true
		}
	}
	corners := [4]Vec2{{r.X, r.Y}, {r.Right(), r.Y}, {r.Right(), r.Bottom()}, {r.X, r.Bottom()}}
	for _, c := range corners {
		if pointInPolygon(c, poly) {
			return true
		}
	}
	for i := range poly {
		if r.IntersectsSegment(poly[i], poly[(i+1)%len(poly)]) {
			return true
		}
	}
	return false
}

func (r Rect) NearestPoint(p Vec2) Vec2 {
	return Vec2{
		X: math.Max(r.X, math.Min(p.X, r.Right())),
		Y: math.Max(r.Y, math.Min(p.Y, r.Bottom())),
	}
}

func pointInPolygon(p Vec2, poly []Vec2) bool {
	inside := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.Y > p.Y) != (b.Y > p.Y) &&
			p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
	}
	return inside
}

func segmentIntersection(a, b, c, d Vec2) (float64, float64, bool) {
	r := b.Sub(a)
	s := d.Sub(c)
	den := cross(r, s)
	if math.Abs(den) < 1e-9 {
		return 0, 0, false
	}
	qp := c.Sub(a)
	t := cross(qp, s) / den
	u := cross(qp, r) / den
	ok := t >= -1e-9 && t <= 1+1e-9 && u >= -1e-9 && u <= 1+1e-9
	return t, u, ok
}

func cross(a, b Vec2) float64 { return a.X*b.Y - a.Y*b.X }

func segmentIntersectsPolygon(a, b Vec2, poly []Vec2) bool {
	if pointInPolygon(a, poly) || pointInPolygon(b, poly) {
		return true
	}
	for i := range poly {
		if _, _, ok := segmentIntersection(a, b, poly[i], poly[(i+1)%len(poly)]); ok {
			return true
		}
	}
	return false
}

// rayPolygon returns the nearest positive ray/polygon intersection distance.
func rayPolygon(origin, direction Vec2, poly []Vec2) (float64, bool) {
	dir := direction.Normalize()
	if dir.IsZero() {
		return 0, false
	}
	best := math.Inf(1)
	found := false
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		edge := b.Sub(a)
		den := cross(dir, edge)
		if math.Abs(den) < 1e-9 {
			continue
		}
		qp := a.Sub(origin)
		t := cross(qp, edge) / den
		u := cross(qp, dir) / den
		if t >= 0 && u >= -1e-9 && u <= 1+1e-9 && t < best {
			best = t
			found = true
		}
	}
	return best, found
}

func polygonCentroid(poly []Vec2) Vec2 {
	if len(poly) == 0 {
		return Vec2{}
	}
	var c Vec2
	for _, p := range poly {
		c = c.Add(p)
	}
	return c.Mul(1 / float64(len(poly)))
}

func closestPointOnSegment(p, a, b Vec2) Vec2 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den < 1e-12 {
		return a
	}
	t := p.Sub(a).Dot(ab) / den
	t = math.Max(0, math.Min(1, t))
	return a.Add(ab.Mul(t))
}

func closestPointOnPolygon(p Vec2, poly []Vec2) Vec2 {
	best := Vec2{}
	bestDist := math.Inf(1)
	for i := range poly {
		c := closestPointOnSegment(p, poly[i], poly[(i+1)%len(poly)])
		if d := p.Distance(c); d < bestDist {
			bestDist = d
			best = c
		}
	}
	return best
}

func pointSegmentDistance(p, a, b Vec2) float64 {
	return p.Distance(closestPointOnSegment(p, a, b))
}

func segmentRectNearDistance(a, b Vec2, r Rect) float64 {
	if r.IntersectsSegment(a, b) {
		return 0
	}
	d := math.Inf(1)
	d = math.Min(d, pointSegmentDistance(Vec2{r.X, r.Y}, a, b))
	d = math.Min(d, pointSegmentDistance(Vec2{r.Right(), r.Y}, a, b))
	d = math.Min(d, pointSegmentDistance(Vec2{r.Right(), r.Bottom()}, a, b))
	d = math.Min(d, pointSegmentDistance(Vec2{r.X, r.Bottom()}, a, b))
	return d
}
