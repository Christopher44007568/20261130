// Command rasterize renders preview PNGs of the same scenes emitted as SVG.
// It exists for environments without an SVG viewer and uses only the standard
// library. Run: go run ./cmd/rasterize
package main

import (
	"image/png"
	"os"
	"time"

	"ensglobe/ensemble"
	"ensglobe/render"
	"ensglobe/wind"
)

func main() {
	cfg := ensemble.DefaultSynth()
	members, _ := ensemble.Generate(cfg)
	aligned := ensemble.Align(members, 6*time.Hour)
	stats := ensemble.Analyze(aligned)
	ensemble.MarkOutliers(members, aligned, stats)
	region := render.ComputeRegion(stats, members)

	global := buildScene(members, aligned, stats)
	global.Camera = render.NewCamera(region.Center, 640, render.Point{X: 750, Y: 750})
	if err := writePNG("artifacts/global_preview.png", 1500, global, true, 15, region); err != nil {
		panic(err)
	}

	local := buildScene(members, aligned, stats)
	const size = 1100
	scale := (size * 0.46) / region.Half
	local.Camera = render.NewCamera(region.Center, scale, render.Point{X: size / 2, Y: size / 2})
	if err := writePNG("artifacts/region_preview.png", size, local, false, 6, render.RegionBounds{}); err != nil {
		panic(err)
	}
}

func buildScene(members []ensemble.Member, aligned ensemble.Aligned, stats []ensemble.Stats) render.Scene {
	return render.Scene{
		Style:   render.DefaultStyle(),
		Wind:    wind.New(),
		Aligned: aligned,
		Stats:   stats,
		Members: members,
	}
}

func writePNG(path string, size int, scene render.Scene, circle bool, windStep float64, region render.RegionBounds) error {
	p := newPreview(size, scene, circle)
	p.graticule()
	p.windBarbs(windStep)
	if region.Half > 0 {
		p.RegionIndicator(region)
	}
	p.tracks()
	p.band()
	p.mean()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, p.im.RGBA())
}
