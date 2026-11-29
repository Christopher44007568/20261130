package render

import (
	"image"
	"image/png"
	"io"
	"math"

	"regtool/internal/geom"
)

// Framebuffer is a CPU-only RGBA canvas with a 32-bit depth buffer.
// No graphics SDK is involved: all rasterization is plain integer math.
type Framebuffer struct {
	W, H  int
	rgb   []uint8 // 3 bytes per pixel, row-major
	depth []float32
}

// NewFramebuffer allocates an empty canvas.
func NewFramebuffer(w, h int) *Framebuffer {
	fb := &Framebuffer{
		W:     w,
		H:     h,
		rgb:   make([]uint8, w*h*3),
		depth: make([]float32, w*h),
	}
	fb.ClearDepth()
	return fb
}

// Clear fills the canvas with one linear-RGB color and resets depth.
func (fb *Framebuffer) Clear(c [3]float64) {
	for i := 0; i < fb.W*fb.H; i++ {
		fb.rgb[i*3] = toByte(c[0])
		fb.rgb[i*3+1] = toByte(c[1])
		fb.rgb[i*3+2] = toByte(c[2])
	}
	fb.ClearDepth()
}

// ClearDepth sets every depth cell to +inf.
func (fb *Framebuffer) ClearDepth() {
	for i := range fb.depth {
		fb.depth[i] = float32(math.Inf(1))
	}
}

func toByte(v float64) uint8 {
	return uint8(geom.Clamp(v, 0, 1)*255 + 0.5)
}

// SetPixel overwrites one pixel without depth testing (used for points/text).
func (fb *Framebuffer) SetPixel(x, y int, c [3]float64) {
	if x < 0 || y < 0 || x >= fb.W || y >= fb.H {
		return
	}
	i := (y*fb.W + x) * 3
	fb.rgb[i] = toByte(c[0])
	fb.rgb[i+1] = toByte(c[1])
	fb.rgb[i+2] = toByte(c[2])
}

// DepthPixel writes a pixel only when it is closer than the stored depth.
func (fb *Framebuffer) DepthPixel(x, y int, depth float64, c [3]float64) {
	if x < 0 || y < 0 || x >= fb.W || y >= fb.H {
		return
	}
	idx := y*fb.W + x
	d := float32(depth)
	if d >= fb.depth[idx] {
		return
	}
	fb.depth[idx] = d
	i := idx * 3
	fb.rgb[i] = toByte(c[0])
	fb.rgb[i+1] = toByte(c[1])
	fb.rgb[i+2] = toByte(c[2])
}

// WritePNG encodes the canvas as PNG.
func (fb *Framebuffer) WritePNG(w io.Writer) error {
	img := image.NewRGBA(image.Rect(0, 0, fb.W, fb.H))
	for i := 0; i < fb.W*fb.H; i++ {
		img.Pix[i*4] = fb.rgb[i*3]
		img.Pix[i*4+1] = fb.rgb[i*3+1]
		img.Pix[i*4+2] = fb.rgb[i*3+2]
		img.Pix[i*4+3] = 255
	}
	return png.Encode(w, img)
}
