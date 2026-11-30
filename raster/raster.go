// Package raster is a small CPU rasterizer used to preview the SVG scenes
// without any external renderer. It supports only the primitives emitted by
// the render package: clipped discs/rectangles, anti-aliased line strips and
// convex polygons. The delivered product remains the SVG files.
package raster

import (
	"image"
	"image/color"
	"math"
)

// Color is a straight-alpha RGBA value in [0,1].
type Color struct {
	R float64
	G float64
	B float64
	A float64
}

// Pt is a pixel-space point.
type Pt struct {
	X float64
	Y float64
}

// Image is the rasterization target.
type Image struct {
	W, H int
	Pix  []Color
}

// New allocates a blank image.
func New(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]Color, w*h)}
}

// Fill replaces every pixel with col.
func (im *Image) Fill(col Color) {
	for i := range im.Pix {
		im.Pix[i] = col
	}
}

// Clip constrains subsequent drawing. Circle clips keep the global view
// inside the globe; rectangular clips bound the regional viewport.
type Clip struct {
	Circle         bool
	Cx, Cy, R      float64
	X0, Y0, X1, Y1 float64
}

// DiscClip builds a circular clip.
func DiscClip(cx, cy, r float64) Clip {
	return Clip{Circle: true, Cx: cx, Cy: cy, R: r}
}

// RectClip builds an axis-aligned clip.
func RectClip(x0, y0, x1, y1 float64) Clip {
	return Clip{X0: x0, Y0: y0, X1: x1, Y1: y1}
}

func (cl Clip) allows(x, y float64) bool {
	if cl.Circle {
		return math.Hypot(x-cl.Cx, y-cl.Cy) <= cl.R
	}
	return x >= cl.X0 && x <= cl.X1 && y >= cl.Y0 && y <= cl.Y1
}

func (im *Image) blend(x, y int, col Color, cl Clip, hasClip bool) {
	if x < 0 || y < 0 || x >= im.W || y >= im.H {
		return
	}
	fx, fy := float64(x)+0.5, float64(y)+0.5
	if hasClip && !cl.allows(fx, fy) {
		return
	}
	dst := &im.Pix[y*im.W+x]
	sa, da := col.A, dst.A*(1-col.A)
	out := sa + da
	if out <= 0 {
		return
	}
	dst.R = (dst.R*da + col.R*sa) / out
	dst.G = (dst.G*da + col.G*sa) / out
	dst.B = (dst.B*da + col.B*sa) / out
	dst.A = out
}

// Disc fills a circle with edge anti-aliasing.
func (im *Image) Disc(cx, cy, r float64, col Color, cl Clip, hasClip bool) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			d := r - math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			if d > -0.6 {
				cov := math.Min(1, d+0.6)
				edge := col
				edge.A *= cov
				im.blend(x, y, edge, cl, hasClip)
			}
		}
	}
}

// Ring strokes a circle outline.
func (im *Image) Ring(cx, cy, r, width float64, col Color, cl Clip, hasClip bool) {
	steps := int(2*math.Pi*r) + 1
	for i := 0; i < steps; i++ {
		a := 2 * math.Pi * float64(i) / float64(steps)
		im.Disc(cx+r*math.Cos(a), cy+r*math.Sin(a), width/2, col, cl, hasClip)
	}
}

// Line strokes one segment with round caps via dense disc stamps.
func (im *Image) Line(a, b Pt, width float64, col Color, cl Clip, hasClip bool) {
	steps := int(math.Max(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		im.Disc(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t, width/2, col, cl, hasClip)
	}
}

// Polyline strokes each run independently; breaks represent limb cuts.
func (im *Image) Polyline(runs [][]Pt, width float64, col Color, cl Clip, hasClip bool) {
	for _, run := range runs {
		for i := 1; i < len(run); i++ {
			im.Line(run[i-1], run[i], width, col, cl, hasClip)
		}
	}
}

// Polygon fills a simple (possibly concave) polygon using a winding-number
// scanline test. Each scanline keeps every entering/leaving pair, which does
// not rely on the shape being convex.
func (im *Image) Polygon(pts []Pt, col Color, cl Clip, hasClip bool) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0].Y, pts[0].Y
	for _, p := range pts {
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	for y := int(minY); y <= int(maxY); y++ {
		sy := float64(y) + 0.5
		var crossings []float64
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[j], pts[i]
			if (a.Y > sy) == (b.Y > sy) || a.Y == b.Y {
				continue
			}
			crossings = append(crossings, a.X+(sy-a.Y)*(b.X-a.X)/(b.Y-a.Y))
		}
		sortFloat(crossings)
		for i := 0; i+1 < len(crossings); i += 2 {
			x0, x1 := crossings[i], crossings[i+1]
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			for x := int(x0); x <= int(x1); x++ {
				im.blend(x, y, col, cl, hasClip)
			}
		}
	}
}

func sortFloat(xs []float64) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j-1] > xs[j]; j-- {
			xs[j-1], xs[j] = xs[j], xs[j-1]
		}
	}
}

// RGBA converts the internal buffer to a standard image.RGBA.
func (im *Image) RGBA() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for i, p := range im.Pix {
		out.SetRGBA(i%im.W, i/im.W, color.RGBA{
			R: byte8(p.R * p.A),
			G: byte8(p.G * p.A),
			B: byte8(p.B * p.A),
			A: byte8(p.A),
		})
	}
	return out
}

func byte8(x float64) uint8 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 255
	}
	return uint8(x*255 + 0.5)
}
