package geom

import "math"

// OBB is an oriented bounding rectangle defined by centre, half extents and
// counter-clockwise rotation in radians.
type OBB struct {
	Center Vec2
	Half   Vec2 // half width / half depth
	Rot    float64
}

// NewOBB builds an OBB from centre, full size and rotation in degrees.
func NewOBB(center Vec2, width, depth, rotDeg float64) OBB {
	return OBB{Center: center, Half: V(width/2, depth/2), Rot: Rad(rotDeg)}
}

// Axes returns the two local unit axes in world coordinates.
func (o OBB) Axes() (Vec2, Vec2) {
	return V(math.Cos(o.Rot), math.Sin(o.Rot)),
		V(-math.Sin(o.Rot), math.Cos(o.Rot))
}

// Corners returns the four corners counter-clockwise.
func (o OBB) Corners() [4]Vec2 {
	ax, ay := o.Axes()
	hx, hy := ax.Scale(o.Half.X), ay.Scale(o.Half.Y)
	return [4]Vec2{
		o.Center.Add(hx.Scale(-1)).Add(hy.Scale(-1)),
		o.Center.Add(hx).Add(hy.Scale(-1)),
		o.Center.Add(hx).Add(hy),
		o.Center.Add(hx.Scale(-1)).Add(hy),
	}
}

// Polygon returns the OBB as a closed polygon corner list.
func (o OBB) Polygon() Polygon {
	c := o.Corners()
	return Polygon{c[0], c[1], c[2], c[3]}
}

// Contains reports whether the point lies inside the rectangle (border counts).
func (o OBB) Contains(p Vec2) bool {
	ax, ay := o.Axes()
	d := p.Sub(o.Center)
	return math.Abs(d.Dot(ax)) <= o.Half.X+Eps &&
		math.Abs(d.Dot(ay)) <= o.Half.Y+Eps
}

// ZSpan is a half-open vertical interval [Min,Max) in metres.
type ZSpan struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// Overlaps reports whether two vertical intervals overlap with positive length.
func (z ZSpan) Overlaps(o ZSpan) bool {
	return math.Min(z.Max, o.Max)-math.Max(z.Min, o.Min) > Eps
}
