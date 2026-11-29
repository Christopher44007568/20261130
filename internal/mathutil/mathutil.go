package mathutil

import "math"

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Clamp01(v float64) float64 {
	return Clamp(v, 0, 1)
}

func Lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func Smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func Mix(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{
		Lerp(a[0], b[0], t),
		Lerp(a[1], b[1], t),
		Lerp(a[2], b[2], t),
	}
}

func Hash2(x, y int64) uint64 {
	h := uint64(x)*0x9e3779b185ebca87 + uint64(y)*0xc2b2ae3d27d4eb4f
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	return h ^ (h >> 33)
}

func Hash01(x, y int64) float64 {
	return float64(Hash2(x, y)>>11) / float64(uint64(1)<<53)
}

func ValueNoise(x, y float64) float64 {
	x0, y0 := int64(math.Floor(x)), int64(math.Floor(y))
	tx, ty := x-float64(x0), y-float64(y0)
	tx = tx * tx * (3 - 2*tx)
	ty = ty * ty * (3 - 2*ty)
	a := Hash01(x0, y0)
	b := Hash01(x0+1, y0)
	c := Hash01(x0, y0+1)
	d := Hash01(x0+1, y0+1)
	return Lerp(Lerp(a, b, tx), Lerp(c, d, tx), ty)
}

func FBM(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += ValueNoise(x, y) * amp
		norm += amp
		x = x*2.03 + 17.1
		y = y*2.01 - 9.7
		amp *= 0.5
	}
	return sum / norm
}

func RidgeNoise(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		n := 1 - math.Abs(2*ValueNoise(x, y)-1)
		sum += n * n * amp
		norm += amp
		x = x*2.07 + 5.3
		y = y*2.03 + 11.9
		amp *= 0.52
	}
	return sum / norm
}
