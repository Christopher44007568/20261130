package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// linearToSRGB encodes one linear channel to sRGB.
func linearToSRGB(v float64) float64 {
	v = clamp(v, 0, 1)
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func toUint8(v float64) uint8 {
	return uint8(clamp(v, 0, 1)*255 + 0.5)
}

// writeColorPNG gamma-encodes a linear colour buffer and saves it.
func writeColorPNG(path string, f *Frame) error {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			c := f.Color[y*f.W+x]
			img.SetRGBA(x, y, color.RGBA{
				R: toUint8(linearToSRGB(c.R)),
				G: toUint8(linearToSRGB(c.G)),
				B: toUint8(linearToSRGB(c.B)),
				A: 255,
			})
		}
	}
	return savePNG(path, img)
}

// writeDepthPNG visualises a depth buffer: near is bright, far is dark.
func writeDepthPNG(path string, depth []float64, w, h int) error {
	dMin, dMax := math.Inf(1), math.Inf(-1)
	for _, d := range depth {
		if d < dMin {
			dMin = d
		}
		if d > dMax {
			dMax = d
		}
	}
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i, d := range depth {
		t := (d - dMin) / (dMax - dMin)
		img.Pix[i] = toUint8(1 - t)
	}
	return savePNG(path, img)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	return enc.Encode(f, img)
}

// renderPlate composites the subject over the background with plain "over",
// using the coverage matte directly (no thresholding).
func renderPlate(bg *Frame, sub *Subject) *Frame {
	plate := newFrame(imgW, imgH)
	for i := range plate.Color {
		plate.Color[i] = over(bg.Color[i], sub.Color[i], sub.Alpha[i])
		plate.Depth[i] = bg.Depth[i]
	}
	return plate
}

func main() {
	bg := renderBackground()
	sub := renderSubject()

	plate := renderPlate(bg, sub)
	if err := writeColorPNG("plate.png", plate); err != nil {
		fail(err)
	}
	fmt.Println("wrote plate.png (实拍)")

	depth := sceneDepth(sub, bg)
	if err := writeDepthPNG("depth.png", depth, imgW, imgH); err != nil {
		fail(err)
	}
	fmt.Println("wrote depth.png (深度图)")

	// Depth edge expansion: subject depth dilated 4 px past the matte.
	expDepth, band := expandDepth(sub, imgW, imgH, 4.0)

	comp := composite(bg, sub, defaultFog(), expDepth, band)
	if err := writeColorPNG("composite.png", comp); err != nil {
		fail(err)
	}
	fmt.Println("wrote composite.png (合成)")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
