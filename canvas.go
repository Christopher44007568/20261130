package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type RGB color.RGBA

var (
	Ink      = RGB{0xE9, 0xE7, 0xD8, 0xFF}
	Amber    = RGB{0xF2, 0xBF, 0x4D, 0xFF}
	AmberHot = RGB{0xFF, 0xA8, 0x1A, 0xFF}
	Cyan     = RGB{0x7B, 0xD5, 0xD7, 0xFF}
	Muted    = RGB{0x69, 0x86, 0x89, 0xFF}
	Line     = RGB{0x27, 0x43, 0x47, 0xFF}
	Red      = RGB{0xE5, 0x4B, 0x42, 0xFF}
	Black    = RGB{0x02, 0x05, 0x07, 0xFF}
	Panel    = RGB{0x03, 0x0B, 0x0E, 0xD8}
)

type Canvas struct {
	img *image.RGBA
	w   int
	h   int
}

func NewCanvas(width, height int) *Canvas {
	return &Canvas{
		img: image.NewRGBA(image.Rect(0, 0, width, height)),
		w:   width,
		h:   height,
	}
}

func (c *Canvas) Image() *image.RGBA {
	return c.img
}

func (c *Canvas) FillRect(x, y, width, height int, col RGB) {
	rect := image.Rect(x, y, x+width, y+height).Intersect(c.img.Bounds())
	if rect.Empty() {
		return
	}
	draw.Draw(c.img, rect, &image.Uniform{C: color.RGBA(col)}, image.Point{}, draw.Src)
}

func (c *Canvas) BlendRect(x, y, width, height int, col RGB) {
	rect := image.Rect(x, y, x+width, y+height).Intersect(c.img.Bounds())
	if rect.Empty() {
		return
	}
	draw.Draw(c.img, rect, &image.Uniform{C: color.RGBA(col)}, image.Point{}, draw.Over)
}

func (c *Canvas) Panel(x, y, width, height int, fill RGB, border RGB) {
	c.BlendRect(x, y, width, height, fill)
	c.StrokeRect(x, y, width, height, 1, border)
}

func (c *Canvas) StrokeRect(x, y, width, height, thickness int, col RGB) {
	if thickness < 1 {
		thickness = 1
	}
	c.FillRect(x, y, width, thickness, col)
	c.FillRect(x, y+height-thickness, width, thickness, col)
	c.FillRect(x, y, thickness, height, col)
	c.FillRect(x+width-thickness, y, thickness, height, col)
}

func (c *Canvas) HLine(x1, x2, y, thickness int, col RGB) {
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	c.FillRect(x1, y, x2-x1, thickness, col)
}

func (c *Canvas) VLine(x, y1, y2, thickness int, col RGB) {
	if y2 < y1 {
		y1, y2 = y2, y1
	}
	c.FillRect(x, y1, thickness, y2-y1, col)
}

func (c *Canvas) Line(x1, y1, x2, y2, thickness int, col RGB) {
	dx := absInt(x2 - x1)
	dy := -absInt(y2 - y1)
	stepX := 1
	if x1 > x2 {
		stepX = -1
	}
	stepY := 1
	if y1 > y2 {
		stepY = -1
	}
	err := dx + dy
	for {
		c.BlendRect(x1-thickness/2, y1-thickness/2, thickness, thickness, col)
		if x1 == x2 && y1 == y2 {
			break
		}
		next := 2 * err
		if next >= dy {
			err += dy
			x1 += stepX
		}
		if next <= dx {
			err += dx
			y1 += stepY
		}
	}
}

func (c *Canvas) Circle(cx, cy, radius int, col RGB) {
	r2 := radius * radius
	for y := -radius; y <= radius; y++ {
		span := int(math.Sqrt(float64(r2 - y*y)))
		c.BlendRect(cx-span, cy+y, span*2+1, 1, col)
	}
}

func (c *Canvas) Ring(cx, cy, radius, thickness int, col RGB) {
	outer := radius * radius
	inner := (radius - thickness) * (radius - thickness)
	for y := -radius; y <= radius; y++ {
		span := int(math.Sqrt(float64(outer - y*y)))
		for x := -span; x <= span; x++ {
			if x*x+y*y >= inner {
				c.BlendPixel(cx+x, cy+y, col)
			}
		}
	}
}

func (c *Canvas) DiagonalStripes(x, y, width, height, stripe int, first, second RGB) {
	if stripe < 2 {
		stripe = 2
	}
	rect := image.Rect(x, y, x+width, y+height).Intersect(c.img.Bounds())
	for py := rect.Min.Y; py < rect.Max.Y; py++ {
		for px := rect.Min.X; px < rect.Max.X; px++ {
			col := second
			if ((px-x)+(py-y))/stripe%2 == 0 {
				col = first
			}
			c.img.SetRGBA(px, py, color.RGBA(col))
		}
	}
}

func (c *Canvas) Triangle(x1, y1, x2, y2, x3, y3 int, col RGB) {
	minX, maxX := minInt(x1, minInt(x2, x3)), maxInt(x1, maxInt(x2, x3))
	minY, maxY := minInt(y1, minInt(y2, y3)), maxInt(y1, maxInt(y2, y3))
	area := float64((y2-y3)*(x1-x3) + (x3-x2)*(y1-y3))
	if area == 0 {
		return
	}
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			w1 := float64((y2-y3)*(px-x3)+(x3-x2)*(py-y3)) / area
			w2 := float64((y3-y1)*(px-x3)+(x1-x3)*(py-y3)) / area
			w3 := 1 - w1 - w2
			if w1 >= 0 && w2 >= 0 && w3 >= 0 {
				c.BlendPixel(px, py, col)
			}
		}
	}
}

func (c *Canvas) BlendPixel(x, y int, col RGB) {
	if !image.Pt(x, y).In(c.img.Bounds()) {
		return
	}
	if col.A == 0xFF {
		c.img.SetRGBA(x, y, color.RGBA(col))
		return
	}
	src := color.RGBA(col)
	dst := c.img.RGBAAt(x, y)
	alpha := uint32(src.A)
	inverse := 255 - alpha
	c.img.SetRGBA(x, y, color.RGBA{
		R: uint8((uint32(src.R)*alpha + uint32(dst.R)*inverse) / 255),
		G: uint8((uint32(src.G)*alpha + uint32(dst.G)*inverse) / 255),
		B: uint8((uint32(src.B)*alpha + uint32(dst.B)*inverse) / 255),
		A: 0xFF,
	})
}

func (c *Canvas) Gradient(top, bottom RGB) {
	for y := 0; y < c.h; y++ {
		t := float64(y) / float64(maxInt(c.h-1, 1))
		col := RGB{
			R: uint8(float64(top.R)*(1-t) + float64(bottom.R)*t),
			G: uint8(float64(top.G)*(1-t) + float64(bottom.G)*t),
			B: uint8(float64(top.B)*(1-t) + float64(bottom.B)*t),
			A: 0xFF,
		}
		c.FillRect(0, y, c.w, 1, col)
	}
}

func (c *Canvas) Vignette(strength uint8) {
	cx := float64(c.w) / 2
	cy := float64(c.h) / 2
	maxDistance := math.Hypot(cx, cy)
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			distance := math.Hypot(float64(x)-cx, float64(y)-cy) / maxDistance
			if distance < 0.35 {
				continue
			}
			alpha := uint8(float64(strength) * (distance - 0.35) / 0.65)
			c.BlendPixel(x, y, RGB{0, 0, 0, alpha})
		}
	}
}

func (c *Canvas) Scanlines(alpha uint8, every int) {
	for y := 0; y < c.h; y += every {
		c.BlendRect(0, y, c.w, 1, RGB{0, 0, 0, alpha})
	}
}

func (c *Canvas) CornerMarks(inset, length, thickness int, col RGB) {
	c.VLine(inset, inset, inset+length, thickness, col)
	c.HLine(inset, inset+length, inset, thickness, col)
	c.VLine(c.w-inset-thickness, inset, inset+length, thickness, col)
	c.HLine(c.w-inset-length, inset, c.w-inset, thickness, col)
	c.VLine(inset, c.h-inset-length, c.h-inset, thickness, col)
	c.HLine(inset, inset+length, c.h-inset-thickness, thickness, col)
	c.VLine(c.w-inset-thickness, c.h-inset-length, c.h-inset, thickness, col)
	c.HLine(c.w-inset-length, c.w-inset, c.h-inset-thickness, thickness, col)
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
