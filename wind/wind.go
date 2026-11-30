// Package wind evaluates a synthetic but smooth global wind field and draws
// short tangent-plane barbs. A real product would replace Evaluate with a
// gridded forecast reader; the renderer only depends on this interface.
package wind

import (
	"math"

	"ensglobe/geo"
)

// Vector is a local horizontal wind in meters per second, with eastward (U)
// and northward (V) components.
type Vector struct {
	U float64
	V float64
}

// Speed returns the horizontal wind magnitude.
func (v Vector) Speed() float64 { return math.Hypot(v.U, v.V) }

// Field is the analytic background flow.
type Field struct {
	VortexCenter geo.LatLon
}

// New returns the default field with a cyclone near the ensemble track.
func New() Field {
	return Field{VortexCenter: geo.LatLon{Lat: 24, Lon: -172}}
}

// Evaluate combines a mid-latitude westerly jet with a cyclonic vortex and a
// small equatorial wave. The result stays C1-continuous for smooth barbs.
func (f Field) Evaluate(p geo.LatLon) Vector {
	latR := geo.Rad(p.Lat)
	lonR := geo.Rad(p.Lon)
	// Jet peaks around 35 degrees latitude and weakens at the equator/poles.
	jetShape := math.Exp(-math.Pow((p.Lat-35)/22, 2))
	uJet := 34 * jetShape
	vJet := 4 * math.Sin(2*lonR) * jetShape

	// Cyclone: tangent wind around the vortex center on the sphere.
	c := f.VortexCenter.Vec()
	x := p.Vec()
	angle := geo.Angular(c, x)
	radius := 0.55
	envelope := math.Exp(-math.Pow(angle/radius, 2))
	tangent := c.Cross(x).Normalized()
	east := geo.Vec3{X: -math.Sin(lonR), Y: math.Cos(lonR), Z: 0}
	north := east.Cross(x).Normalized()
	strength := 26 * envelope * math.Sin(math.Min(angle, radius*2.5)/(radius*2.5)*math.Pi/2)
	uVort := strength * tangent.Dot(east)
	vVort := strength * tangent.Dot(north)

	// Weak trade-wind oscillation near the equator.
	tropics := math.Exp(-math.Pow(p.Lat/14, 2))
	uWave := -7 * math.Cos(3*lonR) * tropics
	vWave := 3 * math.Sin(2*lonR+latR) * tropics
	return Vector{U: uJet + uVort + uWave, V: vJet + vVort + vWave}
}

// Bounds reports the speed range used by the color ramp. The values are fixed
// to keep the global and regional panels comparable.
func Bounds() (min, max float64) { return 0, 42 }
