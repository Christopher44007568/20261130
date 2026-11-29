package main

import (
	"image"
	"image/color"
	"math"
)

type rgb struct{ R, G, B, A uint8 }

func (c rgb) rgba() color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }

var (
	white = rgb{255, 255, 255, 255}
	black = rgb{20, 20, 20, 255}
	gray  = rgb{150, 150, 150, 255}
	lgray = rgb{210, 210, 210, 255}
)

type canvas struct{ img *image.RGBA }

func newCanvas(w, h int, bg rgb) *canvas {
	c := &canvas{image.NewRGBA(image.Rect(0, 0, w, h))}
	for i := 0; i < len(c.img.Pix); i += 4 {
		c.img.Pix[i+0], c.img.Pix[i+1] = bg.R, bg.G
		c.img.Pix[i+2], c.img.Pix[i+3] = bg.B, 255
	}
	return c
}

func (c *canvas) set(x, y int, col rgb) {
	if image.Pt(x, y).In(c.img.Bounds()) {
		c.img.SetRGBA(x, y, col.rgba())
	}
}

// blend alpha-composites col over the destination pixel.
func (c *canvas) blend(x, y int, col rgb, a float64) {
	if !image.Pt(x, y).In(c.img.Bounds()) {
		return
	}
	o := c.img.RGBAAt(x, y)
	mix := func(d, s uint8) uint8 {
		return uint8(float64(d)*(1-a) + float64(s)*a)
	}
	c.img.SetRGBA(x, y, rgb{mix(o.R, col.R), mix(o.G, col.G), mix(o.B, col.B), 255}.rgba())
}

func (c *canvas) line(x0, y0, x1, y1 int, col rgb) {
	c.lineA(x0, y0, x1, y1, col, 1)
}

// lineA draws a Bresenham line alpha-blended over the background.
func (c *canvas) lineA(x0, y0, x1, y1 int, col rgb, a float64) {
	dx := int(math.Abs(float64(x1 - x0)))
	dy := -int(math.Abs(float64(y1 - y0)))
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		c.blend(x0, y0, col, a)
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

func (c *canvas) fillRect(x0, y0, x1, y1 int, col rgb) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.set(x, y, col)
		}
	}
}

// fillTriFlat fills a triangle with a single colour.
func (c *canvas) fillTriFlat(p [3][2]float64, col rgb) {
	c.fillTri(p, [3]float64{}, func(float64) rgb { return col }, false)
}

// fillTriSmooth fills a triangle, interpolating the scalar field v
// by barycentric coordinates and mapping it through cmap.
func (c *canvas) fillTriSmooth(p [3][2]float64, v [3]float64, cmap func(float64) rgb) {
	c.fillTri(p, v, cmap, true)
}

func (c *canvas) fillTri(p [3][2]float64, v [3]float64, cmap func(float64) rgb, smooth bool) {
	minX := math.Floor(math.Min(p[0][0], math.Min(p[1][0], p[2][0])))
	maxX := math.Ceil(math.Max(p[0][0], math.Max(p[1][0], p[2][0])))
	minY := math.Floor(math.Min(p[0][1], math.Min(p[1][1], p[2][1])))
	maxY := math.Ceil(math.Max(p[0][1], math.Max(p[1][1], p[2][1])))
	d := (p[1][1]-p[2][1])*(p[0][0]-p[2][0]) + (p[2][0]-p[1][0])*(p[0][1]-p[2][1])
	if d == 0 {
		return
	}
	for py := int(minY); py <= int(maxY); py++ {
		for px := int(minX); px <= int(maxX); px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			w0 := ((p[1][1]-p[2][1])*(fx-p[2][0]) + (p[2][0]-p[1][0])*(fy-p[2][1])) / d
			w1 := ((p[2][1]-p[0][1])*(fx-p[2][0]) + (p[0][0]-p[2][0])*(fy-p[2][1])) / d
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			if smooth {
				c.set(px, py, cmap(w0*v[0]+w1*v[1]+w2*v[2]))
			} else {
				c.set(px, py, cmap(0))
			}
		}
	}
}

// jet maps t in [0,1] to a blue-cyan-green-yellow-red ramp.
func jet(t float64) rgb {
	clamp := func(x float64) uint8 {
		if x < 0 {
			return 0
		}
		if x > 1 {
			return 255
		}
		return uint8(x*255 + 0.5)
	}
	return rgb{
		clamp(1.5 - math.Abs(4*t-3)),
		clamp(1.5 - math.Abs(4*t-2)),
		clamp(1.5 - math.Abs(4*t-1)),
		255,
	}
}

// contourTri draws the iso-line of level inside one triangle
// (marching-triangles: a level cuts a triangle in 0 or 1 segment).
func (c *canvas) contourTri(p [3][2]float64, v [3]float64, level float64, col rgb) {
	var pts [2][2]float64
	n := 0
	for k := 0; k < 3; k++ {
		a, b := k, (k+1)%3
		da, db := v[a]-level, v[b]-level
		if da == 0 && db == 0 {
			continue // edge lies on the level; skip to avoid duplicates
		}
		if da*db < 0 {
			t := da / (da - db)
			pts[n][0] = p[a][0] + t*(p[b][0]-p[a][0])
			pts[n][1] = p[a][1] + t*(p[b][1]-p[a][1])
			n++
		}
	}
	if n == 2 {
		c.line(int(pts[0][0]), int(pts[0][1]), int(pts[1][0]), int(pts[1][1]), col)
	}
}
