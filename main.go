package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func savePNG(path string, img image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

func main() {
	size := flag.Int("size", 384, "frame size in pixels")
	debug := flag.Bool("debug", false, "write diagnostic normal maps")
	frames := flag.Int("frames", 8, "turntable steps over 360 degrees")
	outDir := flag.String("out", "out", "output directory")
	flag.Parse()

	DebugMaps = *debug
	lights := lightRig()
	seqDir := filepath.Join(*outDir, "sequence")

	var fusedFrames []*FloatImage
	var residualTile, sheetTile *image.RGBA

	for fi := 0; fi < *frames; fi++ {
		angle := 2 * math.Pi * float64(fi) / float64(*frames)
		stack := make([]*FloatImage, len(lights))
		for li, lt := range lights {
			stack[li] = render(*size, angle, lt, 0.05)
		}
		scales := alignExposureCalib(stack, lights, 0)
		fused, residue := fusePhotometric(stack, lights, 0)
		fusedFrames = append(fusedFrames, fused)

		frame := toImage8(fused)
		savePNG(filepath.Join(seqDir, fmt.Sprintf("frame_%02d.png", fi)), frame)
		savePNG(filepath.Join(seqDir, fmt.Sprintf("residue_%02d.png", fi)), residualMap(residue))

		minX, minY, maxX, maxY, area := silhouetteBBox(fused)
		fmt.Printf("frame %02d  angle=%3.0fdeg  bbox=(%d,%d)-(%d,%d) w=%d h=%d area=%d\n",
			fi, angle*180/math.Pi, minX, minY, maxX, maxY, maxX-minX+1, maxY-minY+1, area)
		if fi == 0 {
			fmt.Print("exposure alignment: scales=")
			for _, s := range scales {
				fmt.Printf(" %.3f", s)
			}
			fmt.Print("  (simulation check: scale*trueExposure=")
			for k, s := range scales {
				fmt.Printf(" %.3f", s*lights[k].Exposure)
			}
			fmt.Println(")")
		}

		if fi == 0 {
			// Highlight residual map for the reference view.
			residualTile = residualMap(residue)
			// Contact sheet: raw light heads (top row) vs fused (bottom-left).
			tiles := make([]*image.RGBA, 0, len(lights)+1)
			for _, f := range stack {
				tiles = append(tiles, toImage8(f))
			}
			tiles = append(tiles, frame)
			sheetTile = contactSheet(tiles, 4, 6, color.RGBA{24, 24, 26, 255})
			// Engraving preservation check against a highlight-free
			// single-light reference render of the same view.
			NoSpec = true
			diffOnly := render(*size, angle, lights[0], 0.05)
			NoSpec = false
			fmt.Printf("engraving contrast (frieze band): diffuse-reference=%.4f  median-fused=%.4f  photometric-fused=%.4f\n",
				bandContrast(diffOnly), bandContrast(fuseMedian(stack)), bandContrast(fused))
		}
	}

	// Four-view collage at 0/90/180/270 degrees.
	pick := func(deg int) *image.RGBA {
		idx := (deg / 90) * (*frames / 4)
		return toImage8(fusedFrames[idx])
	}
	collage := collage2x2([4]*image.RGBA{pick(0), pick(90), pick(180), pick(270)},
		8, color.RGBA{18, 18, 20, 255})
	savePNG(filepath.Join(*outDir, "collage_4view.png"), collage)
	savePNG(filepath.Join(*outDir, "highlight_residual.png"), residualTile)
	savePNG(filepath.Join(*outDir, "lights_stack.png"), sheetTile)

	// Sequence stability summary.
	areas := make([]int, 0, *frames)
	for _, f := range fusedFrames {
		_, _, _, _, a := silhouetteBBox(f)
		areas = append(areas, a)
	}
	lo, hi := areas[0], areas[0]
	for _, a := range areas {
		if a < lo {
			lo = a
		}
		if a > hi {
			hi = a
		}
	}
	fmt.Printf("silhouette area drift over sequence: %.2f%% (min=%d max=%d)\n",
		100*float64(hi-lo)/float64(lo), lo, hi)
	fmt.Println("done ->", *outDir)
}

// contactSheet packs tiles into a grid with the given column count.
func contactSheet(tiles []*image.RGBA, cols, gutter int, bg color.RGBA) *image.RGBA {
	w, h := tiles[0].Bounds().Dx(), tiles[0].Bounds().Dy()
	rows := (len(tiles) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*w+(cols+1)*gutter, rows*h+(rows+1)*gutter))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			out.SetRGBA(x, y, bg)
		}
	}
	for i, t := range tiles {
		ox := gutter + (i%cols)*(w+gutter)
		oy := gutter + (i/cols)*(h+gutter)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.SetRGBA(ox+x, oy+y, t.RGBAAt(x, y))
			}
		}
	}
	return out
}
