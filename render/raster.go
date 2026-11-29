// Package render draws isometric construction frames using only the Go
// standard library (image, image/color, image/png, image/gif).
//
// All 2D rasterisation is implemented here directly: no graphics SDK or
// third-party drawing package is used.
package render

import (
	"image"
	"image/color"
	"math"
)

// Point is a 2D screen coordinate in pixels.
type Point struct{ X, Y float64 }

// RGBA is a straight-alpha 8-bit color, 0..255 per channel.
type RGBA struct{ R, G, B, A uint8 }

func (c RGBA) color() color.RGBA { return color.RGBA(c) }

// Canvas wraps RGBA image with primitive drawing operations.
type Canvas struct {
	Img *image.RGBA
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h))}
}

func (c *Canvas) Width() int  { return c.Img.Rect.Dx() }
func (c *Canvas) Height() int { return c.Img.Rect.Dy() }

// Fill paints the whole canvas with an opaque color.
func (c *Canvas) Fill(col RGBA) {
	pix := c.Img.Pix
	pr, pg, pb := col.R, col.G, col.B
	for i := 0; i < len(pix); i += 4 {
		pix[i] = pr
		pix[i+1] = pg
		pix[i+2] = pb
		pix[i+3] = 255
	}
}

// blendPixel composites src over the pixel at (x, y).
func (c *Canvas) blendPixel(x, y int, src RGBA) {
	if x < 0 || y < 0 || x >= c.Width() || y >= c.Height() {
		return
	}
	idx := c.Img.PixOffset(x, y)
	pix := c.Img.Pix
	sa := int(src.A)
	if sa == 0 {
		return
	}
	if sa == 255 {
		pix[idx] = src.R
		pix[idx+1] = src.G
		pix[idx+2] = src.B
		pix[idx+3] = 255
		return
	}
	da := int(pix[idx+3])
	inv := 255 - sa
	pix[idx] = uint8((int(src.R)*sa + int(pix[idx])*inv) / 255)
	pix[idx+1] = uint8((int(src.G)*sa + int(pix[idx+1])*inv) / 255)
	pix[idx+2] = uint8((int(src.B)*sa + int(pix[idx+2])*inv) / 255)
	pix[idx+3] = uint8((sa*255 + da*inv) / 255)
}

// FillPolygon rasterises a convex polygon with source-over blending.
// A horizontal scanline algorithm is used, so callers must supply convex
// polygons (all box faces and ground shadows are convex quads).
func (c *Canvas) FillPolygon(pts []Point, col RGBA) {
	if len(pts) < 3 {
		return
	}
	minY := math.Ceil(pts[0].Y)
	maxY := math.Floor(pts[0].Y)
	for _, p := range pts[1:] {
		minY = min(minY, math.Ceil(p.Y))
		maxY = max(maxY, math.Floor(p.Y))
	}
	for y := int(minY); y <= int(maxY); y++ {
		yc := float64(y) + 0.5
		var hits []float64
		n := len(pts)
		for i := 0; i < n; i++ {
			a, b := pts[i], pts[(i+1)%n]
			if (a.Y <= yc && b.Y > yc) || (b.Y <= yc && a.Y > yc) {
				t := (yc - a.Y) / (b.Y - a.Y)
				hits = append(hits, a.X+t*(b.X-a.X))
			}
		}
		// Convex polygons produce pairs of intersections.
		for i := 0; i+1 < len(hits); i += 2 {
			lo, hi := hits[i], hits[i+1]
			if lo > hi {
				lo, hi = hi, lo
			}
			for x := int(math.Ceil(lo - 0.5)); x <= int(math.Floor(hi-0.5)); x++ {
				c.blendPixel(x, y, col)
			}
		}
	}
}

// StrokeLine renders a 1px line using short segment sampling.
func (c *Canvas) StrokeLine(a, b Point, col RGBA) {
	steps := int(max(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.blendPixel(int(math.Round(a.X+(b.X-a.X)*t)),
			int(math.Round(a.Y+(b.Y-a.Y)*t)), col)
	}
}

// StrokePolygon outlines a polygon.
func (c *Canvas) StrokePolygon(pts []Point, col RGBA) {
	for i := range pts {
		c.StrokeLine(pts[i], pts[(i+1)%len(pts)], col)
	}
}

// Rect fills an axis-aligned rectangle opaquely.
func (c *Canvas) Rect(x, y, w, h int, col RGBA) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.blendPixel(i, j, col)
		}
	}
}
