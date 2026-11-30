package geom

import "math"

// Sector is a circular sector (pie wedge) centred at Apex. Angle0 and Angle1
// are signed absolute angles in radians; the wedge is the arc between them in
// the given direction, spanning at most Pi.
type Sector struct {
	Apex   Vec2
	Radius float64
	Angle0 float64
	Angle1 float64
}

// NewSector builds a sector from signed degree angles, preserving the sweep
// direction. The magnitude between the two angles must be at most 180 degrees.
func NewSector(apex Vec2, radius, angle0Deg, angle1Deg float64) Sector {
	return Sector{
		Apex:   apex,
		Radius: radius,
		Angle0: RadSigned(angle0Deg),
		Angle1: RadSigned(angle1Deg),
	}
}

func (s Sector) ccw() bool { return s.Angle1 >= s.Angle0 }

// CCW reports whether the sector sweeps counter-clockwise.
func (s Sector) CCW() bool { return s.ccw() }

// Span returns the absolute angular magnitude in radians.
func (s Sector) Span() float64 {
	if s.ccw() {
		return s.Angle1 - s.Angle0
	}
	return s.Angle0 - s.Angle1
}

// ContainsAngle reports whether the polar angle (radians) falls in the wedge.
func (s Sector) ContainsAngle(a float64) bool {
	lo, hi := s.Angle0, s.Angle1
	if !s.ccw() {
		lo, hi = hi, lo
	}
	for a < lo-Eps {
		a += 2 * math.Pi
	}
	for a > hi+2*math.Pi {
		a -= 2 * math.Pi
	}
	return a >= lo-Eps && a <= hi+Eps
}

// Contains reports whether q lies inside the sector.
func (s Sector) Contains(q Vec2) bool {
	d := q.Sub(s.Apex)
	if d.Len() > s.Radius+Eps {
		return false
	}
	return s.ContainsAngle(math.Atan2(d.Y, d.X))
}

// crossesSegment reports whether segment ab passes through the sector interior.
func (s Sector) crossesSegment(a, b Vec2) bool {
	for _, t := range []float64{0.05, 0.25, 0.5, 0.75, 0.95} {
		if s.Contains(a.Add(b.Sub(a).Scale(t))) {
			return true
		}
	}
	for _, ang := range []float64{s.Angle0, s.Angle1} {
		rayEnd := s.Apex.Add(V(math.Cos(ang), math.Sin(ang)).Scale(s.Radius))
		if SegmentsIntersect(s.Apex, rayEnd, a, b) {
			return true
		}
	}
	return false
}

func (s Sector) pointDistance(q Vec2) float64 {
	if s.Contains(q) {
		return 0
	}
	d := q.Sub(s.Apex)
	r := d.Len()
	angle := math.Atan2(d.Y, d.X)
	if s.ContainsAngle(angle) {
		return math.Max(0, r-s.Radius)
	}
	near := s.Angle0
	if AngleDiff(s.Angle1, angle) < AngleDiff(s.Angle0, angle) {
		near = s.Angle1
	}
	return PointSegmentDistance(q, s.Apex,
		s.Apex.Add(V(math.Cos(near), math.Sin(near)).Scale(s.Radius)))
}

// PointDistance is the exported minimum distance from a point to the sector.
func (s Sector) PointDistance(q Vec2) float64 { return s.pointDistance(q) }

func (s Sector) segmentDistance(a, b Vec2) float64 {
	if s.crossesSegment(a, b) {
		return 0
	}
	return math.Min(s.pointDistance(a), s.pointDistance(b))
}

// DiskClearance returns the radius of the largest circle centred at c that does
// not intersect the rectangle; i.e. distance from c to the rectangle.
func DiskClearance(c Vec2, o OBB) float64 {
	if o.Contains(c) {
		return 0
	}
	d := math.Inf(1)
	for _, e := range o.Polygon().Edges() {
		d = math.Min(d, PointSegmentDistance(c, e[0], e[1]))
	}
	return d
}
