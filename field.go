package main

import "math"

// Vec3 is a point or vector in the 3D flow domain.
type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Norm() float64 {
	return math.Sqrt(a.X*a.X + a.Y*a.Y + a.Z*a.Z)
}

func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func (a Vec3) Normalize() Vec3 { return a.Scale(1 / a.Norm()) }

// ABC flow (Arnold-Beltrami-Childress): a divergence-free Beltrami field
// with coherent vortex tubes, a standard benchmark for 3D streamline
// visualisation. Domain is the periodic box [0, 2*pi]^3.
const (
	abcA = 1.7320508075688772 // sqrt(3)
	abcB = 1.4142135623730951 // sqrt(2)
	abcC = 1.0
)

const (
	domainMin = 0.0
	domainMax = 2 * math.Pi
)

// velocity evaluates the analytic ABC velocity field at p.
func velocity(p Vec3) Vec3 {
	return Vec3{
		X: abcA*math.Sin(p.Z) + abcC*math.Cos(p.Y),
		Y: abcB*math.Sin(p.X) + abcA*math.Cos(p.Z),
		Z: abcC*math.Sin(p.Y) + abcB*math.Cos(p.X),
	}
}

// speed returns |v(p)|.
func speed(p Vec3) float64 { return velocity(p).Norm() }

// maxSpeedBound is a cheap upper bound on |v|, used to normalise colours.
const maxSpeedBound = abcA + abcB + abcC

// stagnantSpeed: samples slower than this are treated as a stagnant zone
// and the seed is automatically resampled. It is a few percent of the
// domain by volume for the ABC field.
const stagnantSpeed = 0.20 * maxSpeedBound

func insideDomain(p Vec3) bool {
	return p.X >= domainMin && p.X <= domainMax &&
		p.Y >= domainMin && p.Y <= domainMax &&
		p.Z >= domainMin && p.Z <= domainMax
}
