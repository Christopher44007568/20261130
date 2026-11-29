package main

import (
	"image"
	"image/color/palette"
	"image/gif"
)

// renderReplay builds an animated GIF of the congestion window [t0, t1].
// Frames are taken from the recorded snapshots, which sit exactly on the
// Dt grid, so every replayed (or paused) frame matches the timeline.
func renderReplay(sim *Sim, t0, t1, frameStep float64) *gif.GIF {
	g := &gif.GIF{}
	for t := t0; t <= t1+1e-9; t += frameStep {
		k := int(t / sim.cfg.Dt)
		if k >= len(sim.Snaps) {
			k = len(sim.Snaps) - 1
		}
		frame := renderFrameAt(sim, k)
		pm := image.NewPaletted(frame.Bounds(), palette.Plan9)
		for y := frame.Bounds().Min.Y; y < frame.Bounds().Max.Y; y++ {
			for x := frame.Bounds().Min.X; x < frame.Bounds().Max.X; x++ {
				pm.Set(x, y, frame.At(x, y))
			}
		}
		g.Image = append(g.Image, pm)
		g.Delay = append(g.Delay, int(frameStep*100))
	}
	return g
}

// renderFrameAt renders snapshot k of the recorded run.
func renderFrameAt(sim *Sim, k int) *image.RGBA {
	snap := sim.Snaps[k]
	stats := sim.Zones[k]
	sub := &Sim{cfg: sim.cfg, path: sim.path}
	sub.Snaps = []Snapshot{snap}
	sub.Zones = [][]ZoneStat{stats}
	return renderFrame(sub, true)
}
