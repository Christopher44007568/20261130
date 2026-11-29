package main

import (
	"image/color"
	"math"
	"sort"
	"testing"
)

func TestTemporalAndSpatialDirectionCoherence(t *testing.T) {
	layer := newLayer(0, demoViews()[0], buildPortMap())
	prev := map[uint64]float64{}
	frames := make([]map[uint64]float64, 3)
	for f := 0; f < 3; f++ {
		frames[f] = map[uint64]float64{}
		for _, s := range layer.BuildSamples(f, prev) {
			frames[f][s.Key] = s.Angle
		}
	}
	for f := 1; f < len(frames); f++ {
		for key, a1 := range frames[f] {
			a0, ok := frames[f-1][key]
			if !ok {
				continue
			}
			if d := shortestAngle(a0, a1); d > 0.46 {
				t.Fatalf("site %d flipped between frames: %.3f rad", key, d)
			}
		}
	}

	samples := layer.BuildSamples(6, prev)
	sort.Slice(samples, func(i, j int) bool {
		if samples[i].Screen.Y == samples[j].Screen.Y {
			return samples[i].Screen.X < samples[j].Screen.X
		}
		return samples[i].Screen.Y < samples[j].Screen.Y
	})
	for i := range samples {
		for j := i + 1; j < len(samples); j++ {
			if samples[j].Screen.Sub(samples[i].Screen).Length() > 30 {
				continue
			}
			if d := shortestAngle(samples[i].Angle, samples[j].Angle); d > 0.9 {
				t.Fatalf("nearby arrows disagree by %.3f rad", d)
			}
		}
	}
}

func TestScenarioHasCalmGaleAndZoomLevels(t *testing.T) {
	layers := newLayers(buildPortMap(), demoViews())
	prev := map[uint64]float64{}
	calm := 0
	for _, s := range layers[0].BuildSamples(0, prev) {
		if s.Arrow.Calm {
			calm++
		}
	}
	if calm == 0 {
		t.Fatal("calm frame has no calm markers")
	}

	gale := 0.0
	prev = map[uint64]float64{}
	for _, s := range layers[0].BuildSamples(6, prev) {
		gale = math.Max(gale, s.Speed)
	}
	if gale < 11 {
		t.Fatalf("strong-wind frame never reaches gale palette: %.2f m/s", gale)
	}
	if !(len(layers[0].Seeds) > len(layers[1].Seeds) &&
		len(layers[1].Seeds) > len(layers[2].Seeds)) {
		t.Fatalf("zoom-out density did not decrease: %d, %d, %d",
			len(layers[0].Seeds), len(layers[1].Seeds), len(layers[2].Seeds))
	}
}

func TestRenderFrameLeavesLandUntouched(t *testing.T) {
	layers := newLayers(buildPortMap(), demoViews())
	prev := map[uint64]float64{}
	samples := layers[0].BuildSamples(6, prev)
	img := renderFrame(layers[0].Land, samples)
	if got := img.Bounds().Size(); got.X != CanvasWidth || got.Y != CanvasHeight {
		t.Fatalf("unexpected frame size: %v", got)
	}
	want := color.RGBA{R: landColor.R, G: landColor.G, B: landColor.B, A: 255}
	for y := 108; y <= 125; y++ {
		for x := 135; x <= 165; x++ {
			if got := img.RGBAAt(x, y); got != want {
				t.Fatalf("wind ink penetrated island at (%d,%d): %+v", x, y, got)
			}
		}
	}
}
