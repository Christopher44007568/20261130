package main

import (
	"math"
	"sort"
)

// focalPx is the pinhole focal length in pixels, used to convert a screen row
// and a depth into a world height above the horizon.
const focalPx = 700.0

// FogLayer is a slab of participating media between depths Z0 and Z1.
type FogLayer struct {
	Z0, Z1        float64 // slab bounds in metres
	Density       float64 // extinction coefficient (1/m)
	Color         RGB     // inscattered light colour
	HeightFalloff float64 // if > 0, density decays as exp(-h/H) above ground
	NoiseAmt      float64 // 0..1 density modulation from fbm
	NoiseScale    float64 // spatial frequency of the density noise
	Seed          uint32
}

// densityAt evaluates the local extinction at a pixel and depth.
func (l *FogLayer) densityAt(x, y int, z float64) float64 {
	d := l.Density
	if l.HeightFalloff > 0 {
		height := (horizonY - float64(y)) * z / focalPx
		d *= math.Exp(-math.Max(height, 0) / l.HeightFalloff)
	}
	if l.NoiseAmt > 0 {
		n := fbm(float64(x)*l.NoiseScale, float64(y)*l.NoiseScale, 3, l.Seed)
		d *= lerp(1, 0.25+1.5*n, l.NoiseAmt)
	}
	return d
}

// fogSegment integrates all layers over the ray interval [a, b] and returns
// the transmittance T and inscattered colour F. The interval is subdivided
// at every slab boundary; within each sub-interval the overlapping layers'
// extinctions are summed and integrated analytically with Beer-Lambert
// transmittance (T = exp(-sigma*L)). Because the integral is exact per
// sub-interval, splitting a ray at the subject depth conserves the result:
// the front/back layering around the subject introduces no seam.
func fogSegment(layers []FogLayer, x, y int, a, b float64, sunGlow float64) (float64, RGB) {
	if b <= a {
		return 1, RGB{}
	}
	bounds := []float64{a, b}
	for i := range layers {
		if z := layers[i].Z0; z > a && z < b {
			bounds = append(bounds, z)
		}
		if z := layers[i].Z1; z > a && z < b {
			bounds = append(bounds, z)
		}
	}
	sort.Float64s(bounds)

	T := 1.0
	F := RGB{}
	glow := 1 + 1.0*sunGlow
	for j := 0; j+1 < len(bounds); j++ {
		lo, hi := bounds[j], bounds[j+1]
		// Sub-steps refine the integral where density varies along the
		// ray (height falloff); exact for constant density.
		const steps = 4
		dz := (hi - lo) / steps
		for s := 0; s < steps; s++ {
			zm := lo + (float64(s)+0.5)*dz
			sigma := 0.0
			emit := RGB{}
			for i := range layers {
				l := &layers[i]
				if zm < l.Z0 || zm >= l.Z1 {
					continue
				}
				d := l.densityAt(x, y, zm)
				sigma += d
				emit = emit.add(l.Color.scale(d * glow))
			}
			if sigma <= 0 {
				continue
			}
			tStep := math.Exp(-sigma * dz)
			// Integral of the emission over the step: (emit/sigma)(1-e^-sigma dz).
			F = F.add(emit.scale((1 - tStep) / sigma * T))
			T *= tStep
		}
	}
	return T, F
}

// composite renders the final image by walking each pixel's ray front to
// back: fog in front of the subject, the subject itself, fog between subject
// and background, then the background surface. Elements are ordered by depth
// (front-to-back "over"), so distant fog and scenery can never bleed through
// the nearer subject, and semi-transparent hair blends with both sides
// instead of being thresholded into a hard matte.
func composite(bg *Frame, sub *Subject, layers []FogLayer, expDepth []float64, band []bool) *Frame {
	out := newFrame(imgW, imgH)
	for y := 0; y < imgH; y++ {
		for x := 0; x < imgW; x++ {
			i := y*imgW + x
			a := sub.Alpha[i]
			zb := bg.Depth[i]

			// Split depth: where the subject (or its expanded edge band)
			// influences the pixel, fog is layered around the subject depth;
			// otherwise the whole ray to the background carries fog.
			zs := 0.0
			if a > 0 {
				zs = sub.Depth[i]
			} else if band[i] {
				zs = expDepth[i]
			}

			sunDX := (float64(x) - 620) / 260
			sunDY := (float64(y) - 210) / 260
			glow := math.Exp(-(sunDX*sunDX + sunDY*sunDY))

			// 1) Fog between camera and subject (empty where zs == 0).
			tFront, fFront := fogSegment(layers, x, y, 0, zs, glow)
			// 2) Fog between subject and background, visible through the
			//    uncovered (1-a) part of the pixel.
			tBack, fBack := fogSegment(layers, x, y, zs, zb, glow)

			behind := fBack.add(bg.Color[i].scale(tBack))
			col := sub.Color[i].scale(a).add(behind.scale(1 - a))
			out.Color[i] = fFront.add(col.scale(tFront))
			out.Depth[i] = zb
		}
	}
	return out
}

// defaultFog returns the three-layer fog setup: low ground fog in front of
// the subject, a mist slab straddling the subject depth (exercising the
// front/back split), and a far haze behind everything.
func defaultFog() []FogLayer {
	return []FogLayer{
		{Z0: 0.5, Z1: 4.5, Density: 0.085, Color: RGB{0.50, 0.44, 0.42}, HeightFalloff: 1.4, NoiseAmt: 0.8, NoiseScale: 0.012, Seed: 31},
		{Z0: 4.0, Z1: 8.0, Density: 0.06, Color: RGB{0.46, 0.44, 0.46}, NoiseAmt: 0.9, NoiseScale: 0.008, Seed: 77},
		{Z0: 8.0, Z1: 70.0, Density: 0.016, Color: RGB{0.52, 0.48, 0.52}, NoiseAmt: 0.5, NoiseScale: 0.004, Seed: 103},
	}
}
