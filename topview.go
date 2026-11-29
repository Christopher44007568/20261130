package main

import (
	"fmt"
	"image"
	"image/color"
)

// renderTopView builds the static overview: left panel is the loop with
// time-averaged zone occupancy (heatmap); right panel is the time-space
// diagram of every pallet (motion time, spacing and congestion zones).
func renderTopView(sim *Sim) *image.RGBA {
	cfg := sim.cfg
	W, H := 1560, 860
	c := newCanvas(W, H, colBg)

	// ---- left: layout heatmap -------------------------------------
	c.text(24, 12, "LOOP OCCUPANCY HEATMAP", 3, colText)
	lp := newCanvas(W, H, colBg) // shared pixel buffer, separate transform
	lp.img = c.img
	lp.scale = 0.58
	lp.ox, lp.oy = 30, 60
	// average occupancy per zone over the whole run
	avg := make([]float64, cfg.Zones)
	cong := make([]float64, cfg.Zones)
	for _, zs := range sim.Zones {
		for z := 0; z < cfg.Zones; z++ {
			avg[z] += zs[z].Occ
			if sim.Congested(zs[z]) {
				cong[z]++
			}
		}
	}
	n := float64(len(sim.Zones))
	stats := make([]ZoneStat, cfg.Zones)
	for z := 0; z < cfg.Zones; z++ {
		if cf := cong[z] / n; cf > 0.08 {
			stats[z] = ZoneStat{Occ: 1, Speed: 0} // congestion hotspot -> red
		} else {
			stats[z] = ZoneStat{Occ: avg[z] / n, Speed: cfg.BeltSpeed}
		}
	}
	drawTrack(lp, sim, stats)
	drawStation(lp, sim)
	// mark turn boundaries and loading station
	st, _ := sim.path.At(cfg.LoadStationS)
	lp.disc(lp.sx(st.X), lp.sy(st.Y), 8, color.RGBA{250, 250, 250, 255})
	lp.text(lp.sx(st.X)-30, lp.sy(st.Y)-34, "LOAD", 2, colText)
	// legend
	y := 60 + int(lp.scale*720) + 30
	lp.text(30, y, "AVG OCCUPANCY", 3, colText)
	x0 := 30 + c.textWidth("AVG OCCUPANCY", 3) + 16
	for x := 0; x < 200; x++ {
		col := occColor(float64(x) / 200)
		for dy := 0; dy < 16; dy++ {
			c.set(x0+x, y+dy, col)
		}
	}
	c.text(x0, y+22, "0%", 2, colText)
	c.text(x0+200-30, y+22, "100%", 2, colText)

	// ---- right: time-space diagram --------------------------------
	dx0, dx1 := 820, 1530
	dy0, dy1 := 60, 800
	c.text(dx0, 12, "MOTION TIME-SPACE S VS T", 3, colText)
	// frame
	c.line(Pt{float64(dx0), float64(dy0)}, Pt{float64(dx1), float64(dy0)}, 1, colEdge)
	c.line(Pt{float64(dx0), float64(dy1)}, Pt{float64(dx1), float64(dy1)}, 1, colEdge)
	c.line(Pt{float64(dx0), float64(dy0)}, Pt{float64(dx0), float64(dy1)}, 1, colEdge)
	c.line(Pt{float64(dx1), float64(dy0)}, Pt{float64(dx1), float64(dy1)}, 1, colEdge)
	tx := func(t float64) float64 { return float64(dx0) + t/cfg.Duration*float64(dx1-dx0) }
	sy := func(s float64) float64 { return float64(dy1) - s/sim.path.Total*float64(dy1-dy0) }
	// congestion cells (red translucent)
	zoneLen := sim.path.Total / float64(cfg.Zones)
	for si, zs := range sim.Zones {
		t := float64(si) * cfg.Dt
		for z := 0; z < cfg.Zones; z++ {
			if sim.Congested(zs[z]) {
				xa, xb := tx(t), tx(t+cfg.Dt)
				ya, yb := sy(float64(z)*zoneLen), sy(float64(z+1)*zoneLen)
				for px := int(xa); px <= int(xb); px++ {
					for py := int(yb); py <= int(ya); py++ {
						c.mix(px, py, color.RGBA{220, 50, 40, 255}, 0.35)
					}
				}
			}
		}
	}
	// turn boundary grid lines
	acc := 0.0
	for _, sg := range sim.path.Segs {
		acc += sg.Len
		c.line(Pt{float64(dx0), sy(acc)}, Pt{float64(dx1), sy(acc)}, 1,
			color.RGBA{70, 74, 82, 255})
	}
	// pallet traces, coloured by current load
	palCols := []color.RGBA{}
	for i := range sim.pallets {
		palCols = append(palCols, color.RGBA{uint8(90 + (i*67)%160), uint8(120 + (i*41)%120), uint8(140 + (i*97)%110), 255})
	}
	for i := range sim.pallets {
		prev := Pt{tx(sim.Snaps[0].T), sy(sim.Snaps[0].S[i])}
		for k := 1; k < len(sim.Snaps); k++ {
			snap := sim.Snaps[k]
			p := Pt{tx(snap.T), sy(snap.S[i])}
			// skip the wrap jump so traces do not streak across the plot
			if sim.Snaps[k].S[i] >= sim.Snaps[k-1].S[i]-1 {
				c.line(prev, p, 2, palCols[i])
			}
			prev = p
		}
	}
	c.text(dx0, dy1+12, "T=0", 2, colText)
	c.text(dx1-60, dy1+12, fmt.Sprintf("T=%.0FS", cfg.Duration), 2, colText)
	c.text(dx0, dy0-18, fmt.Sprintf("S=%dMM", int(sim.path.Total)), 2, colText)
	c.text(dx0, dy1-14, "S=0", 2, colText)
	return c.img
}
