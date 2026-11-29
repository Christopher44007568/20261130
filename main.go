package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
)

const TotalFrames = 12

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "create output directory:", err)
		os.Exit(1)
	}

	mapLand := buildPortMap()
	layers := newLayers(mapLand, demoViews())
	prev := make([]map[uint64]float64, len(layers))
	for i := range prev {
		prev[i] = make(map[uint64]float64)
	}

	frames := make([][]*image.RGBA, len(layers))
	for i := range frames {
		frames[i] = make([]*image.RGBA, TotalFrames)
	}
	for t := 0; t < TotalFrames; t++ {
		for li := range layers {
			samples := layers[li].BuildSamples(t, prev[li])
			frames[li][t] = renderFrame(layers[li].Land, samples)
		}
	}

	selected := map[string]bool{
		"l0_t00": true, "l0_t06": true, "l0_t11": true,
		"l1_t06": true, "l2_t06": true,
	}
	for li := range frames {
		for t := 0; t < TotalFrames; t++ {
			name := fmt.Sprintf("%s_t%02d", layers[li].View.Name, t)
			if !selected[name] {
				continue
			}
			path := filepath.Join(*outDir, "frame_"+name+".png")
			if err := writePNG(path, frames[li][t]); err != nil {
				fmt.Fprintln(os.Stderr, "write frame:", err)
				os.Exit(1)
			}
		}
	}

	sheet := composeSheet(frames, 6, 6)
	if err := writePNG(filepath.Join(*outDir, "timeseries.png"), sheet); err != nil {
		fmt.Fprintln(os.Stderr, "write timeseries:", err)
		os.Exit(1)
	}
	if err := writeGIF(filepath.Join(*outDir, "zoomout.gif"), frames); err != nil {
		fmt.Fprintln(os.Stderr, "write zoomout gif:", err)
		os.Exit(1)
	}

	fmt.Printf("rendered %d frames at %dx%d\n", len(layers)*TotalFrames, CanvasWidth, CanvasHeight)
	fmt.Printf("timeline %s (rows l0 -> l1 -> l2)\n",
		filepath.Join(*outDir, "timeseries.png"))
	fmt.Printf("zoom-out gif %s (l2 -> l1 -> l0)\n",
		filepath.Join(*outDir, "zoomout.gif"))
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func composeSheet(frames [][]*image.RGBA, gap, pad int) *image.RGBA {
	rows := len(frames)
	cols := 0
	if rows > 0 {
		cols = len(frames[0])
	}
	w := pad*2 + cols*CanvasWidth + max(0, cols-1)*gap
	h := pad*2 + rows*CanvasHeight + max(0, rows-1)*gap
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.RGBA{250, 251, 252, 255}}, image.Point{}, draw.Src)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			x := pad + c*(CanvasWidth+gap)
			y := pad + r*(CanvasHeight+gap)
			draw.Draw(dst, image.Rect(x, y, x+CanvasWidth, y+CanvasHeight),
				frames[r][c], image.Point{}, draw.Src)
		}
	}
	return dst
}

// writeGIF presents the LODs from closest to widest, making the camera
// zoom-out sequence explicit even though PNG rows are labelled l0..l2.
func writeGIF(path string, frames [][]*image.RGBA) error {
	if len(frames) == 0 || len(frames[0]) == 0 {
		return nil
	}
	t := min(6, len(frames[0])-1)
	order := []int{2, 1, 0}
	anim := &gif.GIF{}
	for _, level := range order {
		if level >= len(frames) {
			continue
		}
		pal := image.NewPaletted(frames[level][t].Bounds(), color.Palette{
			color.RGBA{232, 240, 248, 255},
			color.RGBA{214, 205, 184, 255},
			color.RGBA{37, 170, 186, 255},
			color.RGBA{45, 172, 152, 255},
			color.RGBA{231, 175, 54, 255},
			color.RGBA{158, 210, 220, 255},
			color.RGBA{250, 251, 252, 255},
		})
		draw.Draw(pal, pal.Bounds(), frames[level][t], image.Point{}, draw.Src)
		anim.Image = append(anim.Image, pal)
		anim.Delay = append(anim.Delay, 35)
		anim.Disposal = append(anim.Disposal, gif.DisposalBackground)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(f, anim); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
