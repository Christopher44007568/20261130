package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	surfacePath := filepath.Join(outDir, "01_painting_surface.png")
	microPath := filepath.Join(outDir, "02_cross_section_micrograph.png")
	mapPath := filepath.Join(outDir, "03_layer_number_map.png")

	if err := renderSurface(surfacePath); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", surfacePath)

	if err := renderMicrograph(microPath); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", microPath)

	if err := renderLayerMap(surfacePath, mapPath); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", mapPath)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "paintsection:", err)
	os.Exit(1)
}

func openFile(path string) (*os.File, error) {
	return os.Open(path)
}

func decodePNG(f *os.File) (image.Image, error) {
	return png.Decode(f)
}
