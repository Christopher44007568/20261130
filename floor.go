package main

import "math"

// Zone is a rectangular roughness/reflectivity region of the floor.
// Zones are checked in order; the first match wins.
type Zone struct {
	MinX, MaxX, MinZ, MaxZ float64
	Reflect, Rough         float64
}

// SafetyLine is a rectangular warning band drawn on the floor around an
// exhibit. The band spans [inner rect expanded by Width] minus the inner rect.
type SafetyLine struct {
	MinX, MaxX, MinZ, MaxZ float64 // inner edge of the band
	Width                  float64
}

// Floor is the room's ground plane plus its procedural surface description.
type Floor struct {
	MinX, MaxX, MinZ, MaxZ float64
	Zones                  []Zone
	Lines                  []SafetyLine
}

func (f Floor) Intersect(r Ray, tMin, tMax float64) (Hit, bool) {
	if math.Abs(r.Dir.Y) < 1e-9 {
		return Hit{}, false
	}
	t := -r.Orig.Y / r.Dir.Y
	if t < tMin || t > tMax {
		return Hit{}, false
	}
	p := r.At(t)
	if p.X < f.MinX || p.X > f.MaxX || p.Z < f.MinZ || p.Z > f.MaxZ {
		return Hit{}, false
	}
	n := V(0, 1, 0)
	if r.Dir.Y > 0 {
		n = n.Neg()
	}
	return Hit{T: t, P: p, N: n, Shape: f}, true
}

func inRect(x, z, minX, maxX, minZ, maxZ float64) bool {
	return x >= minX && x <= maxX && z >= minZ && z <= maxZ
}

// Surface returns the floor's appearance at point p:
//
//	albedo   - diffuse color (tiles, grout, warning stripes)
//	refl     - zone reflectivity (F0), before the warning-line attenuation
//	rough    - zone roughness (0 = mirror, 1 = fully frosted)
//	lineKeep - fraction of reflectivity kept on warning paint so the stripes
//	           stay readable even when reflections wash over them
//	emissive - small self-lit term that guarantees stripe contrast
func (f Floor) Surface(p Vec3) (albedo Vec3, refl, rough, lineKeep float64, emissive Vec3) {
	// Base tiles: subtle two-tone checker with dark grout lines.
	fx, fz := p.X, p.Z
	cx, cz := int(math.Floor(fx)), int(math.Floor(fz))
	albedo = V(0.60, 0.58, 0.55)
	if (cx+cz)&1 == 0 {
		albedo = V(0.56, 0.54, 0.51)
	}
	gx, gz := fx-math.Floor(fx), fz-math.Floor(fz)
	if gx < 0.02 || gz < 0.02 {
		albedo = V(0.33, 0.32, 0.30)
	}

	// Roughness zones (default: satin finish).
	refl, rough = 0.62, 0.22
	for _, z := range f.Zones {
		if inRect(p.X, p.Z, z.MinX, z.MaxX, z.MinZ, z.MaxZ) {
			refl, rough = z.Reflect, z.Rough
			break
		}
	}
	lineKeep = 1

	// Safety lines: 45-degree yellow/black hazard stripes with a dark
	// outline on both edges of the band.
	for _, ln := range f.Lines {
		w := ln.Width
		outer := inRect(p.X, p.Z, ln.MinX-w, ln.MaxX+w, ln.MinZ-w, ln.MaxZ+w)
		inner := inRect(p.X, p.Z, ln.MinX, ln.MaxX, ln.MinZ, ln.MaxZ)
		if !outer || inner {
			continue
		}
		ow := 0.04
		nearOuter := !inRect(p.X, p.Z, ln.MinX-w+ow, ln.MaxX+w-ow, ln.MinZ-w+ow, ln.MaxZ+w-ow)
		nearInner := inRect(p.X, p.Z, ln.MinX-ow, ln.MaxX+ow, ln.MinZ-ow, ln.MaxZ+ow)
		if nearOuter || nearInner {
			// Dark outline: zero reflectivity keeps the edge readable.
			return V(0.05, 0.05, 0.05), refl, 1, 0, Vec3{}
		}
		if math.Mod(p.X+p.Z, 0.36) < 0.18 {
			albedo = V(1.0, 0.78, 0.08) // yellow stripe
			emissive = V(0.13, 0.10, 0.01)
		} else {
			albedo = V(0.07, 0.07, 0.08) // black stripe
			emissive = V(0.008, 0.008, 0.009)
		}
		// Keep only 30% of the reflectivity on paint so reflections
		// never erase the warning; rough it up so it reads as paint.
		return albedo, refl, math.Max(rough, 0.35), 0.3, emissive
	}
	return albedo, refl, rough, lineKeep, emissive
}
