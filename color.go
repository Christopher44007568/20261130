package main

import "math"

// Colorer maps a single point to an RGB color. The three color modes share
// one Colorer implementation each, and none of them mutates point data.
type Colorer func(p Point) RGB

func lerp(a, b float64, t float64) float64 { return a + (b-a)*t }

func lerpRGB(a, b RGB, t float64) RGB {
	return RGB{
		R: uint8(math.Round(lerp(float64(a.R), float64(b.R), t))),
		G: uint8(math.Round(lerp(float64(a.G), float64(b.G), t))),
		B: uint8(math.Round(lerp(float64(a.B), float64(b.B), t))),
	}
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

// terrainStops run from low elevation (deep blue) to high elevation (white).
type terrainStop struct {
	t     float64
	color RGB
}

var terrainStops = []terrainStop{
	{0.0, RGB{30, 60, 140}},
	{0.25, RGB{40, 150, 180}},
	{0.5, RGB{70, 170, 90}},
	{0.75, RGB{220, 190, 70}},
	{1.0, RGB{235, 235, 235}},
}

func terrainColor(t float64) RGB {
	t = clamp01(t)
	for i := 0; i < len(terrainStops)-1; i++ {
		lo := terrainStops[i]
		hi := terrainStops[i+1]
		if t <= hi.t {
			return lerpRGB(lo.color, hi.color, (t-lo.t)/(hi.t-lo.t))
		}
	}
	return terrainStops[len(terrainStops)-1].color
}

// heightBounds returns the min/max elevation across a point set.
func heightBounds(points []Point) (float64, float64) {
	if len(points) == 0 {
		return 0, 1
	}
	minZ, maxZ := points[0].Z, points[0].Z
	for _, p := range points[1:] {
		if p.Z < minZ {
			minZ = p.Z
		}
		if p.Z > maxZ {
			maxZ = p.Z
		}
	}
	if maxZ-minZ < 1e-9 {
		maxZ = minZ + 1
	}
	return minZ, maxZ
}

// NewTrueColorer shades by elevation gradient and multiplies in intensity,
// so road markings (high intensity) stay readable on the road surface.
func NewTrueColorer(points []Point) Colorer {
	minZ, maxZ := heightBounds(points)
	span := maxZ - minZ
	return func(p Point) RGB {
		base := terrainColor((p.Z - minZ) / span)
		factor := 0.55 + 0.45*clamp01(p.Intensity)
		return RGB{
			R: uint8(math.Round(float64(base.R) * factor)),
			G: uint8(math.Round(float64(base.G) * factor)),
			B: uint8(math.Round(float64(base.B) * factor)),
		}
	}
}

// NewIntensityColorer renders the single intensity channel as grayscale.
func NewIntensityColorer() Colorer {
	return func(p Point) RGB {
		v := uint8(math.Round(255 * clamp01(p.Intensity)))
		return RGB{v, v, v}
	}
}

// classPalette is the fixed discrete palette used by the classification view.
func classPalette(c Class) RGB {
	switch c {
	case ClassCreated:
		return RGB{120, 120, 120}
	case ClassUnclassified:
		return RGB{190, 190, 190}
	case ClassGround:
		return RGB{176, 142, 96}
	case ClassVegLow:
		return RGB{96, 176, 84}
	case ClassVegMed:
		return RGB{52, 140, 58}
	case ClassVegHigh:
		return RGB{24, 96, 40}
	case ClassBuilding:
		return RGB{224, 138, 52}
	case ClassRoadMarking:
		return RGB{245, 245, 245}
	case ClassPole:
		return RGB{176, 92, 200}
	default:
		return RGB{150, 150, 150}
	}
}

// NewClassColorer colors every point from its classification code.
func NewClassColorer() Colorer {
	return func(p Point) RGB { return classPalette(p.Class) }
}

// ClassName gives the legend label for a class code.
func ClassName(c Class) string {
	switch c {
	case ClassCreated:
		return "created"
	case ClassUnclassified:
		return "unclassified"
	case ClassGround:
		return "ground"
	case ClassVegLow:
		return "vegetation-low"
	case ClassVegMed:
		return "vegetation-med"
	case ClassVegHigh:
		return "vegetation-high"
	case ClassBuilding:
		return "building"
	case ClassRoadMarking:
		return "road-marking"
	case ClassPole:
		return "pole"
	default:
		return "unknown"
	}
}

// NewColorer builds the colorer for the requested mode.
func NewColorer(mode ColorMode, points []Point) Colorer {
	switch mode {
	case ModeIntensity:
		return NewIntensityColorer()
	case ModeClass:
		return NewClassColorer()
	default:
		return NewTrueColorer(points)
	}
}
