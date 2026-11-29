package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// FImage is a float64 RGB image with channels in [0,1].
type FImage struct {
	W, H int
	Pix  []float64 // len = W*H*3, row-major RGB
}

func NewFImage(w, h int) *FImage {
	return &FImage{W: w, H: h, Pix: make([]float64, w*h*3)}
}

func (im *FImage) idx(x, y int) int { return (y*im.W + x) * 3 }

func (im *FImage) Set(x, y int, r, g, b float64) {
	i := im.idx(x, y)
	im.Pix[i], im.Pix[i+1], im.Pix[i+2] = r, g, b
}

func (im *FImage) At(x, y int) (r, g, b float64) {
	i := im.idx(x, y)
	return im.Pix[i], im.Pix[i+1], im.Pix[i+2]
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smoothstep(e0, e1, x float64) float64 {
	t := clamp01((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

// SavePNG writes the float image as 8-bit PNG (with simple gamma lift for display).
func (im *FImage) SavePNG(path string) error {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			r, g, b := im.At(x, y)
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(math.Round(clamp01(r) * 255)),
				G: uint8(math.Round(clamp01(g) * 255)),
				B: uint8(math.Round(clamp01(b) * 255)),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, out)
}

// SaveGrayPNG saves a single-channel float field as grayscale PNG.
func SaveGrayPNG(path string, w, h int, field []float64) error {
	im := NewFImage(w, h)
	for i := 0; i < w*h; i++ {
		v := field[i]
		im.Pix[i*3], im.Pix[i*3+1], im.Pix[i*3+2] = v, v, v
	}
	return im.SavePNG(path)
}
