package main

import (
	"image"
	"image/png"
	"io"

	"tracker/internal/demo"
)

func pngEncode(w io.Writer, img image.Image) error {
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(w, img)
}

func generateDemo(dir string, count int) error {
	return demo.Generate(dir, count)
}
