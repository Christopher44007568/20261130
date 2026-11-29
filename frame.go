package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

var (
	colBg     = color.RGBA{28, 30, 34, 255}
	colBelt   = color.RGBA{74, 78, 86, 255}
	colEdge   = color.RGBA{120, 126, 136, 255}
	colGuard  = color.RGBA{150, 60, 50, 255}
	colText   = color.RGBA{220, 224, 230, 255}
	colPallet = color.RGBA{196, 200, 208, 255}
)

// loadColor maps load fraction 0..1 to green -> yellow -> red.
func loadColor(f float64) color.RGBA {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	var r, g, b float64
	switch {
	case f < 0.5:
		t := f * 2
		r = 60 + t*(235-60)
		g = 200 + t*(200-200)
		b = 80 + t*(50-80)
	default:
		t := (f - 0.5) * 2
		r = 235 + t*(225-235)
		g = 200 + t*(60-200)
		b = 50 + t*(45-50)
	}
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}

// occColor maps zone occupancy 0..1 to a tint for the belt.
func occColor(f float64) color.RGBA {
	if f > 1 {
		f = 1
	}
	return color.RGBA{uint8(60 + 160*f), uint8(170 - 130*f), 70, 255}
}

// drawTrack renders guards, belt and centre line for the whole loop.
func drawTrack(c *canvas, sim *Sim, stats []ZoneStat) {
	cfg := sim.cfg
	// turn guards: curved plates just outside the belt edge
	for _, g := range sim.path.Guards(sim.guardOff()) {
		seg := (g.A1 - g.A0) / 24
		for i := 0; i < 24; i++ {
			a0 := g.A0 + float64(i)*seg
			a1 := a0 + seg
			r := g.R + g.Off + 9
			p0 := Pt{g.ArcC.X + r*math.Cos(a0), g.ArcC.Y + r*math.Sin(a0)}
			p1 := Pt{g.ArcC.X + r*math.Cos(a1), g.ArcC.Y + r*math.Sin(a1)}
			c.line(p0, p1, 16, colGuard)
		}
	}
	// belt per zone, tinted by occupancy
	zoneLen := sim.path.Total / float64(cfg.Zones)
	for z := 0; z < cfg.Zones; z++ {
		col := colBelt
		if stats != nil {
			col = colBelt
			tint := occColor(stats[z].Occ)
			if sim.Congested(stats[z]) {
				tint = color.RGBA{230, 60, 40, 255}
			}
			blend(&col, tint, 0.6)
		}
		steps := int(zoneLen/12) + 1
		for i := 0; i < steps; i++ {
			s0 := float64(z)*zoneLen + float64(i)/float64(steps)*zoneLen
			s1 := float64(z)*zoneLen + float64(i+1)/float64(steps)*zoneLen
			p0, _ := sim.path.At(s0)
			p1, _ := sim.path.At(s1)
			c.line(p0, p1, cfg.PalletWid+20, col)
		}
	}
	// edges and centre line
	prev, _ := sim.path.At(0)
	for s := 24.0; s <= sim.path.Total+1; s += 24 {
		p, _ := sim.path.At(math.Min(s, sim.path.Total-0.01))
		c.line(prev, p, 2, colEdge)
		prev = p
	}
}

// drawStation marks the processing station zone on the belt.
func drawStation(c *canvas, sim *Sim) {
	cfg := sim.cfg
	zoneLen := sim.path.Total / float64(cfg.Zones)
	z := int(cfg.WorkStationS / zoneLen)
	p0, _ := sim.path.At(float64(z) * zoneLen)
	p1, _ := sim.path.At(float64(z+1) * zoneLen)
	c.line(p0, p1, cfg.PalletWid+20, color.RGBA{70, 110, 190, 255})
	mid, _ := sim.path.At((float64(z) + 0.5) * zoneLen)
	c.text(c.sx(mid.X)-20, c.sy(mid.Y)-8, "WORK", 2, color.RGBA{235, 240, 250, 255})
}

// drawPallet renders one pallet with its load colour band and kg label.
func drawPallet(c *canvas, sim *Sim, snap *Snapshot, i int) {
	cfg := sim.cfg
	pt, ang := sim.path.At(snap.S[i])
	f := snap.Load[i] / cfg.RefLoad
	body := rectRot(pt, ang, cfg.PalletLen/2, cfg.PalletWid/2)
	c.polyFill(body, color.RGBA{210, 213, 219, 255})
	// load colour band: central stripe across the pallet, width ~ load
	bandW := cfg.PalletWid * (0.25 + 0.7*math.Min(1, f)) / 2
	band := rectRot(pt, ang, cfg.PalletLen/2-6, bandW)
	c.polyFill(band, loadColor(f))
	// outline
	for k := 0; k < 4; k++ {
		c.line(body[k], body[(k+1)%4], 2.5, color.RGBA{40, 42, 46, 255})
	}
	// kg label
	label := fmt.Sprintf("%d", int(snap.Load[i]))
	k := 2
	w := c.textWidth(label, k)
	c.text(c.sx(pt.X)-w/2, c.sy(pt.Y)-5*k/2, label, k, color.RGBA{20, 22, 26, 255})
}

// renderFrame draws the full top-view frame for the sim's current state.
func renderFrame(sim *Sim, paused bool) *image.RGBA {
	cfg := sim.cfg
	W, H := 1240, 900
	c := newCanvas(W, H, colBg)
	c.scale = 1.0
	c.ox, c.oy = 20, 30
	snap := sim.Snaps[len(sim.Snaps)-1]
	stats := sim.Zones[len(sim.Zones)-1]

	drawTrack(c, sim, stats)
	drawStation(c, sim)
	for i := range snap.S {
		drawPallet(c, sim, &snap, i)
	}

	// HUD
	y := 780
	state := "RUNNING"
	if paused {
		state = "PAUSED"
	}
	c.text(24, y, fmt.Sprintf("T=%.2FS %s", snap.T, state), 3, colText)
	cong := 0
	for _, zs := range stats {
		if sim.Congested(zs) {
			cong++
		}
	}
	c.text(24, y+34, fmt.Sprintf("ZONES %d  CONGESTED %d", cfg.Zones, cong), 3, colText)
	c.text(24, y+68, "LOAD BAND KG:", 3, colText)
	// load legend gradient
	x0 := 24 + c.textWidth("LOAD BAND KG:", 3) + 16
	for x := 0; x < 220; x++ {
		col := loadColor(float64(x) / 220)
		for dy := 0; dy < 18; dy++ {
			c.set(x0+x, y+68+dy, col)
		}
	}
	c.text(x0, y+92, "0", 2, colText)
	c.text(x0+220-24, y+92, fmt.Sprintf("%d", int(cfg.RefLoad)), 2, colText)
	return c.img
}
