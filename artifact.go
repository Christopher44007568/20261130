package main

import "math"

// The artifact is a bronze vessel modeled as a surface of revolution
// around the vertical axis, with shallow carved ornament bands.
// Engravings are geometric (they perturb the surface normal), so they
// respond to light direction exactly like diffuse shading does, and
// survive highlight removal.

const (
	objBottom = -0.85
	objTop    = 0.85
)

// profile returns the body radius at height y (object space).
func profile(y float64) float64 {
	switch {
	case y < -0.80: // foot ring
		return 0.34
	case y < -0.55: // lower belly taper
		t := (y + 0.80) / 0.25
		return 0.34 + 0.22*smoothstep(t)
	case y < 0.15: // belly
		t := (y + 0.55) / 0.70
		return 0.56 + 0.06*math.Sin(t*math.Pi)
	case y < 0.45: // shoulder to neck
		t := (y - 0.15) / 0.30
		return 0.56 - 0.24*smoothstep(t)
	case y < 0.72: // neck
		return 0.32
	default: // flared mouth
		t := (y - 0.72) / 0.13
		return 0.32 + 0.10*smoothstep(clamp(t, 0, 1))
	}
}

// tri is a triangle wave in [0,1], period 1.
func tri(x float64) float64 {
	x -= math.Floor(x)
	if x < 0.5 {
		return x * 2
	}
	return 2 - x*2
}

// engraving returns the (negative) radial displacement of carved decor
// at height y and azimuth theta. Bands of squared "thunder pattern"
// grooves plus two plain string lines.
func engraving(y, theta float64) float64 {
	depth := 0.0
	band := func(y0, y1 float64) float64 {
		if y < y0 || y > y1 {
			return 0
		}
		edge := 0.03
		return smoothstep(clamp((y-y0)/edge, 0, 1)) * smoothstep(clamp((y1-y)/edge, 0, 1))
	}
	// Main frieze on the belly: squared spiral / leiwen-like motif.
	if b := band(-0.42, 0.02); b > 0 {
		cell := tri(theta * 6.0 / (2 * math.Pi) * 2 * math.Pi / 6.0 * 6.0) // 6 repeats
		_ = cell
		u := tri(theta * 6 / (2 * math.Pi))    // 6 columns around
		v := tri((y + 0.42) / 0.44 * 4)        // 4 rows
		groove := math.Min(tri(u*4), tri(v*4)) // squared meander grid
		if groove < 0.18 {
			depth -= 0.012 * b
		}
	}
	// Neck band: vertical rib grooves.
	if b := band(0.50, 0.68); b > 0 {
		if tri(theta*24/(2*math.Pi)) < 0.25 {
			depth -= 0.010 * b
		}
	}
	// String lines: thin circumferential grooves.
	for _, yc := range []float64{-0.46, 0.06, 0.47} {
		d := math.Abs(y - yc)
		if d < 0.008 {
			depth -= 0.010 * (1 - d/0.008)
		}
	}
	return depth
}

// field is the implicit function of the carved surface of revolution:
// negative inside, zero on the surface.
func field(p Vec3) float64 {
	r := math.Hypot(p.X, p.Z)
	if p.Y < objBottom-0.05 || p.Y > objTop+0.05 {
		return math.Min(math.Hypot(r, p.Y-objBottom), math.Hypot(r, p.Y-objTop)) * 0.5
	}
	theta := math.Atan2(p.Z, p.X)
	target := profile(p.Y) + engraving(p.Y, theta)
	return r - target
}

// normal estimates the surface normal by central differences.
func normal(p Vec3) Vec3 {
	const e = 1e-4
	return Vec3{
		field(p.Add(V(e, 0, 0))) - field(p.Add(V(-e, 0, 0))),
		field(p.Add(V(0, e, 0))) - field(p.Add(V(0, -e, 0))),
		field(p.Add(V(0, 0, e))) - field(p.Add(V(0, 0, -e))),
	}.Norm()
}

// intersect marches a ray against the carved surface. Returns hit point.
func intersect(ro, rd Vec3) (Vec3, bool) {
	t := 0.0
	for i := 0; i < 220; i++ {
		p := ro.Add(rd.Scale(t))
		d := field(p)
		if d < 1e-4 {
			return p, true
		}
		t += math.Max(d*0.9, 2e-4)
		if t > 4.0 {
			break
		}
	}
	return Vec3{}, false
}

// albedo returns the diffuse surface color (bronze with patina) and the
// specular strength at a surface point. Engraved grooves are slightly
// darker but keep the same specularity, so highlight suppression does
// not erase them.
func albedo(p Vec3) (diff Vec3, spec float64) {
	pat := fbm3(p.X*6+3.1, p.Y*6, p.Z*6, 4)
	bronze := V(0.42, 0.30, 0.16)
	patina := V(0.22, 0.38, 0.30)
	mix := smoothstep(clamp((pat-0.35)*3, 0, 1))
	diff = bronze.Scale(1 - mix).Add(patina.Scale(mix))
	// Dirt darkening inside grooves: use field gradient magnitude proxy.
	if d := field(p); d > -0.014 {
		// near carved recess the local radius is smaller; darken slightly
		theta := math.Atan2(p.Z, p.X)
		if engraving(p.Y, theta) < -0.004 {
			diff = diff.Scale(0.82)
		}
	}
	spec = 0.55 + 0.25*fbm3(p.X*3, p.Y*3+7.7, p.Z*3, 2)
	return diff, spec
}
