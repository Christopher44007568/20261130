package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// RGBA is a straight-alpha color with 0..255 channels.
type RGBA struct {
	R, G, B, A uint8
}

func rgb(r, g, b uint8) RGBA { return RGBA{r, g, b, 255} }

func withAlpha(c RGBA, a uint8) RGBA { c.A = a; return c }

// Canvas is a float64 accumulation buffer for supersampled rendering.
type Canvas struct {
	W, H int
	Pix  []float64 // 4 channels per pixel, premultiplied-ish accumulation
}

func NewCanvas(w, h int, bg RGBA) *Canvas {
	c := &Canvas{W: w, H: h, Pix: make([]float64, w*h*4)}
	for i := 0; i < w*h; i++ {
		c.Pix[i*4+0] = float64(bg.R)
		c.Pix[i*4+1] = float64(bg.G)
		c.Pix[i*4+2] = float64(bg.B)
		c.Pix[i*4+3] = 255
	}
	return c
}

// Set blends a color over the pixel using source-over alpha compositing.
func (c *Canvas) Set(x, y int, col RGBA) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	i := (y*c.W + x) * 4
	a := float64(col.A) / 255
	ia := 1 - a
	c.Pix[i+0] = float64(col.R)*a + c.Pix[i+0]*ia
	c.Pix[i+1] = float64(col.G)*a + c.Pix[i+1]*ia
	c.Pix[i+2] = float64(col.B)*a + c.Pix[i+2]*ia
	c.Pix[i+3] = 255
}

// Add accumulates light (additive glow) clamped per channel.
func (c *Canvas) Add(x, y int, col RGBA, k float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	i := (y*c.W + x) * 4
	c.Pix[i+0] = math.Min(255, c.Pix[i+0]+float64(col.R)*k)
	c.Pix[i+1] = math.Min(255, c.Pix[i+1]+float64(col.G)*k)
	c.Pix[i+2] = math.Min(255, c.Pix[i+2]+float64(col.B)*k)
}

// Get returns the current 8-bit pixel value (for verification probes).
func (c *Canvas) Get(x, y int) RGBA {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return RGBA{}
	}
	i := (y*c.W + x) * 4
	return RGBA{uint8(c.Pix[i]), uint8(c.Pix[i+1]), uint8(c.Pix[i+2]), 255}
}

func (c *Canvas) Line(x0, y0, x1, y1 float64, col RGBA, width float64) {
	d := math.Hypot(x1-x0, y1-y0)
	steps := int(d*1.5) + 1
	r := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + (x1-x0)*t
		y := y0 + (y1-y0)*t
		c.Disc(x, y, r, col)
	}
}

func (c *Canvas) Disc(cx, cy, r float64, col RGBA) {
	ir := int(math.Ceil(r))
	for y := -ir; y <= ir; y++ {
		for x := -ir; x <= ir; x++ {
			d := math.Hypot(float64(x), float64(y))
			if d <= r+0.5 {
				// 1px anti-aliased edge
				edge := r + 0.5 - d
				cc := col
				if edge < 1 {
					cc.A = uint8(float64(col.A) * edge)
				}
				c.Set(int(cx)+x, int(cy)+y, cc)
			}
		}
	}
}

func (c *Canvas) Ring(cx, cy, r float64, col RGBA, width float64) {
	ir := int(math.Ceil(r + width))
	for y := -ir; y <= ir; y++ {
		for x := -ir; x <= ir; x++ {
			d := math.Hypot(float64(x), float64(y))
			if math.Abs(d-r) <= width/2+0.5 {
				c.Set(int(cx)+x, int(cy)+y, col)
			}
		}
	}
}

func (c *Canvas) FillRect(x0, y0, x1, y1 float64, col RGBA) {
	ix0, iy0 := int(math.Round(x0)), int(math.Round(y0))
	ix1, iy1 := int(math.Round(x1)), int(math.Round(y1))
	for y := iy0; y <= iy1; y++ {
		for x := ix0; x <= ix1; x++ {
			c.Set(x, y, col)
		}
	}
}

func (c *Canvas) Rect(x0, y0, x1, y1 float64, col RGBA, width float64) {
	c.Line(x0, y0, x1, y0, col, width)
	c.Line(x1, y0, x1, y1, col, width)
	c.Line(x1, y1, x0, y1, col, width)
	c.Line(x0, y1, x0, y0, col, width)
}

// FillPoly fills a polygon with the even-odd rule (screen coords).
func (c *Canvas) FillPoly(pts [][2]float64, col RGBA) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts {
		if p[1] < minY {
			minY = p[1]
		}
		if p[1] > maxY {
			maxY = p[1]
		}
	}
	for y := int(minY); y <= int(maxY)+1; y++ {
		fy := float64(y) + 0.5
		var xs []float64
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[i], pts[j]
			if (a[1] > fy) != (b[1] > fy) {
				xs = append(xs, (b[0]-a[0])*(fy-a[1])/(b[1]-a[1])+a[0])
			}
		}
		for k := 0; k+1 < len(xs); k += 2 {
			if xs[k] > xs[k+1] {
				xs[k], xs[k+1] = xs[k+1], xs[k]
			}
			for x := int(xs[k]); x <= int(xs[k+1]); x++ {
				c.Set(x, y, col)
			}
		}
	}
}

// Polyline strokes a world-space polyline through the camera.
func (c *Canvas) Polyline(cam Camera, pts []Vec2, col RGBA, width float64, closed bool) {
	n := len(pts)
	if n < 2 {
		return
	}
	segs := n - 1
	if closed {
		segs = n
	}
	for i := 0; i < segs; i++ {
		a := pts[i]
		b := pts[(i+1)%n]
		x0, y0 := cam.Project(a)
		x1, y1 := cam.Project(b)
		c.Line(x0, y0, x1, y1, col, width)
	}
}

// Downsample averages sxs blocks of src into a new canvas.
func Downsample(src *Canvas, s int) *Canvas {
	w, h := src.W/s, src.H/s
	out := NewCanvas(w, h, RGBA{})
	inv := 1 / float64(s*s)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var acc [4]float64
			for dy := 0; dy < s; dy++ {
				for dx := 0; dx < s; dx++ {
					i := ((y*s+dy)*src.W + x*s + dx) * 4
					acc[0] += src.Pix[i]
					acc[1] += src.Pix[i+1]
					acc[2] += src.Pix[i+2]
					acc[3] += src.Pix[i+3]
				}
			}
			o := (y*w + x) * 4
			out.Pix[o] = acc[0] * inv
			out.Pix[o+1] = acc[1] * inv
			out.Pix[o+2] = acc[2] * inv
			out.Pix[o+3] = 255
		}
	}
	return out
}

// SavePNG writes the canvas as an 8-bit PNG.
func (c *Canvas) SavePNG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			i := (y*c.W + x) * 4
			img.SetRGBA(x, y, color.RGBA{
				uint8(clamp(c.Pix[i])), uint8(clamp(c.Pix[i+1])),
				uint8(clamp(c.Pix[i+2])), 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
