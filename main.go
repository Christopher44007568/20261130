package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"path/filepath"
)

func main() {
	out := flag.String("out", "out", "output directory")
	frames := flag.Int("frames", 8, "number of time slices (GIF frames)")
	single := flag.Int("single", 3, "time slice index for static tiles")
	flag.Parse()

	zooms := []int{4, 5, 6}
	t := float64(*single)

	for _, z := range zooms {
		n, err := renderTiles(*out, z, t)
		if err != nil {
			log.Fatalf("render tiles z=%d: %v", z, err)
		}
		fmt.Printf("z=%d tiles=%d (t=%d)\n", z, n, *single)

		m := renderMosaic(z, t, *single)
		p := filepath.Join(*out, fmt.Sprintf("frame_z%d.png", z))
		if err := writePNG(p, m); err != nil {
			log.Fatalf("write mosaic: %v", err)
		}
		fmt.Printf("z=%d mosaic %s (%dx%d)\n", z, p, m.Bounds().Dx(), m.Bounds().Dy())
	}

	for _, z := range zooms {
		seq := make([]*image.RGBA, 0, *frames)
		for f := 0; f < *frames; f++ {
			seq = append(seq, renderMosaic(z, float64(f), f))
		}
		p := filepath.Join(*out, fmt.Sprintf("anim_z%d.gif", z))
		if err := writeGIF(p, seq, 50); err != nil {
			log.Fatalf("write gif: %v", err)
		}
		fmt.Printf("z=%d gif %s (%d frames)\n", z, p, *frames)
	}
}
