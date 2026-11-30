// Command ensglobe renders a time-aligned meteorological ensemble on an
// orthographic globe. It emits two standalone SVG files — a global view and a
// regional zoom — using only the Go standard library.
package main

import (
	"os"
	"time"

	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/render"
	"ensglobe/svg"
	"ensglobe/wind"
)

func main() {
	cfg := ensemble.DefaultSynth()
	members, _ := ensemble.Generate(cfg)
	aligned := ensemble.Align(members, 6*time.Hour)
	stats := ensemble.Analyze(aligned)
	ensemble.MarkOutliers(members, aligned, stats)
	region := render.ComputeRegion(stats, members)

	if err := writeGlobal(members, aligned, stats, region); err != nil {
		fatal(err)
	}
	if err := writeRegion(members, aligned, stats, region); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	os.Stderr.WriteString("ensglobe: " + err.Error() + "\n")
	os.Exit(1)
}

func baseScene(members []ensemble.Member, aligned ensemble.Aligned, stats []ensemble.Stats) render.Scene {
	return render.Scene{
		Style:   render.DefaultStyle(),
		Wind:    wind.New(),
		Aligned: aligned,
		Stats:   stats,
		Members: members,
	}
}

func writeGlobal(members []ensemble.Member, aligned ensemble.Aligned, stats []ensemble.Stats, region render.RegionBounds) error {
	const size = 1500
	f, err := os.Create("artifacts/global.svg")
	if err != nil {
		return err
	}
	defer f.Close()

	c := svg.New(f, size, size)
	center := geo.LatLon{Lat: region.Center.Lat, Lon: region.Center.Lon}
	origin := svg.Pt{X: size / 2, Y: size / 2}
	cam := render.NewCamera(center, 640, render.Point(origin))
	scene := baseScene(members, aligned, stats)
	scene.Camera = cam
	scene.ClipPath = "globeClip"

	writeGlobeDefs(c, scene.ClipPath, origin, 640)
	scene.DrawBase(c)
	scene.DrawGraticule(c)
	scene.DrawWind(c, 15)
	scene.DrawRegionIndicator(c, region)
	scene.DrawTracks(c)
	scene.DrawBand(c)
	scene.DrawMean(c)
	scene.DrawTimeMarkers(c)
	scene.DrawTitle(c, 40, 52, "Ensemble forecast — global orthographic view")
	scene.DrawColorBar(c, 1410, 90, 26, 190)
	c.Close()
	return nil
}

func writeRegion(members []ensemble.Member, aligned ensemble.Aligned, stats []ensemble.Stats, region render.RegionBounds) error {
	const size = 1100
	f, err := os.Create("artifacts/region.svg")
	if err != nil {
		return err
	}
	defer f.Close()

	c := svg.New(f, size, size)
	origin := svg.Pt{X: size / 2, Y: size / 2}
	// Zoom so the region half-angle maps to 90% of the panel half-width.
	scale := (size * 0.46) / region.Half
	cam := render.NewCamera(region.Center, scale, render.Point(origin))
	scene := baseScene(members, aligned, stats)
	scene.Camera = cam
	scene.ClipPath = "regionClip"

	writeRectDefs(c, scene.ClipPath, 0, 0, size, size)
	scene.DrawBase(c)
	scene.DrawGraticule(c)
	scene.DrawWind(c, 6)
	scene.DrawTracks(c)
	scene.DrawBand(c)
	scene.DrawMean(c)
	scene.DrawTimeMarkers(c)
	scene.DrawTitle(c, 36, 50, "Regional zoom — time-aligned members and uncertainty band")
	c.Close()
	return nil
}

func writeGlobeDefs(c *svg.Canvas, id string, origin svg.Pt, radius float64) {
	c.Raw(`<defs>`)
	c.Raw(svg.Fmt(`<clipPath id="%s"><circle cx="%.2f" cy="%.2f" r="%.2f"/></clipPath>`, id, origin.X, origin.Y, radius))
	c.Raw(`</defs>`)
}

func writeRectDefs(c *svg.Canvas, id string, x, y float64, w, h int) {
	c.Raw(`<defs>`)
	c.Raw(svg.Fmt(`<clipPath id="%s"><rect x="%.2f" y="%.2f" width="%d" height="%d"/></clipPath>`,
		id, x, y, w, h))
	c.Raw(`</defs>`)
}
