package main

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

// RenderMode selects the floor reflection treatment.
type RenderMode int

const (
	ModeNone    RenderMode = iota // matte floor, no reflection
	ModeMirror                    // full mirror polish everywhere
	ModeFrosted                   // per-zone roughness (polished / satin / frosted)
)

const (
	maxDepth      = 3
	ssaa          = 2 // 2x2 supersampling
	glossySamples = 6 // jittered reflection rays for frosted zones
	fogDensity    = 0.022
)

var (
	fogColor = V(0.13, 0.125, 0.115)
	ambient  = V(0.23, 0.23, 0.24)
)

type Camera struct {
	Origin    Vec3
	LowerLeft Vec3
	Horiz     Vec3
	Vert      Vec3
}

func NewCamera(from, to Vec3, fovDeg, aspect float64) Camera {
	h := math.Tan(fovDeg * math.Pi / 360)
	w := from.Sub(to).Norm()
	u := V(0, 1, 0).Cross(w).Norm()
	v := w.Cross(u)
	cam := Camera{Origin: from, Horiz: u.Mul(2 * h * aspect), Vert: v.Mul(2 * h)}
	cam.LowerLeft = from.Sub(cam.Horiz.Mul(0.5)).Sub(cam.Vert.Mul(0.5)).Sub(w)
	return cam
}

func (c Camera) Ray(s, t float64) Ray {
	return Ray{Orig: c.Origin,
		Dir: c.LowerLeft.Add(c.Horiz.Mul(s)).Add(c.Vert.Mul(t)).Sub(c.Origin).Norm()}
}

type Renderer struct {
	Scene         *Scene
	Cam           Camera
	Mode          RenderMode
	Width, Height int
}

// trace returns the linear-space radiance along r, with per-segment
// distance fog applied so depth reads clearly (including inside reflections).
func (rt *Renderer) trace(r Ray, depth int, rng *Rng) Vec3 {
	h, ok := rt.Scene.Intersect(r, 1e-4, 1e9)
	if !ok {
		t := 0.5*r.Dir.Y + 0.5
		return mixVec(V(0.05, 0.05, 0.055), V(0.10, 0.10, 0.105), t)
	}
	var col Vec3
	if fl, isFloor := h.Shape.(Floor); isFloor {
		col = rt.shadeFloor(fl, h, r, depth, rng)
	} else {
		col = rt.shadeSolid(h, r, depth, rng)
	}
	return mixVec(col, fogColor, 1-math.Exp(-h.T*fogDensity))
}

func (rt *Renderer) lighting(p, n Vec3) Vec3 {
	sum := ambient
	for _, l := range rt.Scene.Lights {
		L := l.Pos.Sub(p)
		d := L.Len()
		dir := L.Mul(1 / d)
		ndl := n.Dot(dir)
		if ndl <= 0 {
			continue
		}
		if rt.Scene.Occluded(Ray{Orig: p.Add(n.Mul(1e-4)), Dir: dir}, d) {
			continue
		}
		sum = sum.Add(l.Color.Mul(ndl * l.Intensity / (1 + 0.16*d*d)))
	}
	return sum
}

func (rt *Renderer) specular(h Hit, r Ray) Vec3 {
	if h.Mat.Rough >= 0.99 {
		return Vec3{}
	}
	var sum Vec3
	view := r.Dir.Neg()
	for _, l := range rt.Scene.Lights {
		L := l.Pos.Sub(h.P)
		d := L.Len()
		dir := L.Mul(1 / d)
		if h.N.Dot(dir) <= 0 ||
			rt.Scene.Occluded(Ray{Orig: h.P.Add(h.N.Mul(1e-4)), Dir: dir}, d) {
			continue
		}
		hv := dir.Add(view).Norm()
		sum = sum.Add(l.Color.Mul(math.Pow(clamp(h.N.Dot(hv), 0, 1), 80) * 0.25))
	}
	return sum
}

func (rt *Renderer) shadeSolid(h Hit, r Ray, depth int, rng *Rng) Vec3 {
	col := h.Mat.Color.MulV(rt.lighting(h.P, h.N)).Add(h.Mat.Emissive).Add(rt.specular(h, r))
	if h.Mat.Reflect > 0.001 && depth < maxDepth {
		rd := reflectVec(r.Dir, h.N).Norm()
		rc := rt.trace(Ray{Orig: h.P.Add(h.N.Mul(1e-4)), Dir: rd}, depth+1, rng)
		cos := clamp(-r.Dir.Dot(h.N), 0, 1)
		f := h.Mat.Reflect + (1-h.Mat.Reflect)*math.Pow(1-cos, 5)
		col = mixVec(col, rc, clamp(f, 0, 1))
	}
	return col
}

// shadeFloor blends the lit floor albedo with the reflected scene. The
// warning-line attenuation (lineKeep) and emissive term guarantee the safety
// stripes stay readable no matter how strong the reflection is.
func (rt *Renderer) shadeFloor(fl Floor, h Hit, r Ray, depth int, rng *Rng) Vec3 {
	albedo, refl, rough, lineKeep, emissive := fl.Surface(h.P)
	switch rt.Mode {
	case ModeNone:
		refl = 0
	case ModeMirror:
		refl = 0.92
		if lineKeep == 1 { // warning paint keeps its rough finish
			rough = 0.015
		}
	}
	refl *= lineKeep

	base := albedo.MulV(rt.lighting(h.P, h.N)).Add(emissive)
	if refl <= 0.001 || depth >= maxDepth {
		return base
	}
	cos := clamp(-r.Dir.Dot(h.N), 0, 1)
	f := refl + (1-refl)*math.Pow(1-cos, 5) // Schlick fresnel
	f = clamp(f, 0, 0.96)

	rd := reflectVec(r.Dir, h.N)
	samples := 1
	if rt.Mode == ModeFrosted && rough > 0.05 {
		samples = glossySamples
	}
	var rc Vec3
	for i := 0; i < samples; i++ {
		dir := rd
		if rough > 0.001 {
			dir = jitterReflect(rd, h.N, rough, rng)
		}
		rc = rc.Add(rt.trace(Ray{Orig: h.P.Add(h.N.Mul(1e-4)), Dir: dir}, depth+1, rng))
	}
	return mixVec(base, rc.Mul(1/float64(samples)), f)
}

// jitterReflect perturbs the mirror direction inside a cone scaled by
// roughness, producing the blurred look of frosted/anti-slip finishes.
func jitterReflect(rd, n Vec3, rough float64, rng *Rng) Vec3 {
	t := n.Cross(V(0, 0, 1))
	if t.Len() < 1e-6 {
		t = n.Cross(V(1, 0, 0))
	}
	t = t.Norm()
	b := n.Cross(t)
	d := rd.
		Add(t.Mul((rng.Float()*2 - 1) * rough * 0.6)).
		Add(b.Mul((rng.Float()*2 - 1) * rough * 0.6))
	if d.Y < 0.02 { // keep the ray above the floor plane
		d.Y = 0.02 + 0.05*rng.Float()
	}
	return d.Norm()
}

func (rt *Renderer) Render() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, rt.Width, rt.Height))
	rows := make(chan int, rt.Height)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				rng := NewRng(uint64(y)*7919 + uint64(rt.Mode)*104729 + 1)
				for x := 0; x < rt.Width; x++ {
					var col Vec3
					for sy := 0; sy < ssaa; sy++ {
						for sx := 0; sx < ssaa; sx++ {
							u := (float64(x) + (float64(sx)+0.5)/ssaa) / float64(rt.Width)
							v := 1 - (float64(y)+(float64(sy)+0.5)/ssaa)/float64(rt.Height)
							col = col.Add(rt.trace(rt.Cam.Ray(u, v), 0, rng))
						}
					}
					img.SetRGBA(x, y, toRGBA(col.Mul(1.0/(ssaa*ssaa))))
				}
			}
		}()
	}
	for y := 0; y < rt.Height; y++ {
		rows <- y
	}
	close(rows)
	wg.Wait()
	return img
}

func toRGBA(c Vec3) color.RGBA {
	enc := func(x float64) uint8 {
		x = x / (1 + x) // Reinhard tone map
		return uint8(math.Pow(clamp(x, 0, 1), 1/2.2)*255 + 0.5)
	}
	return color.RGBA{R: enc(c.X), G: enc(c.Y), B: enc(c.Z), A: 255}
}
