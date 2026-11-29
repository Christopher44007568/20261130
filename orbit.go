package main

import "math"

const (
	earthR  = 1.0 // scene unit: Earth radii
	earthKM = 6371.0
	mu      = 1.0 // normalized gravitational parameter
)

func rad(deg float64) float64 { return deg * math.Pi / 180 }

// Orbit is a Keplerian orbit around an Earth at the origin.
type Orbit struct {
	A, E       float64 // semi-major axis, eccentricity
	Inc, Raan  float64 // inclination, RAAN (rad)
	ArgP       float64 // argument of periapsis (rad)
	Period     float64
	meanMotion float64
}

func NewOrbit() *Orbit {
	o := &Orbit{A: 1.7, E: 0.32, Inc: rad(58), Raan: rad(25), ArgP: rad(35)}
	o.Period = 2 * math.Pi * math.Sqrt(o.A*o.A*o.A/mu)
	o.meanMotion = 2 * math.Pi / o.Period
	return o
}

// PosFromTrue returns the inertial position at true anomaly nu.
func (o *Orbit) PosFromTrue(nu float64) Vec3 {
	p := o.A * (1 - o.E*o.E)
	r := p / (1 + o.E*math.Cos(nu))
	x, y := r*math.Cos(nu), r*math.Sin(nu) // perifocal
	cw, sw := math.Cos(o.ArgP), math.Sin(o.ArgP)
	px := cw*x - sw*y
	py := sw*x + cw*y
	ci, si := math.Cos(o.Inc), math.Sin(o.Inc)
	iy, iz := ci*py, si*py
	cO, sO := math.Cos(o.Raan), math.Sin(o.Raan)
	return V(cO*px-sO*iy, sO*px+cO*iy, iz)
}

func (o *Orbit) solveKepler(M float64) float64 {
	M = math.Mod(M, 2*math.Pi)
	E := M
	for i := 0; i < 12; i++ {
		E -= (E - o.E*math.Sin(E) - M) / (1 - o.E*math.Cos(E))
	}
	return E
}

// PosAt returns the inertial position at time t (same units as Period).
func (o *Orbit) PosAt(t float64) Vec3 {
	E := o.solveKepler(o.meanMotion * t)
	nu := 2 * math.Atan2(math.Sqrt(1+o.E)*math.Sin(E/2), math.Sqrt(1-o.E)*math.Cos(E/2))
	return o.PosFromTrue(nu)
}

// TimeOfTrueAnomaly returns the first time t>=0 at which nu occurs.
func (o *Orbit) TimeOfTrueAnomaly(nu float64) float64 {
	E := 2 * math.Atan2(math.Sqrt(1-o.E)*math.Sin(nu/2), math.Sqrt(1+o.E)*math.Cos(nu/2))
	M := E - o.E*math.Sin(E)
	for M < 0 {
		M += 2 * math.Pi
	}
	return M / o.meanMotion
}

// shadowFactor returns 1 in sunlight and ~0.1 deep inside Earth's
// cylindrical umbra, with a soft penumbra edge. sunDir points to the Sun.
func shadowFactor(p, sunDir Vec3) float64 {
	d := p.Dot(sunDir)
	if d >= 0 {
		return 1
	}
	perp := p.Sub(sunDir.Mul(d)).Len()
	const soft = 0.07
	const dark = 0.10
	if perp >= earthR+soft {
		return 1
	}
	if perp <= earthR-soft {
		return dark
	}
	return dark + (1-dark)*smoothstep((perp-(earthR-soft))/(2*soft))
}
