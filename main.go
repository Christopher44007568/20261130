package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"terrainrelief/internal/render"
	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
	"terrainrelief/internal/verify"
)

type outputSpec struct {
	name       string
	camera     func() render.Camera
	style      render.Style
	projection render.Projection
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", 600, "image width")
	height := flag.Int("height", 400, "image height")
	supersample := flag.Int("ss", 2, "supersampling factor")
	flag.Parse()

	started := time.Now()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	ter := terrain.New()
	tex := satellite.Generate()
	specs := []outputSpec{
		{"top.png", render.TopCamera, render.Satellite, render.Correct},
		{"oblique.png", render.ObliqueCamera, render.Satellite, render.Correct},
		{"wrong.png", render.ObliqueCamera, render.Satellite, render.FlatPlane},
		{"top-scale.png", render.TopCamera, render.ScaleOverlay, render.Correct},
		{"oblique-scale.png", render.ObliqueCamera, render.ScaleOverlay, render.Correct},
		{"wrong-scale.png", render.ObliqueCamera, render.ScaleOverlay, render.FlatPlane},
	}
	for _, spec := range specs {
		opt := render.Options{
			Width:      *width,
			Height:     *height,
			SS:         *supersample,
			Style:      spec.style,
			Projection: spec.projection,
		}
		img := render.Render(ter, tex, spec.camera(), opt)
		if err := writePNG(filepath.Join(*outDir, spec.name), img); err != nil {
			fatal(err)
		}
		fmt.Printf("rendered %s\n", spec.name)
	}
	if err := writeReport(filepath.Join(*outDir, "report.json"), ter, tex, *width, *height, time.Since(started)); err != nil {
		fatal(err)
	}
	fmt.Printf("done in %s\n", time.Since(started).Round(time.Millisecond))
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeReport(path string, ter *terrain.Terrain, tex *satellite.Texture, width, height int, elapsed time.Duration) error {
	metrics := verify.Analyze(ter, tex)
	report := map[string]any{
		"width":                width,
		"height":               height,
		"coordinateSystem":     "WGS84 longitude/latitude drape",
		"terrainGrid":          [2]int{terrain.GridWidth, terrain.GridHeight},
		"verticalExaggeration": terrain.VerticalExp,
		"elapsedMillis":        elapsed.Milliseconds(),
		"texture": map[string]any{
			"width":           satellite.TextureWidth,
			"height":          satellite.TextureHeight,
			"mipLevels":       len(tex.Levels),
			"opaquePixels":    metrics.SatelliteOpaquePixels,
			"coastLeakPixels": metrics.CoastLeakPixels,
		},
		"scale":                 metrics.Scale,
		"partitionVertexCounts": metrics.PartitionVertexCounts,
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
