package render

import "regtool/internal/geom"

// ConfidenceColor maps 0..1 to a red->amber->green ramp.
func ConfidenceColor(c float64) [3]float64 {
	c = geom.Clamp(c, 0, 1)
	stops := []rampStop{
		{t: 0.0, c: [3]float64{0.85, 0.18, 0.15}}, // red: unreliable
		{t: 0.5, c: [3]float64{0.95, 0.75, 0.20}}, // amber
		{t: 1.0, c: [3]float64{0.15, 0.70, 0.30}}, // green: reliable
	}
	return ramp(c, stops)
}

// DeviationColor maps a signed deviation (normalized to [-1, 1] by scale)
// to a blue-white-red diverging ramp: white = no error.
func DeviationColor(dev, scale float64) [3]float64 {
	t := geom.Clamp(dev/scale, -1, 1)
	if t < 0 {
		// negative: white -> blue
		k := -t
		return [3]float64{1 - 0.85*k, 1 - 0.45*k, 1 - 0.05*k}
	}
	// positive: white -> red
	return [3]float64{1 - 0.05*t, 1 - 0.55*t, 1 - 0.85*t}
}

type rampStop struct {
	t float64
	c [3]float64
}

func ramp(t float64, stops []rampStop) [3]float64 {
	if t <= stops[0].t {
		return stops[0].c
	}
	last := stops[len(stops)-1]
	if t >= last.t {
		return last.c
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			a, b := stops[i-1], stops[i]
			k := (t - a.t) / (b.t - a.t)
			return [3]float64{
				a.c[0] + (b.c[0]-a.c[0])*k,
				a.c[1] + (b.c[1]-a.c[1])*k,
				a.c[2] + (b.c[2]-a.c[2])*k,
			}
		}
	}
	return last.c
}

// Blend alpha-composites src over dst in linear RGB (a in 0..1).
func Blend(dst, src [3]float64, a float64) [3]float64 {
	return [3]float64{
		src[0]*a + dst[0]*(1-a),
		src[1]*a + dst[1]*(1-a),
		src[2]*a + dst[2]*(1-a),
	}
}
