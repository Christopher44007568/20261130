package main

import (
	"fmt"
	"image/color"
	"math"
)

func drawPlan(c *Canvas, pm planMap, r *Report) {
	drawPlanHeader(c, r)
	drawRoomBase(c, pm)
	drawHeatField(c, pm, r)
	if r.Mode == ViewMulti {
		drawRedundancyContours(c, pm, r)
	}
	if r.Mode == ViewBlind {
		drawBlindContours(c, pm, r)
	}
	drawFloorGrid(c, pm)
	drawSensorFans(c, pm, r)
	drawWalls(c, pm, r.Scene)
	drawSensors(c, pm, r)
	drawPlanTicks(c, pm)
}

func drawPlanHeader(c *Canvas, r *Report) {
	c.Text(float64(planX+26), 158, "FLOOR COVERAGE", 2, colInk)
	c.Text(float64(planX+26), 181, r.Mode.Subtitle(), 1, colMuted)

	drawHeatRamp(c, 704, 160, 112, 7)
	c.Text(704, 174, "0", 1, colFaint)
	c.TextRight(816, 174, "1.0", 1, colFaint)

	c.RoundedRect(850, 157, 126, 28, 8, colPanel2)
	c.StrokeRoundedRect(850, 157, 126, 28, 8, 1, color.NRGBA{R: 112, G: 141, B: 145, A: 42})
	c.Text(862, 168, "REQ Q", 1, colFaint)
	c.Text(906, 165, fmt.Sprintf("%.2f", r.Threshold), 2, colWarn)
}

func drawHeatRamp(c *Canvas, x, y, w, h float64) {
	steps := int(w)
	for i := 0; i < steps; i++ {
		q := float64(i) / float64(steps-1)
		c.FillRect(x+float64(i), y, 1.1, h, HeatColor(q))
	}
	c.StrokeRoundedRect(x-1, y-1, w+2, h+2, 2, 1, color.NRGBA{R: 101, G: 127, B: 132, A: 50})
}

func drawRoomBase(c *Canvas, pm planMap) {
	c.FillRect(pm.X0, pm.Y0, pm.W(), pm.H(), rgb("#08181d"))
	c.FillRect(pm.X0, pm.Y0, pm.W(), pm.H()*0.5, rgba("#0c2228", 105))
	c.StrokeRoundedRect(pm.X0, pm.Y0, pm.W(), pm.H(), 3, 1,
		color.NRGBA{R: 93, G: 130, B: 137, A: 80})
}

func drawHeatField(c *Canvas, pm planMap, r *Report) {
	x0 := int(math.Floor(pm.X0))
	x1 := int(math.Ceil(pm.X0 + pm.W()))
	y0 := int(math.Floor(pm.Y0))
	y1 := int(math.Ceil(pm.Y0 + pm.H()))
	g := r.Grid
	for py := y0; py < y1; py++ {
		wy := pm.Max.Y - (float64(py)+0.5-pm.Y0)/pm.Scale
		for px := x0; px < x1; px++ {
			wx := pm.Min.X + (float64(px)+0.5-pm.X0)/pm.Scale
			world := Vec2{wx, wy}
			q := g.SampledQuality(world)
			if r.Mode == ViewBlind {
				if q < r.Threshold {
					stripe := (px+py)%13 < 2
					if stripe {
						c.BlendPixel(px, py, rgba("#ff7363", 205))
					} else {
						c.BlendPixel(px, py, rgba("#7f2927", 125))
					}
				} else {
					c.BlendPixel(px, py, withAlpha(HeatColor(q), 150))
				}
				continue
			}
			if q > 0.006 {
				c.BlendPixel(px, py, HeatColor(q))
			}
			if r.Mode == ViewSingle && q < 0.02 {
				ix := int((wx - g.Min.X) / (g.Max.X - g.Min.X) * float64(g.NX))
				iy := int((wy - g.Min.Y) / (g.Max.Y - g.Min.Y) * float64(g.NY))
				if ix >= 0 && iy >= 0 && ix < g.NX && iy < g.NY {
					i := iy*g.NX + ix
					if g.TargetMask[i] && g.BlockMask[i*len(g.Sensors)] {
						if (px+py)%12 < 2 {
							c.BlendPixel(px, py, rgba("#ffb45e", 95))
						}
					}
				}
			}
		}
	}
}

func drawRedundancyContours(c *Canvas, pm planMap, r *Report) {
	g := r.Grid
	dx := pm.W() / float64(g.NX)
	dy := pm.H() / float64(g.NY)
	count := func(ix, iy int) int {
		if ix < 0 || iy < 0 || ix >= g.NX || iy >= g.NY {
			return 0
		}
		i := iy*g.NX + ix
		if !g.TargetMask[i] {
			return 0
		}
		n := 0
		for si := range g.Sensors {
			if g.Qualities[i*len(g.Sensors)+si] >= r.Threshold {
				n++
			}
		}
		return n
	}
	lineCol := color.NRGBA{R: 236, G: 249, B: 237, A: 86}
	for iy := 0; iy < g.NY; iy++ {
		for ix := 0; ix < g.NX; ix++ {
			a := count(ix, iy) >= 2
			if ix+1 < g.NX && a != (count(ix+1, iy) >= 2) {
				x := pm.X0 + float64(ix+1)*dx
				y := pm.Y0 + float64(g.NY-iy-1)*dy
				c.Line(x, y, x, y+dy, 1, lineCol)
			}
			if iy+1 < g.NY && a != (count(ix, iy+1) >= 2) {
				x := pm.X0 + float64(ix)*dx
				y := pm.Y0 + float64(g.NY-iy-1)*dy
				c.Line(x, y, x+dx, y, 1, lineCol)
			}
		}
	}
}

func drawBlindContours(c *Canvas, pm planMap, r *Report) {
	g := r.Grid
	dx := pm.W() / float64(g.NX)
	dy := pm.H() / float64(g.NY)
	blind := func(ix, iy int) bool {
		if ix < 0 || iy < 0 || ix >= g.NX || iy >= g.NY {
			return false
		}
		return g.Cells[iy*g.NX+ix].Quality < r.Threshold
	}
	for iy := 0; iy < g.NY; iy++ {
		for ix := 0; ix < g.NX; ix++ {
			a := blind(ix, iy)
			if ix+1 < g.NX && a != blind(ix+1, iy) {
				x := pm.X0 + float64(ix+1)*dx
				y := pm.Y0 + float64(g.NY-iy-1)*dy
				c.Line(x, y, x, y+dy, 1, rgba("#ffb09f", 80))
			}
			if iy+1 < g.NY && a != blind(ix, iy+1) {
				x := pm.X0 + float64(ix)*dx
				y := pm.Y0 + float64(g.NY-iy-1)*dy
				c.Line(x, y, x+dx, y, 1, rgba("#ffb09f", 80))
			}
		}
	}
}

func drawFloorGrid(c *Canvas, pm planMap) {
	for x := math.Ceil(pm.Min.X); x <= pm.Max.X; x += 1 {
		col := rgba("#5f7e85", 14)
		w := 1.0
		if int(math.Round(x))%5 == 0 {
			col = rgba("#6c8c92", 26)
			w = 1.2
		}
		p0 := pm.ToScreen(Vec2{x, pm.Min.Y})
		p1 := pm.ToScreen(Vec2{x, pm.Max.Y})
		c.Line(p0.X, p0.Y, p1.X, p1.Y, w, col)
	}
	for y := math.Ceil(pm.Min.Y); y <= pm.Max.Y; y += 1 {
		col := rgba("#5f7e85", 14)
		if int(math.Round(y))%5 == 0 {
			col = rgba("#6c8c92", 26)
		}
		p0 := pm.ToScreen(Vec2{pm.Min.X, y})
		p1 := pm.ToScreen(Vec2{pm.Max.X, y})
		c.Line(p0.X, p0.Y, p1.X, p1.Y, 1, col)
	}
}

func drawWalls(c *Canvas, pm planMap, scene Scene) {
	for _, wall := range scene.Walls {
		a := pm.ToScreen(wall.A)
		b := pm.ToScreen(wall.B)
		width := math.Max(4, wall.Thickness*pm.Scale)
		c.Line(a.X, a.Y, b.X, b.Y, width+3, rgb("#061114"))
		c.Line(a.X, a.Y, b.X, b.Y, width, colWall)
		c.Line(a.X, a.Y, b.X, b.Y, 1.4, colWallEdge)
		if wall.Label != "" && wall.Label != "south wall" && wall.Label != "east wall" &&
			wall.Label != "north wall" && wall.Label != "west wall" {
			mid := a.Add(b).Scale(0.5)
			label := fmt.Sprintf("%s / %.1fM", stringsToUpper(wall.Label), wall.Height)
			tw := float64(TextWidth(label, 1) + 12)
			lx := mid.X + 11
			ly := mid.Y - 9
			c.RoundedRect(lx, ly, tw, 18, 5, rgba("#071316", 220))
			c.Text(lx+6, ly+6, label, 1, colMuted)
		}
	}
}

func stringsToUpper(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r >= 'a' && r <= 'z' {
			out[i] = r - 32
		}
	}
	return string(out)
}

func drawPlanTicks(c *Canvas, pm planMap) {
	baseY := pm.Y0 + pm.H() + 9
	for x := 0; x <= 14; x += 2 {
		p := pm.ToScreen(Vec2{float64(x), pm.Min.Y})
		c.FillRect(p.X-0.5, baseY-4, 1, 4, withAlpha(colFaint, 150))
		label := fmt.Sprintf("%d", x)
		c.Text(p.X-float64(TextWidth(label, 1))/2, baseY+2, label, 1, colFaint)
	}
	for y := 2; y <= 8; y += 2 {
		p := pm.ToScreen(Vec2{pm.Min.X, float64(y)})
		c.FillRect(pm.X0-4, p.Y-0.5, 4, 1, withAlpha(colFaint, 150))
		label := fmt.Sprintf("%d", y)
		c.TextRight(pm.X0-8, p.Y-3, label, 1, colFaint)
	}
	c.Text(pm.X0, baseY+2, "M", 1, colFaint)
	drawNorth(c, pm.X0+pm.W()-33, pm.Y0+40)
	drawScaleBar(c, pm.X0+18, pm.Y0+pm.H()+24, 2*pm.Scale)
}

func drawNorth(c *Canvas, x, y float64) {
	c.Line(x, y+18, x, y, 1.4, colMuted)
	c.FillPolygon([]Vec2{{x, y - 2}, {x - 5, y + 9}, {x, y + 6}, {x + 5, y + 9}}, colMuted)
	c.TextRight(x-8, y+13, "N", 1, colFaint)
}

func drawScaleBar(c *Canvas, x, y, length float64) {
	c.Line(x, y, x+length, y, 2, colMuted)
	c.Line(x, y-4, x, y+5, 1, colMuted)
	c.Line(x+length, y-4, x+length, y+5, 1, colMuted)
	c.Text(x+length+8, y-3, "2 M", 1, colFaint)
}
