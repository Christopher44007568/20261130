package main

import "math"

const degToRad = math.Pi / 180

// Vec2 is a plan-space coordinate. Y points north.
type Vec2 struct {
	X, Y float64
}

func (a Vec2) Add(b Vec2) Vec2      { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Dot(b Vec2) float64   { return a.X*b.X + a.Y*b.Y }
func (a Vec2) Cross(b Vec2) float64 { return a.X*b.Y - a.Y*b.X }
func (a Vec2) Length() float64      { return math.Hypot(a.X, a.Y) }

func (a Vec2) Normalize() Vec2 {
	l := a.Length()
	if l < 1e-12 {
		return Vec2{}
	}
	return Vec2{a.X / l, a.Y / l}
}

func (a Vec2) Distance(b Vec2) float64 { return a.Sub(b).Length() }

// Vec3 uses Z as height above the floor.
type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Length() float64      { return math.Sqrt(a.Dot(a)) }

func (a Vec3) Normalize() Vec3 {
	l := a.Length()
	if l < 1e-12 {
		return Vec3{}
	}
	return Vec3{a.X / l, a.Y / l, a.Z / l}
}

func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func (a Vec3) Vec2() Vec2 { return Vec2{a.X, a.Y} }

// SensorBasis is a right-handed camera frame whose forward axis is the aim.
type SensorBasis struct {
	Forward Vec3
	Right   Vec3
	Up      Vec3
}

func MakeSensorBasis(yawDeg, pitchDeg float64) SensorBasis {
	yaw := yawDeg * degToRad
	pitch := pitchDeg * degToRad
	forward := Vec3{
		X: math.Cos(yaw) * math.Cos(pitch),
		Y: math.Sin(yaw) * math.Cos(pitch),
		Z: -math.Sin(pitch),
	}
	right := Vec3{X: -math.Sin(yaw), Y: math.Cos(yaw), Z: 0}
	up := forward.Cross(right)
	return SensorBasis{Forward: forward, Right: right, Up: up}
}

// SegmentHit is the first intersection along a ray or segment.
type SegmentHit struct {
	T      float64
	Point  Vec2
	Height float64
}

// SegmentSegment returns the intersection parameters for finite 2D segments.
func SegmentSegment(a0, a1, b0, b1 Vec2) (float64, float64, bool) {
	r := a1.Sub(a0)
	s := b1.Sub(b0)
	denom := r.Cross(s)
	if math.Abs(denom) < 1e-12 {
		return 0, 0, false
	}
	qp := b0.Sub(a0)
	t := qp.Cross(s) / denom
	u := qp.Cross(r) / denom
	if t < -1e-9 || t > 1+1e-9 || u < -1e-9 || u > 1+1e-9 {
		return 0, 0, false
	}
	return clamp01(t), clamp01(u), true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func angleDeltaDeg(a, b float64) float64 {
	d := math.Mod(a-b+540, 360) - 180
	return d
}
