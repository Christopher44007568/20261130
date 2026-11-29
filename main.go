package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"terrainviz/internal/dem"
	"terrainviz/internal/render"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "terrainviz:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		demPath    = flag.String("dem", "", "input grayscale elevation PNG; empty uses the built-in demo")
		outDir     = flag.String("outdir", "out", "output directory")
		width      = flag.Int("width", 1000, "main map width in pixels")
		height     = flag.Int("height", 750, "main map height in pixels")
		zoomWidth  = flag.Int("zoom-width", 720, "cliff detail width in pixels")
		zoomHeight = flag.Int("zoom-height", 540, "cliff detail height in pixels")
		azimuths   = flag.String("azimuths", "", "comma-separated light bearings; e.g. 315,45,180")
		altitude   = flag.Float64("altitude", 40, "altitude of -azimuths lights in degrees")
		interval   = flag.Float64("interval", 0, "contour interval; zero chooses a round interval")
		majorEvery = flag.Int("major-every", 5, "draw every Nth contour as a major line")
		noLegend   = flag.Bool("no-legend", false, "hide the aspect colour compass")
	)
	flag.Parse()

	g := dem.GenerateDemo()
	if *demPath != "" {
		var err error
		g, err = dem.LoadGrayPNG(*demPath)
		if err != nil {
			return err
		}
	}
	if err := g.Validate(); err != nil {
		return err
	}
	lo, hi := g.MinMax()
	if *interval <= 0 {
		*interval = niceInterval(hi - lo)
	}
	if *interval <= 0 {
		return fmt.Errorf("elevation range is flat; no contour interval can be inferred")
	}

	lighting := render.DefaultLighting()
	if *azimuths != "" {
		lights, err := render.ParseLightAzimuths(*azimuths, *altitude)
		if err != nil {
			return err
		}
		lighting = render.Lighting{Lights: lights, Ambient: 0.16, Diffuse: 1.02}
		// Direction changes are visual only. The grid is never rewritten.
	}
	levels := render.ContourLevels(lo, hi, *interval)
	contours := render.ExtractContours(g, levels)
	cliff := render.CliffView(g, float64(*zoomWidth)/float64(*zoomHeight))

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return err
	}
	mapPath := filepath.Join(*outDir, "terrain.png")
	zoomPath := filepath.Join(*outDir, "cliff_zoom.png")
	heightPath := filepath.Join(*outDir, "height.png")

	mainImg, err := render.RenderMap(g, render.FullView(g), render.MapOptions{
		Width:      *width,
		Height:     *height,
		Lighting:   lighting,
		Contours:   contours,
		Interval:   *interval,
		MajorEvery: *majorEvery,
		Legend:     !*noLegend,
		Markers:    []render.View{cliff},
	})
	if err != nil {
		return err
	}
	if err := render.EncodePNG(mapPath, mainImg); err != nil {
		return err
	}
	zoomImg, err := render.RenderMap(g, cliff, render.MapOptions{
		Width:      *zoomWidth,
		Height:     *zoomHeight,
		Lighting:   lighting,
		Contours:   contours,
		Interval:   *interval,
		MajorEvery: *majorEvery,
	})
	if err != nil {
		return err
	}
	if err := render.EncodePNG(zoomPath, zoomImg); err != nil {
		return err
	}
	if err := g.SaveGray16(heightPath); err != nil {
		return err
	}

	fmt.Printf("terrain:    %s (%dx%d)\n", mapPath, *width, *height)
	fmt.Printf("cliff zoom: %s (%dx%d)\n", zoomPath, *zoomWidth, *zoomHeight)
	fmt.Printf("height map: %s (lighting-independent 16-bit)\n", heightPath)
	fmt.Printf("elevation:  %.1f..%.1f, contour interval %.3g, %d closed loops\n", lo, hi, *interval, len(contours))
	return nil
}

func niceInterval(span float64) float64 {
	if span <= 0 || math.IsNaN(span) || math.IsInf(span, 0) {
		return 0
	}
	raw := span / 12
	power := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, mult := range []float64{1, 2, 2.5, 5, 10} {
		if candidate := mult * power; candidate >= raw {
			return candidate
		}
	}
	return 10 * power
}
