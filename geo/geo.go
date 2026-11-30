// Package geo provides the spherical geometry primitives used by the
// ensemble visualization. All angles stored in LatLon are degrees; every
// calculation is performed on unit vectors in Earth-centered coordinates.
package geo

import "math"

// EarthRadiusKm is the mean Earth radius, used for labeling distances.
const EarthRadiusKm = 6371.0

// LatLon is a geographic point with latitude and longitude in degrees.
type LatLon struct {
	Lat float64
	Lon float64
}

// Vec3 is a point or direction on the unit sphere.
type Vec3 struct {
	X float64
	Y float64
	Z float64
}

// Rad converts degrees to radians.
func Rad(deg float64) float64 { return deg * math.Pi / 180 }

// Deg converts radians to degrees.
func Deg(rad float64) float64 { return rad * 180 / math.Pi }

// Vec converts a geographic point to a unit vector.
func (p LatLon) Vec() Vec3 {
	la, lo := Rad(p.Lat), Rad(p.Lon)
	cl := math.Cos(la)
	return Vec3{X: cl * math.Cos(lo), Y: cl * math.Sin(lo), Z: math.Sin(la)}
}

// LatLon converts a unit vector back to geographic coordinates.
func (v Vec3) LatLon() LatLon {
	n := v.Normalized()
	lat := Deg(math.Asin(clamp(n.Z, -1, 1)))
	lon := Deg(math.Atan2(n.Y, n.X))
	return LatLon{Lat: lat, Lon: lon}
}

// Dot returns the scalar product of two vectors.
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

// Cross returns the vector product of two vectors.
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

// Norm returns the Euclidean length of the vector.
func (v Vec3) Norm() float64 { return math.Sqrt(v.Dot(v)) }

// Normalized returns the vector scaled to unit length.
func (v Vec3) Normalized() Vec3 {
	n := v.Norm()
	if n < 1e-15 {
		return Vec3{}
	}
	return Vec3{X: v.X / n, Y: v.Y / n, Z: v.Z / n}
}

// Add returns the vector sum.
func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z}
}

// Scale multiplies the vector by a scalar.
func (v Vec3) Scale(k float64) Vec3 {
	return Vec3{X: v.X * k, Y: v.Y * k, Z: v.Z * k}
}

// Angular returns the great-circle angle in radians between two unit points.
func Angular(a, b Vec3) float64 {
	return math.Acos(clamp(a.Dot(b), -1, 1))
}

// Slerp interpolates along the great circle between two unit points.
// t is clamped to [0, 1]; the result is normalized.
func Slerp(a, b Vec3, t float64) Vec3 {
	t = clamp(t, 0, 1)
	dot := clamp(a.Dot(b), -1, 1)
	omega := math.Acos(dot)
	if omega < 1e-9 {
		return a.Add(b.Sub(a).Scale(t)).Normalized()
	}
	sin := math.Sin(omega)
	k0 := math.Sin((1-t)*omega) / sin
	k1 := math.Sin(t*omega) / sin
	return Vec3{
		X: k0*a.X + k1*b.X,
		Y: k0*a.Y + k1*b.Y,
		Z: k0*a.Z + k1*b.Z,
	}
}

// Sub returns the vector difference.
func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z}
}

// MeanVec returns the normalized vector average of the supplied points.
// It fails when no points are given or the average collapses to zero.
func MeanVec(vs []Vec3) (Vec3, bool) {
	var sum Vec3
	for _, p := range vs {
		sum = sum.Add(p)
	}
	if sum.Norm() < 1e-12 {
		return Vec3{}, false
	}
	return sum.Normalized(), true
}

// TangentNormal returns a unit vector on the tangent plane at center that is
// perpendicular to the along-track direction. It spans the uncertainty band.
func TangentNormal(center, along Vec3) Vec3 {
	d := along.Sub(center.Scale(along.Dot(center)))
	if d.Norm() < 1e-12 {
		return Vec3{}
	}
	return center.Cross(d.Normalized()).Normalized()
}

// Offset moves a unit point by angle r along the given tangent direction.
func Offset(center, tangent Vec3, r float64) Vec3 {
	c, s := math.Cos(r), math.Sin(r)
	return center.Scale(c).Add(tangent.Scale(s)).Normalized()
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// Clamp is exported for packages that need the same bound helper.
func Clamp(x, lo, hi float64) float64 { return clamp(x, lo, hi) }
