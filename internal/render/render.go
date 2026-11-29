package render

import (
	"image"
	"math"

	"terrainrelief/internal/mathutil"
	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

type Style int

const (
	Satellite Style = iota
	ScaleOverlay
)

type Projection int

const (
	Correct Projection = iota
	FlatPlane
)

type Options struct {
	Width      int
	Height     int
	SS         int
	Style      Style
	Projection Projection
}

type RGB struct {
	R, G, B float64
}

func mix(a, b RGB, t float64) RGB {
	t = mathutil.Clamp01(t)
	return RGB{
		R: mathutil.Lerp(a.R, b.R, t),
		G: mathutil.Lerp(a.G, b.G, t),
		B: mathutil.Lerp(a.B, b.B, t),
	}
}

func scale(a RGB, s float64) RGB {
	return RGB{a.R * s, a.G * s, a.B * s}
}

func add(a, b RGB) RGB {
	return RGB{a.R + b.R, a.G + b.G, a.B + b.B}
}

func clampColor(c RGB) RGB {
	return RGB{
		R: mathutil.Clamp(c.R, 0, 1),
		G: mathutil.Clamp(c.G, 0, 1),
		B: mathutil.Clamp(c.B, 0, 1),
	}
}

func Render(ter *terrain.Terrain, tex *satellite.Texture, cam Camera, opt Options) *image.RGBA {
	if opt.Width <= 0 {
		opt.Width = 600
	}
	if opt.Height <= 0 {
		opt.Height = 400
	}
	if opt.SS <= 0 {
		opt.SS = 2
	}
	rw, rh := opt.Width*opt.SS, opt.Height*opt.SS
	projected := make([]projectedVertex, len(ter.Verts))
	for i, v := range ter.Verts {
		projected[i] = cam.project(v, rw, rh)
	}
	target := newTarget(rw, rh)
	target.background(cam)
	plane := make([]Vec3, rw*rh)
	if opt.Projection == FlatPlane {
		for y := 0; y < rh; y++ {
			for x := 0; x < rw; x++ {
				p, _ := cam.PlanePoint(float64(x), float64(y), float64(rw), float64(rh))
				plane[y*rw+x] = p
			}
		}
	}
	rasterize(ter, tex, cam, opt, target, projected, plane)
	return target.resolve(opt.Width, opt.Height, opt.SS)
}

type target struct {
	width, height int
	color         []RGB
	depth         []float64
}

func newTarget(w, h int) *target {
	t := &target{
		width:  w,
		height: h,
		color:  make([]RGB, w*h),
		depth:  make([]float64, w*h),
	}
	for i := range t.depth {
		t.depth[i] = math.Inf(1)
	}
	return t
}

func (t *target) background(cam Camera) {
	top := RGB{0.84, 0.84, 0.80}
	horizon := RGB{0.66, 0.73, 0.75}
	seaFar := RGB{0.58, 0.69, 0.72}
	for y := 0; y < t.height; y++ {
		for x := 0; x < t.width; x++ {
			idx := y*t.width + x
			_, dir := cam.Ray(float64(x), float64(y), float64(t.width), float64(t.height))
			if !cam.Orthographic && dir.Y >= -0.0015 {
				t.color[idx] = mix(top, horizon, mathutil.Smoothstep(0, 0.55, float64(y)/float64(t.height)))
				continue
			}
			p, ok := cam.PlanePoint(float64(x), float64(y), float64(t.width), float64(t.height))
			if !ok {
				t.color[idx] = horizon
				continue
			}
			c := oceanColor(p.X, p.Z)
			if !cam.Orthographic {
				dist := p.Sub(cam.Eye).Length()
				c = mix(c, seaFar, mathutil.Smoothstep(18000, 75000, dist)*0.86)
			}
			t.color[idx] = c
		}
	}
}

func (t *target) resolve(outW, outH, ss int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, outW, outH))
	inv := 1 / float64(ss*ss)
	for y := 0; y < outH; y++ {
		for x := 0; x < outW; x++ {
			var sum RGB
			for oy := 0; oy < ss; oy++ {
				for ox := 0; ox < ss; ox++ {
					c := t.color[(y*ss+oy)*t.width+x*ss+ox]
					sum = add(sum, c)
				}
			}
			sum = scale(sum, inv)
			sum = toneMap(sum)
			dst.SetRGBA(x, y, colorFromRGB(sum))
		}
	}
	return dst
}

func toneMap(c RGB) RGB {
	c = clampColor(c)
	// Gentle shoulder keeps sunlit ridges from clipping while preserving the
	// muted colours of the source orthophoto.
	return RGB{
		R: 1 - math.Exp(-c.R*2.05),
		G: 1 - math.Exp(-c.G*2.05),
		B: 1 - math.Exp(-c.B*2.05),
	}
}
