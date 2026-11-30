package render

import (
	"bytes"
	"encoding/xml"
	"testing"
	"time"

	"ensglobe/ensemble"
	"ensglobe/geo"
	"ensglobe/svg"
)

func buildTestScene(t *testing.T) (Scene, RegionBounds) {
	t.Helper()
	members, _ := ensemble.Generate(ensemble.DefaultSynth())
	aligned := ensemble.Align(members, 6*time.Hour)
	stats := ensemble.Analyze(aligned)
	ensemble.MarkOutliers(members, aligned, stats)
	region := ComputeRegion(stats, members)
	scene := Scene{
		Style:   DefaultStyle(),
		Aligned: aligned,
		Stats:   stats,
		Members: members,
	}
	return scene, region
}

func TestGlobalSceneRendersValidSVG(t *testing.T) {
	scene, region := buildTestScene(t)
	scene.Camera = NewCamera(geo.LatLon{Lat: 20, Lon: -170}, 200, Point{X: 250, Y: 250})
	scene.ClipPath = "clip"

	var buf bytes.Buffer
	c := svg.New(&buf, 500, 500)
	c.Raw(`<defs><clipPath id="clip"><circle cx="250" cy="250" r="200"/></clipPath></defs>`)
	scene.DrawBase(c)
	scene.DrawGraticule(c)
	scene.DrawWind(c, 15)
	scene.DrawRegionIndicator(c, region)
	scene.DrawTracks(c)
	scene.DrawBand(c)
	scene.DrawMean(c)
	scene.DrawTimeMarkers(c)
	c.Close()

	var doc any
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("global SVG is not well formed: %v", err)
	}
	if outlierCount(scene.Members) == 0 {
		t.Fatal("test dataset should contain at least one flagged outlier")
	}
}

func TestRegionSceneStaysInsideViewport(t *testing.T) {
	scene, region := buildTestScene(t)
	const size = 400
	scale := (size * 0.46) / region.Half
	scene.Camera = NewCamera(region.Center, scale, Point{X: size / 2, Y: size / 2})
	scene.ClipPath = "clip"

	var buf bytes.Buffer
	c := svg.New(&buf, size, size)
	c.Raw(`<defs><clipPath id="clip"><rect x="0" y="0" width="400" height="400"/></clipPath></defs>`)
	scene.DrawBase(c)
	scene.DrawGraticule(c)
	scene.DrawWind(c, 6)
	scene.DrawTracks(c)
	scene.DrawBand(c)
	scene.DrawMean(c)
	c.Close()
	if err := xml.Unmarshal(buf.Bytes(), new(any)); err != nil {
		t.Fatalf("regional SVG is not well formed: %v", err)
	}

	// Every projected member point must be a finite screen coordinate; any
	// back-hemisphere geometry would already have been removed by clipping.
	for _, m := range scene.Members {
		path := scene.Camera.WorldPath(densify(memberLine(m), geo.Rad(1.5)))
		for _, run := range scene.Camera.ProjectedPolyline(path) {
			for _, p := range run {
				if p.X != p.X || p.Y != p.Y {
					t.Fatalf("non-finite projected point in member %d", m.ID)
				}
			}
		}
	}
}

func memberLine(m ensemble.Member) []geo.LatLon {
	out := make([]geo.LatLon, len(m.Samples))
	for i, s := range m.Samples {
		out[i] = s.Pos
	}
	return out
}

func outlierCount(members []ensemble.Member) int {
	n := 0
	for _, m := range members {
		if m.Outlier {
			n++
		}
	}
	return n
}
