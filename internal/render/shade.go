package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"terrainviz/internal/dem"
)

// Light describes a directional light. Azimuth is measured clockwise from
// north; altitude is measured above the horizon. Neither value changes terrain.
type Light struct {
	Azimuth  float64
	Altitude float64
	Weight   float64
}

// Lighting combines diffuse illumination from several directions.
type Lighting struct {
	Lights  []Light
	Ambient float64
	Diffuse float64
}

// DefaultLighting uses a dominant north-west key light plus two fill lights.
// The fills reveal walls that would disappear under a single low sun.
func DefaultLighting() Lighting {
	return Lighting{
		Lights: []Light{
			{Azimuth: 315, Altitude: 43, Weight: 0.52},
			{Azimuth: 45, Altitude: 36, Weight: 0.28},
			{Azimuth: 180, Altitude: 30, Weight: 0.20},
		},
		Ambient: 0.16,
		Diffuse: 1.02,
	}
}

// ParseLightAzimuths accepts comma- or space-separated compass bearings.
func ParseLightAzimuths(s string, altitude float64) ([]Light, error) {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t'
	})
	if len(parts) == 0 {
		return nil, fmt.Errorf("at least one light azimuth is required")
	}
	lights := make([]Light, 0, len(parts))
	for _, part := range parts {
		a, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid light azimuth %q: %w", part, err)
		}
		if math.IsNaN(a) || math.IsInf(a, 0) {
			return nil, fmt.Errorf("invalid light azimuth %q", part)
		}
		a = math.Mod(a, 360)
		if a < 0 {
			a += 360
		}
		lights = append(lights, Light{Azimuth: a, Altitude: altitude, Weight: 1})
	}
	return lights, nil
}

// Shade returns diffuse illumination in [0,1] from surface gradients. dx and dy
// are metres of rise per horizontal metre east and south respectively.
func (l Lighting) Shade(dx, dy float64) float64 {
	nx, ny, nz := -dx, dy, 1.0
	inv := 1 / math.Sqrt(nx*nx+ny*ny+nz*nz)
	nx, ny, nz = nx*inv, ny*inv, nz*inv
	var sum, weight float64
	for _, light := range l.Lights {
		w := light.Weight
		if w <= 0 {
			continue
		}
		az := light.Azimuth * math.Pi / 180
		alt := light.Altitude * math.Pi / 180
		lx := math.Sin(az) * math.Cos(alt)
		ly := math.Cos(az) * math.Cos(alt)
		lz := math.Sin(alt)
		dot := nx*lx + ny*ly + nz*lz
		if dot < 0 {
			dot = 0
		}
		sum += dot * w
		weight += w
	}
	if weight == 0 {
		return clamp01(l.Ambient)
	}
	return clamp01(l.Ambient + l.Diffuse*sum/weight)
}

// SurfaceSamples returns height, east gradient and south gradient at a
// continuous grid position. Gradients use the source grid only; lighting is not
// part of this calculation.
func SurfaceSamples(g *dem.Grid, x, y float64) (height, dzdx, dzdy float64) {
	step := math.Max(g.CellSize, 1e-9)
	height = g.Sample(x, y)
	left := g.Sample(x-0.5, y)
	right := g.Sample(x+0.5, y)
	up := g.Sample(x, y-0.5)
	down := g.Sample(x, y+0.5)
	dzdx = (right - left) / step
	dzdy = (down - up) / step
	return height, dzdx, dzdy
}

// aspect is the downhill compass direction and slope angle.
func aspect(dx, dy float64) (azimuthDeg, slopeDeg float64) {
	slope := math.Hypot(dx, dy)
	slopeDeg = math.Atan(slope) * 180 / math.Pi
	azimuthDeg = math.Atan2(-dx, dy) * 180 / math.Pi
	if azimuthDeg < 0 {
		azimuthDeg += 360
	}
	return azimuthDeg, slopeDeg
}

// AspectRGB maps the downhill direction through a compass hue wheel: north is
// blue, east green, south orange, and west violet. Flat ground is neutral.
func AspectRGB(dx, dy float64) rgb {
	neutral := rgb{R: 0.70, G: 0.69, B: 0.63}
	az, slope := aspect(dx, dy)
	if slope < 0.35 {
		return neutral
	}
	hue := math.Mod(210-az, 360)
	if hue < 0 {
		hue += 360
	}
	sat := clamp(slope/20, 0, 1) * 0.72
	c := hsvToRGB(hue, sat, 0.88)
	return mix(neutral, c, clamp((slope-0.35)/3.5, 0, 1))
}
