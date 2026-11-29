package render

import (
	"image"
	"image/color"
	"math"
)

type canvas struct {
	w, h int
	img  *image.NRGBA
}

func newCanvas(w, h int) *canvas {
	return &canvas{w: w, h: h, img: image.NewNRGBA(image.Rect(0, 0, w, h))}
}

func (c *canvas) set(x, y int, col rgb) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.img.SetNRGBA(x, y, color.NRGBA{
		R: uint8(clamp01(col.R) * 255),
		G: uint8(clamp01(col.G) * 255),
		B: uint8(clamp01(col.B) * 255),
		A: 255,
	})
}

func (c *canvas) blend(x, y int, col rgb, alpha float64) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h || alpha <= 0 {
		return
	}
	dst := c.img.NRGBAAt(x, y)
	a := clamp01(alpha)
	inv := 1 - a
	c.img.SetNRGBA(x, y, color.NRGBA{
		R: uint8(clamp01(float64(dst.R)/255*inv+col.R*a) * 255),
		G: uint8(clamp01(float64(dst.G)/255*inv+col.G*a) * 255),
		B: uint8(clamp01(float64(dst.B)/255*inv+col.B*a) * 255),
		A: 255,
	})
}

// line uses a distance field around the segment for cheap anti-aliasing.
func (c *canvas) line(x0, y0, x1, y1, width float64, col rgb, alpha float64) {
	radius := math.Max(0.45, width/2)
	margin := radius + 1
	minX := int(math.Floor(math.Min(x0, x1) - margin))
	maxX := int(math.Ceil(math.Max(x0, x1) + margin))
	minY := int(math.Floor(math.Min(y0, y1) - margin))
	maxY := int(math.Ceil(math.Max(y0, y1) + margin))
	minX, minY = maxInt(minX, 0), maxInt(minY, 0)
	maxX, maxY = minInt(maxX, c.w-1), minInt(maxY, c.h-1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			d := pointSegmentDistance(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1)
			coverage := clamp(radius+0.5-d, 0, 1)
			c.blend(x, y, col, alpha*coverage)
		}
	}
}

func (c *canvas) disc(cx, cy, radius float64, col rgb, alpha float64) {
	minX, maxX := int(cx-radius-1), int(cx+radius+1)
	minY, maxY := int(cy-radius-1), int(cy+radius+1)
	for y := maxInt(minY, 0); y <= minInt(maxY, c.h-1); y++ {
		for x := maxInt(minX, 0); x <= minInt(maxX, c.w-1); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			c.blend(x, y, col, alpha*clamp(radius+0.5-d, 0, 1))
		}
	}
}

func (c *canvas) strokeRect(x0, y0, x1, y1, width float64, col rgb, alpha float64) {
	c.line(x0, y0, x1, y0, width, col, alpha)
	c.line(x1, y0, x1, y1, width, col, alpha)
	c.line(x1, y1, x0, y1, width, col, alpha)
	c.line(x0, y1, x0, y0, width, col, alpha)
}

func pointSegmentDistance(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	denom := dx*dx + dy*dy
	if denom == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := clamp(((px-x0)*dx+(py-y0)*dy)/denom, 0, 1)
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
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
