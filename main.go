package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	out := flag.String("out", "artifacts/relief_triptych.png", "output PNG path")
	el := flag.Float64("el", 22, "grazing light elevation (deg above surface) for side panels")
	az := flag.Float64("az", 0, "azimuth swing (deg) applied to both side lights")
	fel := flag.Float64("fel", 28, "front light elevation (deg above surface)")
	faz := flag.Float64("faz", -90, "front light azimuth (deg, -90 = from top)")
	enh := flag.Float64("enh", 1.6, "normal enhancement factor")
	depth := flag.Float64("depth", 60, "relief depth in pixels")
	flag.Parse()

	const (
		W, H    = 1920, 1080
		pw, ph  = 600, 1020
		gap, mx = 30, 30
		my      = 30
		slabW   = 470
		slabH   = 830
	)

	img := image.NewRGBA(image.Rect(0, 0, W, H))
	bg := color.RGBA{22, 22, 25, 255}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*img.Stride + x*4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, 255
		}
	}

	hm := buildRelief(slabW, slabH)

	panels := []struct {
		name  string
		light Light
	}{
		{"FRONT", Light{Az: *faz, El: *fel}},
		{"LEFT", Light{Az: 180 + *az, El: *el}},
		{"RIGHT", Light{Az: *az, El: *el}},
	}

	// RGB scratch buffer shared by the shade/wall/font helpers.
	rgb := make([]uint8, W*H*3)

	for p, panel := range panels {
		ox := mx + p*(pw+gap)
		oy := my
		slabX := (pw - slabW) / 2
		slabY := (ph - slabH) / 2
		renderWall(rgb, W*3, pw, ph, ox, oy, panel.light, slabX, slabY, slabW, slabH)
		renderSlab(rgb, W*3, hm, slabW, slabH, ox+slabX, oy+slabY, panel.light, *enh, *depth)
		deg := int(math.Round(90 - panel.light.El))
		label := fmt.Sprintf("%s / %d DEG", panel.name, deg)
		drawText(rgb, W*3, ox+19, oy+19, 3, label, color.RGBA{30, 30, 32, 255})
		drawText(rgb, W*3, ox+18, oy+18, 3, label, color.RGBA{214, 210, 198, 255})
	}

	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			s := (y*W + x) * 3
			d := y*img.Stride + x*4
			img.Pix[d], img.Pix[d+1], img.Pix[d+2], img.Pix[d+3] = rgb[s], rgb[s+1], rgb[s+2], 255
		}
	}

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
}
