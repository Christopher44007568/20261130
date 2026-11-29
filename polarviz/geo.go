package main

import "math"

const (
	deg = math.Pi / 180
	rad = 180 / math.Pi
)

// GeoPt is a geographic point in degrees. Lon may exceed +-180 while a
// polyline is being built; projections consume it through trig functions.
type GeoPt struct {
	Lon float64
	Lat float64
}

// Vec3 is a unit vector on the sphere.
type Vec3 struct {
	X, Y, Z float64
}

func toVec(p GeoPt) Vec3 {
	lon, lat := p.Lon*deg, p.Lat*deg
	c := math.Cos(lat)
	return Vec3{X: c * math.Cos(lon), Y: c * math.Sin(lon), Z: math.Sin(lat)}
}

func toGeo(v Vec3) GeoPt {
	return GeoPt{
		Lon: math.Atan2(v.Y, v.X) * rad,
		Lat: math.Atan2(v.Z, math.Hypot(v.X, v.Y)) * rad,
	}
}

// slerp interpolates between two unit vectors; t in [0,1].
func slerp(a, b Vec3, t float64) Vec3 {
	dot := a.X*b.X + a.Y*b.Y + a.Z*b.Z
	dot = math.Max(-1, math.Min(1, dot))
	omega := math.Acos(dot)
	if omega < 1e-9 {
		return a
	}
	so := math.Sin(omega)
	ka := math.Sin((1-t)*omega) / so
	kb := math.Sin(t*omega) / so
	return Vec3{X: ka*a.X + kb*b.X, Y: ka*a.Y + kb*b.Y, Z: ka*a.Z + kb*b.Z}
}

// GreatCircle samples the great-circle arc from a to b. The step is small
// enough that consecutive samples never jump more than ~stepDeg degrees,
// which keeps antimeridian detection trivial downstream.
func GreatCircle(a, b GeoPt, stepDeg float64) []GeoPt {
	va, vb := toVec(a), toVec(b)
	dot := va.X*vb.X + va.Y*vb.Y + va.Z*vb.Z
	dot = math.Max(-1, math.Min(1, dot))
	total := math.Acos(dot) * rad
	n := int(math.Ceil(total/stepDeg)) + 1
	if n < 2 {
		n = 2
	}
	pts := make([]GeoPt, 0, n+1)
	for i := 0; i <= n; i++ {
		pts = append(pts, toGeo(slerp(va, vb, float64(i)/float64(n))))
	}
	return pts
}

// SplitAntimeridian cuts a geographic polyline into runs that never jump
// across the +-180 meridian. A segment whose endpoints differ by more than
// 180 degrees in longitude is split at the antimeridian: the crossing
// latitude is interpolated, the run is closed at +-180 and a new run
// starts at -+180. This is what stops routes streaking across the map.
func SplitAntimeridian(line []GeoPt) [][]GeoPt {
	var runs [][]GeoPt
	if len(line) == 0 {
		return runs
	}
	cur := []GeoPt{line[0]}
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		d := b.Lon - a.Lon
		if math.Abs(d) > 180 {
			dj := d
			if dj > 0 {
				dj -= 360
			} else {
				dj += 360
			}
			cross := 180.0
			if a.Lon < 0 {
				cross = -180
			}
			da := cross - a.Lon
			if da > 180 {
				da -= 360
			}
			if da < -180 {
				da += 360
			}
			t := da / dj
			lat := a.Lat + t*(b.Lat-a.Lat)
			cur = append(cur, GeoPt{Lon: cross, Lat: lat})
			runs = append(runs, cur)
			cur = []GeoPt{{Lon: -cross, Lat: lat}, b}
		} else {
			cur = append(cur, b)
		}
	}
	runs = append(runs, cur)
	return runs
}
