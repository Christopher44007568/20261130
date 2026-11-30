// Command probe reports the mean HSV of an image rectangle, used to verify
// that a vivid product color keeps its saturation after white balance.
package main

import (
	"flag"
	"fmt"
	"image"
	"os"

	"colorgrade/internal/color"

	_ "image/png"
)

func main() {
	path := flag.String("img", "", "PNG image")
	x0 := flag.Int("x0", 0, "rect left")
	y0 := flag.Int("y0", 0, "rect top")
	x1 := flag.Int("x1", 0, "rect right")
	y1 := flag.Int("y1", 0, "rect bottom")
	flag.Parse()

	f, err := os.Open(*path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}
	var hSum, sSum, vSum, n float64
	for y := *y0; y < *y1; y++ {
		for x := *x0; x < *x1; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			hsv := color.ToHSV(color.RGB{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8)})
			hSum += hsv.H
			sSum += hsv.S
			vSum += hsv.V
			n++
		}
	}
	if n == 0 {
		fmt.Println("empty rect")
		return
	}
	fmt.Printf("mean HSV: H=%.1f S=%.3f V=%.3f (n=%.0f)\n",
		hSum/n, sSum/n, vSum/n, n)
}
