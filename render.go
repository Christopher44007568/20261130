package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type vec3 struct {
	x, y, z float64
}

func (a vec3) add(b vec3) vec3      { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec3) sub(b vec3) vec3      { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec3) scale(s float64) vec3 { return vec3{a.x * s, a.y * s, a.z * s} }
func dot(a, b vec3) float64         { return a.x*b.x + a.y*b.y + a.z*b.z }

func (a vec3) normalized() vec3 {
	n := math.Sqrt(dot(a, a))
	if n < 1e-12 {
		return vec3{0, 0, 1}
	}
	return a.scale(1 / n)
}

func rgb(r, g, b float64) [3]float64 { return [3]float64{r, g, b} }

func addRGB(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func scaleRGB(a [3]float64, s float64) [3]float64 {
	return [3]float64{a[0] * s, a[1] * s, a[2] * s}
}

var (
	lightKey  = vec3{-0.48, 0.72, 0.58}.normalized()
	lightFill = vec3{0.66, 0.18, 0.72}.normalized()
	lightRim  = vec3{0.10, 0.82, -0.55}.normalized()
	viewDir   = vec3{0, 0, 1}
)

type LayerWeights struct {
	Patina float64
	Deep   float64
	Metal  float64
	Gap    float64
	Crack  float64
	Groove float64
	Rim    float64
	Band   float64
}

func layerWeights(s Surface) LayerWeights {
	groove := smoothstep(0.10, 0.68, s.Groove)
	crack := smoothstep(0.12, 0.78, s.CrackCore)
	gap := smoothstep(0.22, 0.82, s.Gap)
	cov := smoothstep(0.035, 0.56, s.Patina)
	cov *= 1 - 0.98*groove
	cov *= 1 - 0.88*crack
	cov *= 1 - 0.90*gap
	deep := smoothstep(0.76, 0.98, s.Patina)
	return LayerWeights{
		Patina: clamp01(cov), Deep: deep, Metal: 1 - cov,
		Gap: gap, Crack: crack, Groove: groove, Rim: s.GrooveRim,
		Band: s.Band,
	}
}

func materialAlbedo(s Surface, w LayerWeights) [3]float64 {
	bronzeDark := rgb(0.070, 0.033, 0.012)
	bronzeMid := rgb(0.255, 0.135, 0.045)
	bronzeLight := rgb(0.620, 0.390, 0.125)
	patinaThin := rgb(0.075, 0.265, 0.170)
	patinaDeep := rgb(0.010, 0.095, 0.075)
	paleCrust := rgb(0.285, 0.410, 0.285)

	grain := clamp01(0.20 + 0.95*s.Grain)
	base := mixColor(bronzeDark, bronzeMid, grain)
	base = mixColor(base, bronzeLight, 0.30*s.Meander+0.16*w.Band)
	base = mixColor(base, bronzeLight, 0.45*w.Rim)

	patina := mixColor(patinaThin, patinaDeep, w.Deep)
	tint := clamp01(0.45*s.Meander + 0.35*s.Grain + 0.20*s.GrooveRim)
	patina = mixColor(patina, paleCrust, 0.20*smoothstep(0.55, 0.9, tint))
	patina = scaleRGB(patina, 0.76+0.36*s.Grain)
	patina[0] *= 0.84 + 0.27*s.Meander
	patina[1] *= 0.90 + 0.17*s.Wet

	c := mixColor(base, patina, w.Patina)
	metalCut := math.Max(w.Gap*0.72, w.Crack*0.90)
	c = mixColor(c, bronzeLight, metalCut)
	c = mixColor(c, rgb(0.105, 0.058, 0.023), w.Groove*0.90)
	return c
}

func specColor() [3]float64 {
	return rgb(1.0, 0.70, 0.30)
}

func shade(s Surface, n vec3, exposeBase bool) [3]float64 {
	w := layerWeights(s)
	if exposeBase {
		w.Patina, w.Deep, w.Metal = 0, 0, 1
		w.Gap, w.Crack = s.Gap*0.65, s.CrackCore
	}
	albedo := materialAlbedo(s, w)
	key := math.Max(dot(n, lightKey), 0)
	fill := math.Max(dot(n, lightFill), 0)
	rim := math.Max(dot(n, lightRim), 0)
	ao := 1 - 0.54*w.Groove - 0.32*w.Crack - 0.10*w.Gap
	ao *= 0.88 + 0.12*smoothstep(0, 1, s.Height*5)

	diffuse := 0.16 + 0.88*key + 0.29*fill + 0.10*rim
	c := scaleRGB(albedo, diffuse*ao)
	if exposeBase {
		c = addRGB(c, scaleRGB(rgb(0.090, 0.035, 0.010), fill))
	}

	rough := 0.86 - 0.40*w.Metal - 0.22*w.Deep + 0.10*w.Patina
	shininess := lerp(150, 18, rough)
	specAmt := 0.12 + 0.78*w.Metal + 0.34*w.Gap + 0.32*w.Crack + 0.16*w.Rim
	specAmt *= 0.72 + 0.28*w.Band
	h1 := lightKey.add(viewDir).normalized()
	h2 := lightFill.add(viewDir).normalized()
	s1 := math.Pow(math.Max(dot(n, h1), 0), shininess)
	s2 := math.Pow(math.Max(dot(n, h2), 0), shininess*0.72)
	glint := scaleRGB(specColor(), codeLobe(specAmt*(0.82*s1+0.20*s2)))

	fresnel := math.Pow(1-math.Max(dot(n, viewDir), 0), 3)
	glint = addRGB(glint, scaleRGB(specColor(), fresnel*(0.07+0.18*w.Metal)))
	glint = addRGB(glint, scaleRGB(specColor(), 0.055*w.Groove*key))
	c = addRGB(c, glint)

	// A cool sky bounce reads as verdigris and keeps recesses legible.
	c = addRGB(c, scaleRGB(rgb(0.025, 0.075, 0.065), math.Max(n.y, 0)*w.Patina))
	return c
}

func codeLobe(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return v
}

func toneMap(c [3]float64) [3]float64 {
	const exposure = 1.06
	for i := range c {
		c[i] = 1 - math.Exp(-math.Max(c[i]*exposure, 0))
	}
	return c
}

func toSRGB(v float64) uint8 {
	v = clamp01(v)
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(clamp01(v) * 255))
}

func setPixel(img *image.RGBA, x, y int, c [3]float64) {
	o := img.PixOffset(x, y)
	img.Pix[o+0] = toSRGB(c[0])
	img.Pix[o+1] = toSRGB(c[1])
	img.Pix[o+2] = toSRGB(c[2])
	img.Pix[o+3] = 255
}

func newCanvas(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img
}

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func rgba8(c [3]float64) color.RGBA {
	return color.RGBA{toSRGB(c[0]), toSRGB(c[1]), toSRGB(c[2]), 255}
}
