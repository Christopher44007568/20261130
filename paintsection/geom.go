package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// RGBA builds an opaque color from 8-bit channels.
func RGBA(r, g, b uint8) color.Color {
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// Point is an integer 2D point.
type Point struct{ X, Y int }

// FPoint is a floating-point 2D point.
type FPoint struct{ X, Y float64 }

// Canvas wraps an RGBA image with software drawing primitives.
type Canvas struct {
	Img *image.RGBA
	W   int
	H   int
}

func NewCanvas(w, h int, bg color.Color) *Canvas {
	c := &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h)), W: w, H: h}
	c.FillRect(0, 0, w, h, bg)
	return c
}

func (c *Canvas) Set(x, y int, col color.Color) {
	if x >= 0 && y >= 0 && x < c.W && y < c.H {
		c.Img.Set(x, y, col)
	}
}

func (c *Canvas) FillRect(x, y, w, h int, col color.Color) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.Set(i, j, col)
		}
	}
}

func (c *Canvas) FrameRect(x, y, w, h, t int, col color.Color) {
	c.FillRect(x, y, w, t, col)
	c.FillRect(x, y+h-t, w, t, col)
	c.FillRect(x, y, t, h, col)
	c.FillRect(x+w-t, y, t, h, col)
}

// Line draws an anti-aliased-free 1-pixel line (Bresenham).
func (c *Canvas) Line(x0, y0, x1, y1 int, col color.Color) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		c.Set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// ThickLine rasterizes a line with the given pixel width as parallel strokes.
func (c *Canvas) ThickLine(x0, y0, x1, y1, width int, col color.Color) {
	if width <= 1 {
		c.Line(x0, y0, x1, y1, col)
		return
	}
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	nx, ny := -dy/length, dx/length
	r := float64(width) / 2
	for off := -r; off <= r; off += 0.5 {
		ox, oy := int(math.Round(nx*off)), int(math.Round(ny*off))
		c.Line(x0+ox, y0+oy, x1+ox, y1+oy, col)
	}
}

func (c *Canvas) Polyline(pts []Point, width int, col color.Color) {
	for i := 0; i+1 < len(pts); i++ {
		c.ThickLine(pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y, width, col)
	}
}

// FillCircle fills a disc centered at (cx,cy) with radius r.
func (c *Canvas) FillCircle(cx, cy, r int, col color.Color) {
	rr := r * r
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= rr {
				c.Set(cx+x, cy+y, col)
			}
		}
	}
}

// Ring strokes a circle using the midpoint algorithm.
func (c *Canvas) Ring(cx, cy, r, width int, col color.Color) {
	if r <= 0 {
		return
	}
	outer := r + width/2
	inner := outer - width + 1
	if inner < 0 {
		inner = 0
	}
	for y := -outer; y <= outer; y++ {
		for x := -outer; x <= outer; x++ {
			dd := x*x + y*y
			if dd <= outer*outer && dd >= inner*inner {
				c.Set(cx+x, cy+y, col)
			}
		}
	}
}

// FilledPolygon fills a polygon with a horizontal scanline fill.
func (c *Canvas) FilledPolygon(pts []Point, col color.Color) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0].Y, pts[0].Y
	for _, p := range pts[1:] {
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	for sy := minY; sy <= maxY; sy++ {
		var xs []int
		for i := 0; i < len(pts); i++ {
			a := pts[i]
			b := pts[(i+1)%len(pts)]
			if (a.Y <= sy && b.Y > sy) || (b.Y <= sy && a.Y > sy) {
				t := float64(sy-a.Y) / float64(b.Y-a.Y)
				xs = append(xs, int(math.Round(float64(a.X)+t*float64(b.X-a.X))))
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			l, r := xs[i], xs[i+1]
			if l > r {
				l, r = r, l
			}
			for x := l; x <= r; x++ {
				c.Set(x, sy, col)
			}
		}
	}
}

// DashedLine draws a horizontal or vertical dashed line.
func (c *Canvas) DashedLine(x0, y0, x1, y1, dash, gap, width int, col color.Color) {
	if y0 == y1 {
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		for x := x0; x < x1; x += dash + gap {
			c.ThickLine(x, y0, minInt(x+dash, x1), y0, width, col)
		}
	} else if x0 == x1 {
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		for y := y0; y < y1; y += dash + gap {
			c.ThickLine(x0, y, x0, minInt(y+dash, y1), width, col)
		}
	}
}

func (c *Canvas) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Img)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// Blend mixes two colors by factor t in [0,1].
func Blend(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return color.RGBA{
		R: clampByte((float64(ar>>8)*(1-t) + float64(br>>8)*t)),
		G: clampByte((float64(ag>>8)*(1-t) + float64(bg>>8)*t)),
		B: clampByte((float64(ab>>8)*(1-t) + float64(bb>>8)*t)),
		A: 255,
	}
}

// Shade scales a color toward black (f<1) or white (f>1).
func Shade(col color.Color, f float64) color.Color {
	r, g, b, _ := col.RGBA()
	return color.RGBA{
		R: clampByte(float64(r>>8) * f),
		G: clampByte(float64(g>>8) * f),
		B: clampByte(float64(b>>8) * f),
		A: 255,
	}
}
