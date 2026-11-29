package main

import (
	"math"
)

const (
	defaultEnvWidth  = 512
	defaultEnvHeight = 256
	captureSize      = 720
)

type vec3 struct {
	x, y, z float64
}

func add(a, b vec3) vec3 { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func sub(a, b vec3) vec3 { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func mul(a vec3, s float64) vec3 {
	return vec3{a.x * s, a.y * s, a.z * s}
}
func dot(a, b vec3) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }
func length(a vec3) float64 { return math.Sqrt(dot(a, a)) }
func normalize(a vec3) vec3 {
	n := length(a)
	if n < 1e-12 {
		return vec3{0, 0, 1}
	}
	return mul(a, 1/n)
}
func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
func smoothstep(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

type rgb struct {
	r, g, b float64
}

var (
	colorBlack = rgb{0, 0, 0}
	colorWarm  = rgb{1.00, 0.74, 0.48}
	colorCool  = rgb{0.48, 0.73, 1.00}
	colorRose  = rgb{1.00, 0.40, 0.32}
)

func addRGB(a, b rgb) rgb { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }
func subRGB(a, b rgb) rgb { return rgb{a.r - b.r, a.g - b.g, a.b - b.b} }
func scaleRGB(a rgb, s float64) rgb {
	return rgb{a.r * s, a.g * s, a.b * s}
}
func mixRGB(a, b rgb, t float64) rgb {
	t = clamp(t, 0, 1)
	return addRGB(scaleRGB(a, 1-t), scaleRGB(b, t))
}
func luma(a rgb) float64 { return 0.2126*a.r + 0.7152*a.g + 0.0722*a.b }

type envMap struct {
	width, height int
	pixels        []rgb
}

func newEnvMap(width, height int) *envMap {
	return &envMap{
		width:  width,
		height: height,
		pixels: make([]rgb, width*height),
	}
}

func dirFromUV(u, v float64) vec3 {
	lon := (u - 0.5) * 2 * math.Pi
	lat := (0.5 - v) * math.Pi
	cp := math.Cos(lat)
	return vec3{
		x: cp * math.Sin(lon),
		y: math.Sin(lat),
		z: cp * math.Cos(lon),
	}
}

func uvFromDir(d vec3) (float64, float64) {
	d = normalize(d)
	lon := math.Atan2(d.x, d.z)
	lat := math.Asin(clamp(d.y, -1, 1))
	u := lon/(2*math.Pi) + 0.5
	if u < 0 {
		u++
	}
	if u >= 1 {
		u--
	}
	return u, 0.5 - lat/math.Pi
}

func (e *envMap) at(x, y int) rgb {
	x = ((x % e.width) + e.width) % e.width
	y = int(clamp(float64(y), 0, float64(e.height-1)))
	return e.pixels[y*e.width+x]
}

func (e *envMap) sample(d vec3) rgb {
	u, v := uvFromDir(d)
	fx := u*float64(e.width) - 0.5
	fy := v*float64(e.height) - 0.5
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	c00, c10 := e.at(x0, y0), e.at(x0+1, y0)
	c01, c11 := e.at(x0, y0+1), e.at(x0+1, y0+1)
	top := mixRGB(c00, c10, tx)
	bottom := mixRGB(c01, c11, tx)
	return mixRGB(top, bottom, ty)
}

func areaLight(d vec3, lonCenter, latCenter, halfLon, halfLat, feather float64) float64 {
	lon := math.Atan2(d.x, d.z)
	lat := math.Asin(clamp(d.y, -1, 1))
	dlon := math.Abs(math.Remainder(lon-lonCenter, 2*math.Pi))
	dlat := math.Abs(lat - latCenter)
	nx := dlon / halfLon
	ny := dlat / halfLat
	corner := math.Pow(math.Pow(nx, 6)+math.Pow(ny, 6), 1.0/6.0)
	return 1 - smoothstep(1-feather, 1, corner)
}

func radialLight(d vec3, center vec3, radius, feather float64) float64 {
	angle := math.Acos(clamp(dot(normalize(d), normalize(center)), -1, 1))
	return 1 - smoothstep(radius*(1-feather), radius, angle)
}
