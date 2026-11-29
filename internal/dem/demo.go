package dem

import "math"

// DemoWidth and DemoHeight are the dimensions of the built-in terrain.
const (
	DemoWidth  = 480
	DemoHeight = 360
)

// GenerateDemo builds a deterministic terrain containing a curved valley, a
// steep east-facing scarp, and a flat mesa. It is intended both as a useful
// default and as a visual regression fixture.
func GenerateDemo() *Grid {
	g := New(DemoWidth, DemoHeight)
	g.CellSize = 25
	for y := 0; y < g.H; y++ {
		v := float64(y) / float64(g.H-1)
		for x := 0; x < g.W; x++ {
			u := float64(x) / float64(g.W-1)

			z := 780.0
			z += 58 * math.Sin(2*math.Pi*(1.15*u+0.18)) * math.Cos(2*math.Pi*(1.35*v-0.08))
			z += 670 * gaussian(u, v, 0.27, 0.28, 0.145, 0.155)
			z += 390 * gaussian(u, v, 0.73, 0.19, 0.125, 0.105)
			z += 285 * gaussian(u, v, 0.48, 0.47, 0.255, 0.18)

			valley := 0.61 + 0.047*math.Sin(2*math.Pi*(1.7*u+0.12))
			z -= 455 * math.Exp(-math.Pow((v-valley)/0.032, 2))

			// A sharp but geologically plausible scarp runs north-south.
			wallX := 0.595 + 0.022*math.Sin(2*math.Pi*(2.25*v+0.08))
			wall := smoothstep(wallX-0.011, wallX+0.007, u)
			wall *= math.Exp(-math.Pow((v-0.39)/0.235, 2))
			z += 470 * wall

			// A tributary notch breaks the wall and makes the cliff zoom useful.
			notch := gaussian(u, v, 0.66, 0.43, 0.035, 0.038)
			z -= 190 * notch

			// The interior of the mesa is exactly flat.
			du, dv := (u-0.235)/0.082, (v-0.785)/0.067
			rad := math.Hypot(du, dv)
			mesaMask := 1 - smoothstep(0.55, 1, rad)
			z = lerp(z, 1335.0, mesaMask)

			g.Data[y*g.W+x] = z
		}
	}
	return g
}

func gaussian(x, y, cx, cy, sx, sy float64) float64 {
	dx, dy := (x-cx)/sx, (y-cy)/sy
	return math.Exp(-0.5 * (dx*dx + dy*dy))
}

func smoothstep(edge0, edge1, x float64) float64 {
	if edge1 == edge0 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}
