// Package render draws tracking diagnostics and the virtual foreground using
// only image and image/color from the standard library.
package render

import (
	"image"
	"image/color"
	"math"
)

// RGBA returns an opaque color.
func RGBA(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }

// Blend mixes src over dst with alpha in [0,1].
func Blend(dst color.RGBA, src color.RGBA, alpha float64) color.RGBA {
	a := math.Max(0, math.Min(1, alpha))
	mix := func(d, s uint8) uint8 {
		return uint8(math.Round(float64(s)*a + float64(d)*(1-a)))
	}
	return color.RGBA{R: mix(dst.R, src.R), G: mix(dst.G, src.G), B: mix(dst.B, src.B), A: 255}
}

// Set blends one pixel. Bounds are checked by the caller where required.
func Set(img *image.RGBA, x, y int, c color.RGBA, alpha float64) {
	if !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	i := img.PixOffset(x, y)
	d := color.RGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: 255}
	o := Blend(d, c, alpha)
	img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = o.R, o.G, o.B, 255
}

// Line draws a soft one-pixel line using Xiaolin Wu's coverage method.
func Line(img *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA, alpha float64) {
	steep := math.Abs(y1-y0) > math.Abs(x1-x0)
	if steep {
		x0, y0 = y0, x0
		x1, y1 = y1, x1
	}
	if x0 > x1 {
		x0, x1 = x1, x0
		y0, y1 = y1, y0
	}
	dx := x1 - x0
	dy := y1 - y0
	gradient := 1.0
	if dx != 0 {
		gradient = dy / dx
	}
	plot := func(x, y int, a float64) {
		if steep {
			Set(img, y, x, c, a)
		} else {
			Set(img, x, y, c, a)
		}
	}
	xEnd := math.Round(x0)
	yEnd := y0 + gradient*(xEnd-x0)
	xGap := 1 - math.Abs(xEnd-x0)
	xPixel1 := int(xEnd)
	ys1 := int(math.Floor(yEnd))
	plot(xPixel1, ys1, alpha*xGap)
	plot(xPixel1, ys1+1, alpha*xGap)
	xEnd = math.Round(x1)
	yEnd = y1 + gradient*(xEnd-x1)
	xGap = math.Abs(xEnd - x1)
	xPixel2 := int(xEnd)
	ys2 := int(math.Floor(yEnd))
	plot(xPixel2, ys2, alpha*xGap)
	plot(xPixel2, ys2+1, alpha*xGap)
	if xPixel2 > xPixel1 {
		intery := yEnd + gradient*(float64(xPixel1+1)-x1)
		for x := xPixel1 + 1; x < xPixel2; x++ {
			y := int(math.Floor(intery))
			f := intery - float64(y)
			plot(x, y, alpha*(1-f))
			plot(x, y+1, alpha*f)
			intery += gradient
		}
	}
}

// Circle draws a one-pixel antialiased circle.
func Circle(img *image.RGBA, cx, cy, radius float64, c color.RGBA, alpha float64) {
	n := max(24, int(math.Ceil(2*math.Pi*radius*1.5)))
	var px, py float64
	for i := 0; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		x := cx + radius*math.Cos(a)
		y := cy + radius*math.Sin(a)
		if i > 0 {
			Line(img, px, py, x, y, c, alpha)
		}
		px, py = x, y
	}
}

// Disk fills a circle.
func Disk(img *image.RGBA, cx, cy, radius float64, c color.RGBA, alpha float64) {
	r2 := radius * radius
	for y := int(math.Floor(cy - radius)); y <= int(math.Ceil(cy+radius)); y++ {
		for x := int(math.Floor(cx - radius)); x <= int(math.Ceil(cx+radius)); x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			d2 := dx*dx + dy*dy
			if d2 > r2 {
				continue
			}
			edge := radius - math.Sqrt(d2)
			Set(img, x, y, c, alpha*math.Min(1, edge))
		}
	}
}

// Cross draws a small tracking cross.
func Cross(img *image.RGBA, cx, cy, size float64, c color.RGBA, alpha float64) {
	Line(img, cx-size, cy, cx+size, cy, c, alpha)
	Line(img, cx, cy-size, cx, cy+size, c, alpha)
}
