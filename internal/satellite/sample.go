package satellite

import (
	"image"
	"image/color"
	"math"

	"terrainrelief/internal/mathutil"
)

func downsample(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx()/2, b.Dy()/2
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, bl, a float64
			for oy := 0; oy < 2; oy++ {
				for ox := 0; ox < 2; ox++ {
					c := src.RGBAAt(2*x+ox, 2*y+oy)
					af := float64(c.A) / 255
					r += float64(c.R) * af
					g += float64(c.G) * af
					bl += float64(c.B) * af
					a += af
				}
			}
			if a < 1e-6 {
				continue
			}
			dst.SetRGBA(x, y, colorRGBA(r/a, g/a, bl/a, a/4*255))
		}
	}
	return dst
}

func colorRGBA(r, g, b, a float64) color.RGBA {
	return color.RGBA{
		R: uint8(mathutil.Clamp(r, 0, 255)),
		G: uint8(mathutil.Clamp(g, 0, 255)),
		B: uint8(mathutil.Clamp(b, 0, 255)),
		A: uint8(mathutil.Clamp(a, 0, 255)),
	}
}

type Color struct {
	R, G, B, A float64
}

func (t *Texture) Sample(u, v float64, lod int) Color {
	if u < 0 || u > 1 || v < 0 || v > 1 {
		return Color{}
	}
	if lod < 0 {
		lod = 0
	}
	if lod >= len(t.Levels) {
		lod = len(t.Levels) - 1
	}
	img := t.Levels[lod]
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	fx := mathutil.Clamp(u*float64(w)-0.5, 0, float64(w)-1)
	fy := mathutil.Clamp(v*float64(h)-0.5, 0, float64(h)-1)
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	x1, y1 := x0+1, y0+1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	tx, ty := fx-float64(x0), fy-float64(y0)
	c00, c10 := img.RGBAAt(x0, y0), img.RGBAAt(x1, y0)
	c01, c11 := img.RGBAAt(x0, y1), img.RGBAAt(x1, y1)
	return blend4(c00, c10, c01, c11, tx, ty)
}

func blend4(a, b, c, d interface {
	RGBA() (uint32, uint32, uint32, uint32)
}, tx, ty float64) Color {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	cr, cg, cb, ca := c.RGBA()
	dr, dg, db, da := d.RGBA()
	to8 := func(u uint32) float64 { return float64(u) / 257 }
	return Color{
		R: mathutil.Lerp(mathutil.Lerp(to8(ar), to8(br), tx), mathutil.Lerp(to8(cr), to8(dr), tx), ty),
		G: mathutil.Lerp(mathutil.Lerp(to8(ag), to8(bg), tx), mathutil.Lerp(to8(cg), to8(dg), tx), ty),
		B: mathutil.Lerp(mathutil.Lerp(to8(ab), to8(bb), tx), mathutil.Lerp(to8(cb), to8(db), tx), ty),
		A: mathutil.Lerp(mathutil.Lerp(to8(aa), to8(ba), tx), mathutil.Lerp(to8(ca), to8(da), tx), ty),
	}
}

// SamplePartitioned applies a larger reconstruction kernel in the two upper
// slope partitions. Flat ground needs only one bilinear footprint; steep
// ground uses rotated taps so a screen pixel does not collapse to a long
// single-axis texture strip.
func (t *Texture) SamplePartitioned(u, v float64, lod, partition int) Color {
	if partition <= 0 {
		return t.Sample(u, v, lod)
	}
	if partition == 1 {
		w, h := t.Levels[lod].Bounds().Dx(), t.Levels[lod].Bounds().Dy()
		du, dv := 0.38/float64(w), 0.38/float64(h)
		c := scaleColor(t.Sample(u, v, lod), 0.5)
		for _, o := range [][2]float64{{-du, -dv}, {du, dv}, {-du, dv}, {du, -dv}} {
			c = addScaled(c, t.Sample(u+o[0], v+o[1], lod), 0.125)
		}
		return c
	}
	w, h := t.Levels[lod].Bounds().Dx(), t.Levels[lod].Bounds().Dy()
	du, dv := 0.75/float64(w), 0.75/float64(h)
	c := t.Sample(u, v, lod)
	weights := [][3]float64{
		{-du, 0, 0.12}, {du, 0, 0.12}, {0, -dv, 0.12}, {0, dv, 0.12},
		{-du, -dv, 0.06}, {du, -dv, 0.06}, {-du, dv, 0.06}, {du, dv, 0.06},
	}
	c = scaleColor(c, 1-0.72)
	for _, o := range weights {
		c = addScaled(c, t.Sample(u+o[0], v+o[1], lod), o[2])
	}
	return c
}

func scaleColor(c Color, s float64) Color {
	c.R *= s
	c.G *= s
	c.B *= s
	c.A *= s
	return c
}

func addScaled(a, b Color, s float64) Color {
	a.R += b.R * s
	a.G += b.G * s
	a.B += b.B * s
	a.A += b.A * s
	return a
}
