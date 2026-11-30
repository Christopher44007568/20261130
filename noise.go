package main

import "math"

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp01((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

func mixColor(a, b [3]float64, t float64) [3]float64 {
	t = clamp01(t)
	return [3]float64{
		lerp(a[0], b[0], t),
		lerp(a[1], b[1], t),
		lerp(a[2], b[2], t),
	}
}

func hash2(x, y int, seed uint32) float64 {
	h := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77 ^ seed*0xc2b2ae3d
	h ^= h >> 16
	h *= 0x7feb352d
	h ^= h >> 15
	h *= 0x846ca68b
	h ^= h >> 16
	return float64(h) / float64(^uint32(0))
}

func positiveMod(x, n int) int {
	m := x % n
	if m < 0 {
		m += n
	}
	return m
}

func valueNoise(x, y float64, seed uint32) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	ux, uy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	a := hash2(ix, iy, seed)
	b := hash2(ix+1, iy, seed)
	c := hash2(ix, iy+1, seed)
	d := hash2(ix+1, iy+1, seed)
	return lerp(lerp(a, b, ux), lerp(c, d, ux), uy)
}

func periodicNoise(x, y float64, period int, seed uint32) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	ux, uy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	x0, x1 := positiveMod(ix, period), positiveMod(ix+1, period)
	a := hash2(x0, iy, seed)
	b := hash2(x1, iy, seed)
	c := hash2(x0, iy+1, seed)
	d := hash2(x1, iy+1, seed)
	return lerp(lerp(a, b, ux), lerp(c, d, ux), uy)
}

// fbm returns classic fractal value noise. Coordinates are in noise units.
func fbm(x, y float64, octaves int, seed uint32) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise(x, y, seed+uint32(i)*7919)
		norm += amp
		x, y = x*2.03+17.1, y*2.03-9.7
		amp *= 0.5
	}
	return sum / norm
}

// seamlessFBM wraps on the u axis so the cylindrical render has no seam.
func seamlessFBM(u, v float64, basePeriod, octaves int, seed uint32) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	period := basePeriod
	vfreq := float64(basePeriod) * 0.5
	for i := 0; i < octaves; i++ {
		p := float64(period)
		n := periodicNoise(u*p, v*vfreq, period, seed+uint32(i)*7919)
		sum += amp * n
		norm += amp
		period *= 2
		vfreq *= 2.03
		amp *= 0.5
	}
	return sum / norm
}

type worleyResult struct {
	F1, F2 float64
	CellX  int
	CellY  int
}

func worley(u, v float64, scaleX, scaleY int, seed uint32) worleyResult {
	x, y := u*float64(scaleX), v*float64(scaleY)
	cx, cy := int(math.Floor(x)), int(math.Floor(y))
	best, second, bx, by := 1e9, 1e9, 0, 0
	for oy := -1; oy <= 1; oy++ {
		for ox := -1; ox <= 1; ox++ {
			gx, gy := cx+ox, cy+oy
			wx := positiveMod(gx, scaleX)
			px := float64(gx) + 0.16 + 0.68*hash2(wx, gy, seed)
			py := float64(gy) + 0.16 + 0.68*hash2(wx, gy, seed+91)
			d := math.Hypot(px-x, py-y)
			if d < best {
				second, best = best, d
				bx, by = wx, gy
			} else if d < second {
				second = d
			}
		}
	}
	return worleyResult{F1: best, F2: second, CellX: bx, CellY: by}
}

func ridge(x, y float64, octaves int, seed uint32) float64 {
	n := fbm(x, y, octaves, seed)
	return 1 - math.Abs(2*n-1)
}

func hypot3(x, y, z float64) float64 {
	return math.Sqrt(x*x + y*y + z*z)
}

func luminance(c [3]float64) float64 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}
