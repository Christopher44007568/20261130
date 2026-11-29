package main

import (
	"image"
	"image/color"
	"math"
)

// canvas is a tiny software rasteriser over image.RGBA with a world->screen
// transform (scale + offset).
type canvas struct {
	img           *image.RGBA
	scale, ox, oy float64
}

func newCanvas(w, h int, bg color.RGBA) *canvas {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, 255
	}
	return &canvas{img: img, scale: 1}
}

func (c *canvas) sx(x float64) int { return int(math.Round(x*c.scale + c.ox)) }
func (c *canvas) sy(y float64) int { return int(math.Round(y*c.scale + c.oy)) }

func blend(dst *color.RGBA, src color.RGBA, a float64) {
	dst.R = uint8(float64(dst.R)*(1-a) + float64(src.R)*a)
	dst.G = uint8(float64(dst.G)*(1-a) + float64(src.G)*a)
	dst.B = uint8(float64(dst.B)*(1-a) + float64(src.B)*a)
}

func (c *canvas) set(x, y int, col color.RGBA) {
	if (image.Point{X: x, Y: y}).In(c.img.Rect) {
		c.img.SetRGBA(x, y, col)
	}
}

// mix draws a pixel blended toward col by a (0..1).
func (c *canvas) mix(x, y int, col color.RGBA, a float64) {
	if !(image.Point{X: x, Y: y}).In(c.img.Rect) {
		return
	}
	cur := c.img.RGBAAt(x, y)
	blend(&cur, col, a)
	c.img.SetRGBA(x, y, cur)
}

// line draws a world-space line with thickness (Bresenham + disc stamp).
func (c *canvas) line(a, b Pt, w float64, col color.RGBA) {
	x0, y0 := c.sx(a.X), c.sy(a.Y)
	x1, y1 := c.sx(b.X), c.sy(b.Y)
	r := int(w * c.scale / 2)
	dx := int(math.Abs(float64(x1 - x0)))
	dy := -int(math.Abs(float64(y1 - y0)))
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		c.disc(x0, y0, r, col)
		if x0 == x1 && y0 == y1 {
			break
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

func (c *canvas) disc(cx, cy, r int, col color.RGBA) {
	if r <= 0 {
		c.set(cx, cy, col)
		return
	}
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				c.set(cx+x, cy+y, col)
			}
		}
	}
}

// polyFill fills a world-space polygon via scanline.
func (c *canvas) polyFill(pts []Pt, col color.RGBA) {
	n := len(pts)
	if n < 3 {
		return
	}
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, p := range pts {
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}
	for y := c.sy(minY); y <= c.sy(maxY); y++ {
		wy := (float64(y) - c.oy) / c.scale
		xs := []float64{}
		for i := 0; i < n; i++ {
			a, b := pts[i], pts[(i+1)%n]
			if (a.Y <= wy && b.Y > wy) || (b.Y <= wy && a.Y > wy) {
				xs = append(xs, a.X+(wy-a.Y)/(b.Y-a.Y)*(b.X-a.X))
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			x0, x1 := xs[i], xs[i+1]
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			for x := c.sx(x0); x <= c.sx(x1); x++ {
				c.set(x, y, col)
			}
		}
	}
}

// rectRot returns the four corners of a rotated rectangle (world space).
func rectRot(c Pt, ang, hl, hw float64) []Pt {
	ca, sa := math.Cos(ang), math.Sin(ang)
	corners := []Pt{{-hl, -hw}, {hl, -hw}, {hl, hw}, {-hl, hw}}
	out := make([]Pt, 4)
	for i, p := range corners {
		out[i] = Pt{c.X + p.X*ca - p.Y*sa, c.Y + p.X*sa + p.Y*ca}
	}
	return out
}

// text draws s at pixel (x, y) using the 3x5 font scaled by k.
func (c *canvas) text(x, y int, s string, k int, col color.RGBA) {
	for _, r := range s {
		g, ok := font3x5[r]
		if !ok {
			g = font3x5[' ']
		}
		for row := 0; row < 5; row++ {
			for colI := 0; colI < 3; colI++ {
				if g[row]>>(2-colI)&1 == 1 {
					for dy := 0; dy < k; dy++ {
						for dx := 0; dx < k; dx++ {
							c.set(x+colI*k+dx, y+row*k+dy, col)
						}
					}
				}
			}
		}
		x += 4 * k
	}
}

func (c *canvas) textWidth(s string, k int) int { return len(s) * 4 * k }
