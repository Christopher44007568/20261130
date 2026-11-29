package main

import (
	"image"
	"image/color"
	"math"
)

// Frame is a float RGB framebuffer with a depth buffer. The depth test is
// what guarantees the orbit polyline never punches through the globe.
type Frame struct {
	W, H int
	RGB  []float64
	Z    []float64
	// ZOccl, when set, is a read-only occlusion reference (the globe).
	// Orbit pixels test against it but never write depth, so overlapping
	// orbit passes cannot z-fight each other.
	ZOccl []float64
}

func NewFrame(w, h int) *Frame {
	f := &Frame{W: w, H: h, RGB: make([]float64, w*h*3), Z: make([]float64, w*h)}
	for i := range f.Z {
		f.Z[i] = math.Inf(1)
	}
	return f
}

func (f *Frame) setDepth(x, y int, z float64, r, g, b float64) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	i := y*f.W + x
	zbuf := f.Z
	if f.ZOccl != nil {
		zbuf = f.ZOccl
	}
	if z >= zbuf[i] {
		return
	}
	if f.ZOccl == nil {
		f.Z[i] = z
	}
	f.RGB[i*3], f.RGB[i*3+1], f.RGB[i*3+2] = r, g, b
}

func (f *Frame) addGlow(x, y int, z float64, r, g, b, a float64) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	i := y*f.W + x
	zbuf := f.Z
	if f.ZOccl != nil {
		zbuf = f.ZOccl
	}
	if z >= zbuf[i] {
		return
	}
	f.RGB[i*3] += r * a
	f.RGB[i*3+1] += g * a
	f.RGB[i*3+2] += b * a
}

// blend writes color with alpha, ignoring depth (background layers).
func (f *Frame) blend(x, y int, r, g, b, a float64) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	i := y*f.W + x
	f.RGB[i*3] = r*a + f.RGB[i*3]*(1-a)
	f.RGB[i*3+1] = g*a + f.RGB[i*3+1]*(1-a)
	f.RGB[i*3+2] = b*a + f.RGB[i*3+2]*(1-a)
}

func (f *Frame) fillDisc(cx, cy, rad, z, r, g, b float64) {
	ri := int(math.Ceil(rad))
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			d := math.Hypot(float64(dx), float64(dy))
			if d <= rad+0.5 {
				f.setDepth(int(cx)+dx, int(cy)+dy, z, r, g, b)
			}
		}
	}
}

// drawSeg3 draws a 3D segment as a chain of discs; per-pixel depth testing
// against the globe performs the occlusion segmentation.
func (f *Frame) drawSeg3(cam *Camera, a, b Vec3, width float64,
	c0, c1 [3]float64) {
	x0, y0, z0, ok0 := cam.Project(a)
	x1, y1, z1, ok1 := cam.Project(b)
	if !ok0 || !ok1 {
		return
	}
	steps := int(math.Hypot(x1-x0, y1-y0)/0.6) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + (x1-x0)*t
		y := y0 + (y1-y0)*t
		z := z0 + (z1-z0)*t
		r := c0[0] + (c1[0]-c0[0])*t
		g := c0[1] + (c1[1]-c0[1])*t
		bl := c0[2] + (c1[2]-c0[2])*t
		f.fillDisc(x, y, width/2, z, r, g, bl)
	}
}

// glowSeg3 adds a soft additive halo pass around a 3D segment.
func (f *Frame) glowSeg3(cam *Camera, a, b Vec3, width, alpha float64,
	c0, c1 [3]float64) {
	x0, y0, z0, ok0 := cam.Project(a)
	x1, y1, z1, ok1 := cam.Project(b)
	if !ok0 || !ok1 {
		return
	}
	steps := int(math.Hypot(x1-x0, y1-y0)/0.8) + 1
	ri := int(math.Ceil(width / 2))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + (x1-x0)*t
		y := y0 + (y1-y0)*t
		z := z0 + (z1-z0)*t
		r := c0[0] + (c1[0]-c0[0])*t
		g := c0[1] + (c1[1]-c0[1])*t
		bl := c0[2] + (c1[2]-c0[2])*t
		cx, cy := int(x), int(y)
		for dy := -ri; dy <= ri; dy++ {
			for dx := -ri; dx <= ri; dx++ {
				d := math.Hypot(float64(dx), float64(dy))
				fall := 1 - d/(width/2)
				if fall > 0 {
					f.addGlow(cx+dx, cy+dy, z, r, g, bl, alpha*fall*fall)
				}
			}
		}
	}
}

// ToImage downsamples by ss and converts to 8-bit RGB.
func (f *Frame) ToImage(ss int) *image.RGBA {
	w, h := f.W/ss, f.H/ss
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var acc [3]float64
			for dy := 0; dy < ss; dy++ {
				for dx := 0; dx < ss; dx++ {
					i := ((y*ss+dy)*f.W + x*ss + dx) * 3
					acc[0] += f.RGB[i]
					acc[1] += f.RGB[i+1]
					acc[2] += f.RGB[i+2]
				}
			}
			n := float64(ss * ss)
			off := img.PixOffset(x, y)
			img.Pix[off] = uint8(clamp(acc[0]/n, 0, 1)*255 + 0.5)
			img.Pix[off+1] = uint8(clamp(acc[1]/n, 0, 1)*255 + 0.5)
			img.Pix[off+2] = uint8(clamp(acc[2]/n, 0, 1)*255 + 0.5)
			img.Pix[off+3] = 255
		}
	}
	_ = color.RGBA{}
	return img
}
