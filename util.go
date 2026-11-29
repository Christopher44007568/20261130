package main

import "math"

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func smoothstep(e0, e1, x float64) float64 {
	t := clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

// ridge returns a smooth 1-wide bump centered on d == r with half-width w.
func ridge(d, r, w float64) float64 {
	return smoothstep(w, w*0.25, math.Abs(d-r))
}

// bump is a smooth radial falloff, 1 at d=0, 0 at d>=1.
func bump(d float64) float64 {
	if d >= 1 || d <= -1 {
		return 0
	}
	t := 1 - d
	return t * t * (3 - 2*t)
}

// dome is a rounded dome profile, 1 at d=0, 0 at d>=1, flat at both ends.
func dome(d float64) float64 {
	if d >= 1 || d <= -1 {
		return 0
	}
	t := 1 - d*d
	return t * t
}

// smax is a smooth maximum with blend radius k.
func smax(a, b, k float64) float64 {
	return 0.5 * (a + b + math.Sqrt((a-b)*(a-b)+k*k))
}

func hash2(x, y int) float64 {
	h := uint64(int64(x))*0x9E3779B97F4A7C15 + uint64(int64(y))*0xC2B2AE3D27D4EB4F + 0x165667B19E3779F9
	h ^= h >> 33
	h *= 0xFF51AFD7ED558CCD
	h ^= h >> 33
	h *= 0xC4CEB9FE1A85EC53
	h ^= h >> 33
	return float64(h>>11) / float64(uint64(1)<<53)
}

func vnoise(x, y float64) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	sx := fx * fx * (3 - 2*fx)
	sy := fy * fy * (3 - 2*fy)
	a := hash2(ix, iy)
	b := hash2(ix+1, iy)
	c := hash2(ix, iy+1)
	d := hash2(ix+1, iy+1)
	return a + (b-a)*sx + (c-a)*sy + (a-b-c+d)*sx*sy
}

func fbm(x, y float64) float64 {
	return 0.65*vnoise(x, y) + 0.35*vnoise(x*2.7+13.7, y*2.7+91.3)
}
