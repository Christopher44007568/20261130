package main

import "math"

// Ambient temperature (deg C) of the scene background and cold surfaces.
const AmbientC = 20.0

// gaussian is a small deterministic PRNG (LCG) so renders are reproducible
// without reaching outside the standard library.
type gaussian struct {
	state uint64
	have  bool
	extra float64
}

func newGaussian(seed uint64) *gaussian {
	return &gaussian{state: seed | 1}
}

func (g *gaussian) next() float64 {
	// Numerical Recipes LCG.
	g.state = g.state*6364136223846793005 + 1442695040888963407
	return float64(g.state>>11) / float64(uint64(1)<<53)
}

// sample returns a zero-mean normal value via the Box-Muller transform.
func (g *gaussian) sample() float64 {
	if g.have {
		g.have = false
		return g.extra
	}
	u1 := math.Max(g.next(), 1e-12)
	u2 := g.next()
	mag := math.Sqrt(-2 * math.Log(u1))
	g.extra = mag * math.Sin(2*math.Pi*u2)
	g.have = true
	return mag * math.Cos(2*math.Pi*u2)
}

// sourceTemperature is the ground-truth physical surface temperature field
// of the equipment. Heat spreads anisotropically through the metal housing,
// which is what the thermal camera is assumed to measure.
func sourceTemperature(p Vec3, comp Component) float64 {
	t := AmbientC
	switch comp {
	case CompBoxMain:
		// Main cabinet carries a strong internal hotspot, spread wider on
		// the sheet-metal face (X) than through its thickness (Z).
		t += 0.12 * p.Y // mild vertical stratification
		dx := (p.X + 2.5) / 9.0
		dy := (p.Y - 17.0) / 11.0
		dz := (p.Z - 2.0) / 6.5
		t += 66.0 * math.Exp(-(dx*dx + dy*dy + dz*dz))
	case CompCylinder:
		// Pump heats from the top of the vessel.
		dx := (p.X - 20.0) / 5.5
		dy := (p.Y - 13.5) / 9.0
		dz := (p.Z - 2.0) / 5.5
		t += 42.0 * math.Exp(-(dx*dx + dy*dy + dz*dz))
		t += 0.05 * p.Y
	case CompBoxTall:
		// Tall cabinet stays near ambient with a weak warm band.
		t += 6.0 * math.Exp(-math.Pow((p.Y-24.0)/10.0, 2))
	}
	return t
}

// MeasureAt returns the noisy radiometric temperature a camera pixel sees.
func MeasureAt(p Vec3, comp Component, rng *gaussian) float64 {
	return sourceTemperature(p, comp) + 0.45*rng.sample()
}
