package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Renders three views with zero external dependencies:
//   - global equirectangular comparison (antimeridian-safe)
//   - north-polar azimuthal stereographic (boundary fallback, pole converges)
//   - south-polar azimuthal stereographic (Antarctica front and centre)
func main() {
	outDir := "out"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	views := []struct {
		name string
		fn   func(string) error
	}{
		{"global_equirectangular.png", RenderGlobal},
		{"arctic_stereographic.png", func(p string) error { return RenderPolar(p, true) }},
		{"antarctic_stereographic.png", func(p string) error { return RenderPolar(p, false) }},
	}
	for _, v := range views {
		path := filepath.Join(outDir, v.name)
		if err := v.fn(path); err != nil {
			log.Fatalf("render %s: %v", v.name, err)
		}
		fmt.Println("wrote", path)
	}
}
