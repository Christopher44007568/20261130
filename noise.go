package main

import "math"

// hash2 is a deterministic hash to [0,1).
func hash2(x, y int, seed uint32) float64 {
	h := uint64(seed)*0x9E3779B97F4A7C15 + uint64(uint32(x))*0xBF58476D1CE4E5B9 + uint64(uint32(y))*0x94D049BB133111EB
	h ^= h >> 30
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 27
	h *= 0x94D049BB133111EB
	h ^= h >> 31
	return float64(h>>11) * (1.0 / (1 << 53))
}

func smoothstep(t float64) float64 { return t * t * (3 - 2*t) }

// valueNoise returns smooth 2D value noise in [0,1).
func valueNoise(x, y float64, seed uint32) float64 {
	xi := int(math.Floor(x))
	yi := int(math.Floor(y))
	xf := x - float64(xi)
	yf := y - float64(yi)
	u := smoothstep(xf)
	v := smoothstep(yf)
	a := hash2(xi, yi, seed)
	b := hash2(xi+1, yi, seed)
	c := hash2(xi, yi+1, seed)
	d := hash2(xi+1, yi+1, seed)
	return a + (b-a)*u + (c-a)*v + (a-b-c+d)*u*v
}

// fbm stacks octaves of value noise, result roughly in [0,1].
func fbm(x, y float64, octaves int, seed uint32) float64 {
	amp := 0.5
	freq := 1.0
	sum := 0.0
	norm := 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise(x*freq, y*freq, seed+uint32(i)*101)
		norm += amp
		amp *= 0.5
		freq *= 2.0
	}
	return sum / norm
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
