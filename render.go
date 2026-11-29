package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// colormap maps t in [0,1] to a blue-cyan-green-yellow-red ramp.
func colormap(t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	stops := [][3]float64{
		{30, 60, 200}, {0, 200, 230}, {40, 200, 90}, {250, 220, 40}, {220, 30, 20},
	}
	pos := t * float64(len(stops)-1)
	i := int(pos)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	f := pos - float64(i)
	mix := func(k int) uint8 {
		return uint8(stops[i][k]*(1-f) + stops[i+1][k]*f)
	}
	return color.RGBA{mix(0), mix(1), mix(2), 255}
}

// speedColor colours a speed sample relative to the field bound.
func speedColor(s float64) color.RGBA {
	return colormap(s / maxSpeedBound)
}

type canvas struct {
	img *image.RGBA
}

func newCanvas(w, h int, bg color.RGBA) *canvas {
	c := &canvas{img: image.NewRGBA(image.Rect(0, 0, w, h))}
	for i := 0; i < len(c.img.Pix); i += 4 {
		c.img.Pix[i+0] = bg.R
		c.img.Pix[i+1] = bg.G
		c.img.Pix[i+2] = bg.B
		c.img.Pix[i+3] = bg.A
	}
	return c
}

func (c *canvas) set(x, y int, col color.RGBA) {
	if image.Pt(x, y).In(c.img.Bounds()) {
		c.img.SetRGBA(x, y, col)
	}
}

// disc stamps a filled disc of radius r centred at (cx, cy).
func (c *canvas) disc(cx, cy, r float64, col color.RGBA) {
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			if dx*dx+dy*dy <= r*r {
				c.set(x, y, col)
			}
		}
	}
}

// line draws a segment with small discs so it has uniform thickness.
func (c *canvas) line(x0, y0, x1, y1, w float64, col color.RGBA) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		c.disc(x0+(x1-x0)*t, y0+(y1-y0)*t, w, col)
	}
}

func (c *canvas) savePNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.img)
}

// camera is a simple perspective projection for the 3D streamline view.
type camera struct {
	az, el float64 // view azimuth / elevation (radians)
	dist   float64 // camera distance from domain centre
	focal  float64 // focal length in pixels
	cx, cy float64 // canvas centre
	centre Vec3
}

// project maps a world point to pixel coordinates; depth grows with
// distance from the camera.
func (cam camera) project(p Vec3) (x, y, depth float64) {
	q := p.Sub(cam.centre)
	ca, sa := math.Cos(cam.az), math.Sin(cam.az)
	ce, se := math.Cos(cam.el), math.Sin(cam.el)
	x1 := ca*q.X - sa*q.Y
	y1 := sa*q.X + ca*q.Y
	y2 := ce*y1 - se*q.Z
	z2 := se*y1 + ce*q.Z
	depth = z2 + cam.dist
	s := cam.focal / depth
	return cam.cx + x1*s, cam.cy - y2*s, depth
}

// shade dims a colour by depth for simple depth cueing.
func shade(col color.RGBA, factor float64) color.RGBA {
	factor = math.Max(0.35, math.Min(1, factor))
	return color.RGBA{
		uint8(float64(col.R) * factor),
		uint8(float64(col.G) * factor),
		uint8(float64(col.B) * factor), 255,
	}
}
