package main

import (
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
)

func main() {
	in, _ := os.Open(os.Args[1])
	defer in.Close()
	img, _, _ := image.Decode(in)
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	_ = jpeg.Encode(out, img, &jpeg.Options{Quality: 92})
}
