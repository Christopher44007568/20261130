package main

import (
	"image"
	"image/color"
	"math"
)

// FloatImage is a linear-light RGB float buffer plus masks.
type FloatImage struct {
	W, H  int
	Pix   []float64 // 3 per pixel, linear RGB
	Mask  []bool    // true on the artifact silhouette
	Calib []bool    // true on the calibration sphere
}

func NewFloatImage(w, h int) *FloatImage {
	return &FloatImage{
		W: w, H: h,
		Pix:   make([]float64, w*h*3),
		Mask:  make([]bool, w*h),
		Calib: make([]bool, w*h),
	}
}

func (f *FloatImage) At(x, y int) (r, g, b float64) {
	i := (y*f.W + x) * 3
	return f.Pix[i], f.Pix[i+1], f.Pix[i+2]
}

func (f *FloatImage) Set(x, y int, r, g, b float64) {
	i := (y*f.W + x) * 3
	f.Pix[i], f.Pix[i+1], f.Pix[i+2] = r, g, b
}

func (f *FloatImage) Lum(x, y int) float64 {
	r, g, b := f.At(x, y)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// Light is a directional studio light with per-head exposure drift.
type Light struct {
	Dir      Vec3    // direction FROM the light toward the scene is -Dir
	Color    Vec3    // light color (slight per-head temperature shift)
	Exposure float64 // per-head exposure drift factor
}

// lightRig builds n lights on a ring plus one top light, each with a
// deterministic exposure drift and color-temperature wobble, mimicking
// real multi-head studio flashes.
func lightRig() []Light {
	lights := []Light{}
	// All heads sit in the camera-facing hemisphere (typical studio
	// rig): every capture then lights a usable fraction of the visible
	// surface, which keeps exposure alignment and fusion well posed.
	az := []float64{270, 292.5, 315, 337.5, 0, 22.5, 45, 67.5, 90}
	for i, deg := range az {
		a := deg * math.Pi / 180
		el := 38 * math.Pi / 180
		dir := V(math.Cos(el)*math.Sin(a), math.Sin(el), math.Cos(el)*math.Cos(a)).Norm()
		warm := hashNoise(i, 7, 3)*0.12 - 0.06
		lights = append(lights, Light{
			Dir:      dir,
			Color:    V(1.0, 1.0-warm*0.5, 1.0-warm),
			Exposure: 0.82 + 0.36*hashNoise(i, 11, 5),
		})
	}
	// Top fill.
	lights = append(lights, Light{
		Dir:      V(0.15, 1, 0.1).Norm(),
		Color:    V(1, 0.98, 0.94),
		Exposure: 0.95,
	})
	return lights
}

// Calibration sphere: a matte gray reference orb placed in the scene
// (a fixture, it does NOT rotate with the turntable), used for exact
// per-head exposure alignment.
var (
	calibCenter = V(0.66, -0.68, 0.30)
	calibRadius = 0.13
	calibGray   = 0.5
)

// ambientGain is the ambient term as a fraction of diffuse albedo;
// shared by the renderer and the exposure calibration.
const ambientGain = 0.16

// NoSpec disables specular highlights (used for reference metrics).
var NoSpec bool

// frameHalf is the world half-extent of the orthographic frame.
const frameHalf = 1.05

// render draws the artifact under one light at one turntable angle.
// Orthographic camera: silhouette and object size are angle-independent
// up to the (tiny) engraving relief, keeping the outline stable.
func render(size int, angle float64, light Light, bg float64) *FloatImage {
	img := NewFloatImage(size, size)
	half := frameHalf // fixed frame extent => stable scale
	amb := V(ambientGain/8, ambientGain/8, ambientGain/8)
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			wx := (float64(px)+0.5)/float64(size)*2*half - half
			wy := half - (float64(py)+0.5)/float64(size)*2*half
			ro := V(wx, wy, 3.0)
			rd := V(0, 0, -1)
			// rotate ray into object (turntable) space
			// Calibration sphere first (it sits in front).
			if dx, dy := wx-calibCenter.X, wy-calibCenter.Y; dx*dx+dy*dy < calibRadius*calibRadius {
				dz := math.Sqrt(calibRadius*calibRadius - dx*dx - dy*dy)
				n := V(dx, dy, dz).Scale(1 / calibRadius)
				img.Calib[py*size+px] = true
				ndl := math.Max(0, n.Dot(light.Dir))
				lum := calibGray * (ndl + ambientGain) * light.Exposure
				img.Set(px, py, lum*light.Color.X, lum*light.Color.Y, lum*light.Color.Z)
				continue
			}
			roO := rotY(ro, -angle)
			rdO := rotY(rd, -angle)
			hit, ok := intersect(roO, rdO)
			if !ok {
				img.Set(px, py, bg, bg, bg*1.05)
				continue
			}
			img.Mask[py*size+px] = true
			n := normal(hit)
			// normal back to world space (rotation only)
			nW := rotY(n, angle)
			diff, spec := albedo(hit)
			l := light.Dir // direction toward the light
			ndl := math.Max(0, nW.Dot(l))
			// Blinn-Phong specular toward camera at +Z
			h := l.Add(V(0, 0, 1)).Norm()
			ndh := math.Max(0, nW.Dot(h))
			sp := 0.0
			if !NoSpec {
				sp = math.Pow(ndh, 48) * spec
			}
			col := diff.Scale(ndl).Add(V(1, 1, 1).Scale(sp))
			col = V(col.X*light.Color.X, col.Y*light.Color.Y, col.Z*light.Color.Z)
			col = col.Scale(light.Exposure)
			ambW := V(amb.X*diff.X*8, amb.Y*diff.Y*8, amb.Z*diff.Z*8) // ambient bounce
			out := col.Add(ambW.Scale(light.Exposure))
			img.Set(px, py, out.X, out.Y, out.Z)
		}
	}
	return img
}

// toImage8 converts a linear float buffer to an 8-bit sRGB image.
func toImage8(f *FloatImage) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	enc := func(v float64) uint8 {
		v = clamp(v, 0, 1)
		v = math.Pow(v, 1.0/2.2)
		return uint8(v*255 + 0.5)
	}
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			r, g, b := f.At(x, y)
			out.SetRGBA(x, y, color.RGBA{enc(r), enc(g), enc(b), 255})
		}
	}
	return out
}
