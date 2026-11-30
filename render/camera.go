// Package render turns spherical ensemble data into projected 2D scenes.
// The projection is an orthographic globe: camera-space z < 0 is the far
// hemisphere and every primitive is clipped against the z == 0 limb before
// projection, so back-side geometry can never cross the visible disc.
package render

import (
	"math"

	"ensglobe/geo"
)

// Point is a projected screen coordinate in SVG pixels.
type Point struct {
	X float64
	Y float64
}

// Camera describes one orthographic view of the unit sphere.
type Camera struct {
	Center geo.LatLon
	// Scale is pixels per unit-sphere radius; the globe disc has radius Scale.
	Scale float64
	// Origin is the screen point where the globe center is drawn.
	Origin  Point
	east    geo.Vec3
	north   geo.Vec3
	centerV geo.Vec3
}

// NewCamera builds a camera and precomputes its local basis vectors.
func NewCamera(center geo.LatLon, scale float64, origin Point) Camera {
	c := center.Vec()
	// Local east at the view center, tangent to the parallel.
	east := geo.Vec3{X: -math.Sin(geo.Rad(center.Lon)), Y: math.Cos(geo.Rad(center.Lon)), Z: 0}.Normalized()
	// Local north: east x center points toward increasing latitude.
	north := east.Cross(c).Normalized()
	return Camera{Center: center, Scale: scale, Origin: origin, east: east, north: north, centerV: c}
}

// ToCamera rotates a world unit vector into the camera frame.
// Z > 0 faces the viewer; Z < 0 is on the hidden hemisphere.
func (c Camera) ToCamera(v geo.Vec3) geo.Vec3 {
	return geo.Vec3{X: v.Dot(c.east), Y: v.Dot(c.north), Z: v.Dot(c.centerV)}
}

// Project maps a camera-frame point to screen pixels.
func (c Camera) Project(v geo.Vec3) Point {
	return Point{
		X: c.Origin.X + c.Scale*v.X,
		Y: c.Origin.Y - c.Scale*v.Y,
	}
}

// WorldPath converts a sequence of geographic points to camera-space vectors.
func (c Camera) WorldPath(points []geo.LatLon) []geo.Vec3 {
	out := make([]geo.Vec3, len(points))
	for i, p := range points {
		out[i] = c.ToCamera(p.Vec())
	}
	return out
}

// clipEps keeps points exactly on the silhouette slightly in front, avoiding
// seams where adjacent arcs meet at the limb.
const clipEps = 1e-9

// ClipSegment intersects a camera-space segment with the visible hemisphere
// (z >= -clipEps). The bool return is false when the whole segment is hidden.
func ClipSegment(a, b geo.Vec3) (geo.Vec3, geo.Vec3, bool) {
	af, bf := a.Z >= -clipEps, b.Z >= -clipEps
	switch {
	case af && bf:
		return a, b, true
	case !af && !bf:
		return geo.Vec3{}, geo.Vec3{}, false
	}
	// Linear parameter t where z crosses zero on the chord.
	t := -a.Z / (b.Z - a.Z)
	mid := geo.Vec3{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: 0,
	}
	if af {
		return a, mid, true
	}
	return mid, b, true
}

// ProjectedPolyline clips a camera-space path at the limb and returns runs of
// screen points. Crossing the back hemisphere starts a new run instead of
// drawing a straight chord through the foreground disc.
func (c Camera) ProjectedPolyline(path []geo.Vec3) [][]Point {
	var runs [][]Point
	var run []Point
	flush := func() {
		if len(run) >= 2 {
			runs = append(runs, run)
		}
		run = nil
	}
	for i := 1; i < len(path); i++ {
		a, b, ok := ClipSegment(path[i-1], path[i])
		if !ok {
			flush()
			continue
		}
		pa, pb := c.Project(a), c.Project(b)
		if len(run) == 0 {
			run = append(run, pa)
		} else if run[len(run)-1] != pa {
			// A clipping break happened: finish the old run and restart here.
			run = append(run, pa)
		}
		run = append(run, pb)
	}
	flush()
	return runs
}

// ClipPolygon applies the Sutherland-Hodgman half-space test z >= 0 to a
// camera-space polygon. It returns nil when nothing remains on the front side.
func ClipPolygon(poly []geo.Vec3) []geo.Vec3 {
	if len(poly) < 3 {
		return nil
	}
	out := append([]geo.Vec3(nil), poly...)
	inside := func(v geo.Vec3) bool { return v.Z >= -clipEps }
	intersect := func(a, b geo.Vec3) geo.Vec3 {
		t := -a.Z / (b.Z - a.Z)
		return geo.Vec3{
			X: a.X + (b.X-a.X)*t,
			Y: a.Y + (b.Y-a.Y)*t,
			Z: 0,
		}
	}
	var next []geo.Vec3
	for i, cur := range out {
		prev := out[(i+len(out)-1)%len(out)]
		curIn, prevIn := inside(cur), inside(prev)
		switch {
		case prevIn && curIn:
			next = append(next, cur)
		case prevIn && !curIn:
			next = append(next, intersect(prev, cur))
		case !prevIn && curIn:
			next = append(next, intersect(prev, cur), cur)
		}
	}
	if len(next) < 3 {
		return nil
	}
	return next
}

// ProjectPolygon projects an already clipped camera-space polygon.
func (c Camera) ProjectPolygon(poly []geo.Vec3) []Point {
	out := make([]Point, len(poly))
	for i, v := range poly {
		out[i] = c.Project(v)
	}
	return out
}

// Visible reports whether a geographic point lies on the front hemisphere.
func (c Camera) Visible(p geo.LatLon) bool {
	return c.ToCamera(p.Vec()).Z >= -clipEps
}
