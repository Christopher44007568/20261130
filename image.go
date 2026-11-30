package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

type Image struct {
	W, H int
	Pix  []uint8
}

func NewImage(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]uint8, w*h*3)}
}

func (im *Image) Set(x, y int, c Color) {
	if x < 0 || y < 0 || x >= im.W || y >= im.H {
		return
	}
	i := (y*im.W + x) * 3
	im.Pix[i] = colorByte(c.R)
	im.Pix[i+1] = colorByte(c.G)
	im.Pix[i+2] = colorByte(c.B)
}

func (im *Image) Get(x, y int) Color {
	if x < 0 || y < 0 || x >= im.W || y >= im.H {
		return Color{}
	}
	i := (y*im.W + x) * 3
	return C(
		float64(im.Pix[i])/255,
		float64(im.Pix[i+1])/255,
		float64(im.Pix[i+2])/255,
	)
}

func (im *Image) Blend(x, y int, c Color, alpha float64) {
	if x < 0 || y < 0 || x >= im.W || y >= im.H {
		return
	}
	alpha = clamp01(alpha)
	old := im.Get(x, y)
	im.Set(x, y, old.Mix(c, alpha))
}

func colorByte(v float64) uint8 {
	// A small sRGB-ish shoulder keeps highlights from clipping harshly.
	v = clamp01(v)
	v = 1 - math.Exp(-1.35*v)
	return uint8(math.Round(clamp01(v) * 255))
}

func (im *Image) Downsample2x() *Image {
	w, h := im.W/2, im.H/2
	out := NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c Color
			for oy := 0; oy < 2; oy++ {
				for ox := 0; ox < 2; ox++ {
					c = c.Add(im.Get(2*x+ox, 2*y+oy))
				}
			}
			out.Set(x, y, c.Scale(0.25))
		}
	}
	return out
}

func writePNG(path string, im *Image) error {
	nrgba := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			i := (y*im.W + x) * 3
			nrgba.SetRGBA(x, y, color.RGBA{
				R: im.Pix[i], G: im.Pix[i+1], B: im.Pix[i+2], A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, nrgba)
}
