package main

import (
	"image/color"
	"math"
)

// orderColors maps Strahler order to a channel color.
var orderColors = []color.RGBA{
	{0, 0, 0, 0},
	{120, 170, 220, 255}, // 1: headwater
	{80, 140, 215, 255},  // 2
	{50, 110, 205, 255},  // 3
	{30, 85, 190, 255},   // 4
	{15, 60, 170, 255},   // 5+
}

func orderColor(order int) color.RGBA {
	if order >= len(orderColors) {
		return orderColors[len(orderColors)-1]
	}
	return orderColors[order]
}

var (
	colConfluence = color.RGBA{255, 240, 200, 255}
	colLabel      = color.RGBA{20, 20, 20, 255}
	colBackflow   = color.RGBA{220, 40, 30, 255}
	colRidge      = color.RGBA{255, 140, 0, 255}
	colFaint      = color.RGBA{90, 120, 160, 255}
	colArrow      = color.RGBA{12, 28, 70, 255}
	colArrowBad   = color.RGBA{110, 10, 10, 255}
	colMark       = color.RGBA{255, 225, 40, 255}
)

// drawReach renders one observed polyline with seasonal water width and
// flow-direction arrows spaced along the reach.
func drawReach(v *View, cells [][2]int, halfWidth float64, c, arrowCol color.RGBA, arrowEvery int) {
	for i := 0; i+1 < len(cells); i++ {
		v.line(cells[i], cells[i+1], halfWidth, c)
	}
	step := arrowEvery
	if step < 1 {
		return // arrows disabled for faint background reaches
	}
	for i := 0; i+step < len(cells); i += step {
		v.arrow(cells[i], cells[i+step], float64(v.Scale)*0.45, arrowCol)
	}
}

// RenderOverview draws the whole basin: channels colored by Strahler order,
// width scaled by seasonal discharge, confluences labeled with their order.
func RenderOverview(dem *DEM, obs *ObservedNet, season float64, scale int) *View {
	v := NewView(dem, 0, 0, dem.W, dem.H, scale)
	for _, s := range obs.Net.Segs {
		w := obs.Net.Width(s, season) * float64(scale) / 2
		drawReach(v, obs.Cells[s.ID], w, orderColor(s.Order), colArrow, 12)
	}
	for _, s := range obs.Net.Segs {
		if len(s.Ups) == 0 || s.Order < 2 {
			continue
		}
		head := obs.Cells[s.ID][0]
		v.circle(head, float64(scale)*0.9, colConfluence)
		px, py := v.toPx(head[0], head[1])
		v.drawNumber(px+3*scale/2, py-5*scale/2, maxInt(1, scale/2), s.Order, colLabel)
	}
	return v
}

// RenderConfluence zooms into the highest-order confluence for a detailed
// look at tributary merging, arrow direction, and seasonal width.
func RenderConfluence(dem *DEM, obs *ObservedNet, season float64, window, scale int) *View {
	// Prefer the highest-order confluence that fits inside the window without
	// clipping against the map border.
	var hub *Segment
	bestMargin := -1
	for _, s := range obs.Net.Segs {
		if len(s.Ups) == 0 {
			continue
		}
		head := obs.Cells[s.ID][0]
		margin := minInt(minInt(head[0], dem.W-head[0]), minInt(head[1], dem.H-head[1]))
		if hub == nil || s.Order > hub.Order || (s.Order == hub.Order && margin > bestMargin) {
			hub = s
			bestMargin = margin
		}
	}
	if hub == nil {
		hub = obs.Net.Segs[len(obs.Net.Segs)-1]
	}
	center := obs.Cells[hub.ID][0]
	minX := clamp(center[0]-window/2, 0, dem.W-window)
	minY := clamp(center[1]-window/2, 0, dem.H-window)
	v := NewView(dem, minX, minY, window, window, scale)

	// Draw every reach that passes through the window.
	for _, s := range obs.Net.Segs {
		cells := obs.Cells[s.ID]
		if !inWindow(cells, minX, minY, window) {
			continue
		}
		w := obs.Net.Width(s, season) * float64(scale) / 3
		drawReach(v, cells, w, orderColor(s.Order), colArrow, 6)
	}
	// Mark the hub confluence and label tributary orders.
	v.circle(center, float64(scale)*1.5, colConfluence)
	px, py := v.toPx(center[0], center[1])
	v.drawNumber(px+2*scale, py-4*scale, maxInt(2, scale/3), hub.Order, colLabel)
	for _, up := range hub.Ups {
		s := obs.Net.Segs[up]
		mid := obs.Cells[up][len(obs.Cells[up])/2]
		mx, my := v.toPx(mid[0], mid[1])
		v.drawNumber(mx+2*scale, my-2*scale, maxInt(2, scale/3), s.Order, colLabel)
	}
	return v
}

// RenderErrors highlights every detected inconsistency: backflow reaches in
// red, ridge crossings in orange, over a dimmed correct network.
func RenderErrors(dem *DEM, obs *ObservedNet, errs []SegError, scale int) *View {
	v := NewView(dem, 0, 0, dem.W, dem.H, scale)
	bad := make(map[int]bool)
	for _, e := range errs {
		bad[e.SegID] = true
	}
	for _, s := range obs.Net.Segs {
		if bad[s.ID] {
			continue
		}
		drawReach(v, obs.Cells[s.ID], float64(scale)*0.4, colFaint, colFaint, 0)
	}
	for _, s := range obs.Net.Segs {
		if !bad[s.ID] {
			continue
		}
		cells := obs.Cells[s.ID]
		drawReach(v, cells, float64(scale)*1.1, colBackflow, colArrowBad, 8)
	}
	for _, e := range errs {
		c := colMark
		if e.Kind == ErrRidgeCross {
			c = colRidge
		}
		v.circle(e.At, float64(scale)*1.2, c)
	}
	return v
}

func inWindow(cells [][2]int, minX, minY, window int) bool {
	for _, c := range cells {
		if c[0] >= minX && c[0] < minX+window && c[1] >= minY && c[1] < minY+window {
			return true
		}
	}
	return false
}

func maxInt(a, b int) int {
	return int(math.Max(float64(a), float64(b)))
}

func minInt(a, b int) int {
	return int(math.Min(float64(a), float64(b)))
}
