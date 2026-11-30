package main

import "math"

type Vec3 struct{ X, Y, Z float64 }

func V(x, y, z float64) Vec3        { return Vec3{x, y, z} }
func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Len() float64         { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return a.Scale(1 / l)
}

// rotY rotates a vector around the vertical (turntable) axis.
func rotY(p Vec3, ang float64) Vec3 {
	c, s := math.Cos(ang), math.Sin(ang)
	return Vec3{c*p.X + s*p.Z, p.Y, -s*p.X + c*p.Z}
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

// hashNoise is a deterministic value-noise hash.
func hashNoise(x, y, z int) float64 {
	h := uint64(x)*374761393 + uint64(y)*668265263 + uint64(z)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)
}

func smoothstep(t float64) float64 { return t * t * (3 - 2*t) }

// noise3 is trilinearly interpolated value noise in [0,1].
func noise3(x, y, z float64) float64 {
	xi, yi, zi := int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))
	xf, yf, zf := x-float64(xi), y-float64(yi), z-float64(zi)
	u, v, w := smoothstep(xf), smoothstep(yf), smoothstep(zf)
	lerp := func(a, b, t float64) float64 { return a + (b-a)*t }
	c000 := hashNoise(xi, yi, zi)
	c100 := hashNoise(xi+1, yi, zi)
	c010 := hashNoise(xi, yi+1, zi)
	c110 := hashNoise(xi+1, yi+1, zi)
	c001 := hashNoise(xi, yi, zi+1)
	c101 := hashNoise(xi+1, yi, zi+1)
	c011 := hashNoise(xi, yi+1, zi+1)
	c111 := hashNoise(xi+1, yi+1, zi+1)
	return lerp(
		lerp(lerp(c000, c100, u), lerp(c010, c110, u), v),
		lerp(lerp(c001, c101, u), lerp(c011, c111, u), v),
		w)
}

func fbm3(x, y, z float64, octaves int) float64 {
	sum, amp, freq := 0.0, 0.5, 1.0
	for i := 0; i < octaves; i++ {
		sum += amp * noise3(x*freq, y*freq, z*freq)
		amp *= 0.5
		freq *= 2.03
	}
	return sum
}
