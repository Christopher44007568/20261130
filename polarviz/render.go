package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
)

// Canvas is a minimal raster surface built on the standard library only.
type Canvas struct {
	Img *image.RGBA
	W   int
	H   int
}

func NewCanvas(w, h int, bg color.RGBA) *Canvas {
	c := &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h)), W: w, H: h}
	for i := range c.Img.Pix {
		c.Img.Pix[i] = 0
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c.Img.SetRGBA(x, y, bg)
		}
	}
	return c
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x >= 0 && x < c.W && y >= 0 && y < c.H {
		c.Img.SetRGBA(x, y, col)
	}
}

// Disk stamps a filled circle (used for thick polylines and markers).
func (c *Canvas) Disk(cx, cy, r float64, col color.RGBA) {
	x0 := int(math.Floor(cx - r))
	x1 := int(math.Ceil(cx + r))
	y0 := int(math.Floor(cy - r))
	y1 := int(math.Ceil(cy + r))
	r2 := r * r
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= r2 {
				c.Set(x, y, col)
			}
		}
	}
}

// Line draws a segment as a chain of disks, giving it round joints.
func (c *Canvas) Line(a, b XY, width float64, col color.RGBA) {
	d := math.Hypot(b.X-a.X, b.Y-a.Y)
	steps := int(math.Ceil(d / 0.5))
	if steps < 1 {
		steps = 1
	}
	r := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.Disk(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t, r, col)
	}
}

// Polyline draws a connected run of map-space points.
func (c *Canvas) Polyline(pts []XY, width float64, col color.RGBA) {
	for i := 1; i < len(pts); i++ {
		c.Line(pts[i-1], pts[i], width, col)
	}
}

// Circle outlines a circle by stamping disks along its circumference.
func (c *Canvas) Circle(cx, cy, r, width float64, col color.RGBA) {
	steps := int(math.Ceil(2 * math.Pi * r / 0.5))
	if steps < 16 {
		steps = 16
	}
	for i := 0; i < steps; i++ {
		a := 2 * math.Pi * float64(i) / float64(steps)
		c.Disk(cx+r*math.Cos(a), cy+r*math.Sin(a), width/2, col)
	}
}

// FillPolygon fills a map-space polygon with the even-odd rule via
// scanline intersection. Points far outside the canvas are fine.
func (c *Canvas) FillPolygon(poly []XY, col color.RGBA) {
	n := len(poly)
	if n < 3 {
		return
	}
	yMin, yMax := poly[0].Y, poly[0].Y
	for _, p := range poly[1:] {
		yMin = math.Min(yMin, p.Y)
		yMax = math.Max(yMax, p.Y)
	}
	y0 := int(math.Max(0, math.Floor(yMin)))
	y1 := int(math.Min(float64(c.H-1), math.Ceil(yMax)))
	for y := y0; y <= y1; y++ {
		fy := float64(y) + 0.5
		var xs []float64
		for i := 0; i < n; i++ {
			a, b := poly[i], poly[(i+1)%n]
			if (a.Y <= fy) == (b.Y <= fy) {
				continue
			}
			t := (fy - a.Y) / (b.Y - a.Y)
			xs = append(xs, a.X+t*(b.X-a.X))
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			xa := int(math.Max(0, math.Ceil(xs[k]-0.5)))
			xb := int(math.Min(float64(c.W-1), math.Floor(xs[k+1]-0.5)))
			for x := xa; x <= xb; x++ {
				c.Set(x, y, col)
			}
		}
	}
}

// SavePNG writes the canvas to a PNG file (stdlib encoder, zero deps).
func (c *Canvas) SavePNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Img)
}
