package wall

import "math"

// Scene is a virtual stage defined in world coordinates.
// The visible world region is 16:9: x in [0,1.6], y in [0,0.9].
// Radiance values are linear and may exceed 1.0 (HDR); cameras clip them.

const (
	WorldW = 1.6
	WorldH = 0.9
)

// actorPos returns the actor (bright ball) center at time t.
// The motion is deterministic so every camera observes the same action.
func actorPos(t float64) (x, y float64) {
	x = 0.8 + 0.6*math.Sin(2*math.Pi*t/6.0)
	y = 0.62 - 0.28*math.Abs(math.Sin(2*math.Pi*t/1.5))
	return x, y
}

// lampPos is the fixed practical light that is driven way past clipping.
func lampPos() (x, y, r float64) { return 0.22, 0.16, 0.05 }

// Radiance samples the scene at world coordinate (wx, wy) and time t.
// Returns linear RGB radiance; the lamp peaks well above 1.0.
func Radiance(wx, wy, t float64) (r, g, b float64) {
	// Background: soft vertical gradient plus a floor band.
	lum := 0.10 - 0.06*(wy/WorldH)
	if wy > 0.72 {
		lum = 0.16 // floor
	}
	r, g, b = lum, lum*0.98, lum*1.04

	// Back wall stripes for spatial reference.
	if wy < 0.72 && math.Mod(wx*8.0, 1.0) < 0.06 {
		r += 0.03
		g += 0.03
		b += 0.03
	}

	// Actor: warm mid-tone ball, radiance ~0.55 (never clips by itself).
	ax, ay := actorPos(t)
	if d := math.Hypot(wx-ax, wy-ay); d < 0.055 {
		fall := 1.0 - d/0.055
		r += 0.55 * fall
		g += 0.38 * fall
		b += 0.20 * fall
	}

	// Practical lamp: radiance 6.0, guaranteed to saturate every camera.
	lx, ly, lr := lampPos()
	if d := math.Hypot(wx-lx, wy-ly); d < lr {
		fall := 1.0 - d/lr
		r += 6.0 * (0.4 + 0.6*fall)
		g += 5.4 * (0.4 + 0.6*fall)
		b += 4.2 * (0.4 + 0.6*fall)
	}
	return r, g, b
}
