package main

import "image/color"

const (
	microW = 1000
	microH = 600
)

var (
	colField     = RGBA(18, 16, 14)
	colHighlight = RGBA(238, 226, 190)
	colFissure   = RGBA(26, 18, 14)
	colFissureHi = RGBA(120, 88, 60)
	colMicroText = RGBA(226, 218, 200)
)

// Micrograph layer colors (warmer dark-field appearance).
var microLayers = [4]color.Color{
	RGBA(212, 178, 112), // varnish
	RGBA(178, 84, 58),   // upper pigment
	RGBA(112, 82, 58),   // lower pigment
	RGBA(196, 184, 150), // silk support
}

type sectionGeom struct {
	cx, cy, radius int
	topY           float64
	scale          float64 // px per micrometre
	left, right    int
}

func buildSectionGeom() sectionGeom {
	radius := 252
	topY := 158.0
	// Leave a little margin inside the circular aperture.
	scale := (2 * float64(radius) * 0.82) / thkTotal
	return sectionGeom{
		cx:     microW / 2,
		cy:     320,
		radius: radius,
		topY:   topY + 8,
		scale:  scale,
		left:   microW/2 - radius + 18,
		right:  microW/2 + radius - 18,
	}
}

// depthY converts a physical depth (um from the surface) to a pixel row.
func (g sectionGeom) depthY(depthUM float64) int {
	return int(g.topY + depthUM*g.scale)
}

func (g sectionGeom) inside(x, y int) bool {
	dx := float64(x - g.cx)
	dy := float64(y - g.cy)
	return dx*dx+dy*dy <= float64(g.radius*g.radius)
}

func renderMicrograph(path string) error {
	c := NewCanvas(microW, microH, colField)
	r := newRNG(909090)
	g := buildSectionGeom()

	c.CenteredText(microW/2, 22, 4, "CROSS-SECTION MICROGRAPH", colMicroText)
	c.CenteredText(microW/2, 60, 2, "DARK-FIELD VIEW - CRACKS C1..C4 TERMINATE ABOVE THE SUPPORT", RGBA(168, 160, 144))

	drawSectionBands(c, r, g)
	drawInterfaceHighlights(c, g)
	drawSectionCracks(c, r, g)
	drawAperture(c, g)
	drawScaleBar(c, g)

	return c.Save(path)
}

func drawSectionBands(c *Canvas, r *rng, g sectionGeom) {
	bounds := []int{
		g.depthY(0),
		g.depthY(thkVarnish),
		g.depthY(thkVarnish + thkUpper),
		g.depthY(thkVarnish + thkUpper + thkLower),
		g.depthY(thkTotal),
	}
	for layer := 0; layer < 4; layer++ {
		base := microLayers[layer]
		y0, y1 := bounds[layer], bounds[layer+1]
		for y := y0; y < y1; y++ {
			for x := g.left; x <= g.right; x++ {
				if !g.inside(x, y) {
					continue
				}
				noise := r.rangeF(-0.14, 0.14)
				// Horizontal lamination streaks typical of polished sections.
				if y%3 == 0 {
					noise += 0.05
				}
				if layer == LayerSupport && (x%7 == 0) {
					noise -= 0.10 // silk fiber lines
				}
				if layer == LayerUpper && r.float() < 0.015 {
					c.Set(x, y, Shade(base, 0.7))
					continue
				}
				c.Set(x, y, Shade(base, 1+noise))
			}
		}
		// Embedded pigment grains.
		grains := 60
		if layer == LayerVarnish {
			grains = 26
		}
		for i := 0; i < grains; i++ {
			gx := g.left + r.intN(g.right-g.left)
			gy := y0 + r.intN(y1-y0)
			gr := 1 + r.intN(3)
			if g.inside(gx, gy) {
				c.FillCircle(gx, gy, gr, Shade(base, 0.72+r.float()*0.2))
			}
		}
	}
}

func drawInterfaceHighlights(c *Canvas, g sectionGeom) {
	interfaces := []float64{0, thkVarnish, thkVarnish + thkUpper, thkVarnish + thkUpper + thkLower}
	for i, depth := range interfaces {
		y := g.depthY(depth)
		width := 2
		if i == 0 {
			width = 3 // exposed top surface gets the strongest glint
		}
		for x := g.left; x <= g.right; x++ {
			if g.inside(x, y) {
				for k := 0; k < width; k++ {
					c.Set(x, y+k, colHighlight)
				}
			}
		}
	}
	// Bottom boundary glint.
	yBot := g.depthY(thkTotal)
	for x := g.left; x <= g.right; x++ {
		if g.inside(x, yBot) {
			c.Set(x, yBot, colHighlight)
		}
	}
}

func drawSectionCracks(c *Canvas, r *rng, g sectionGeom) {
	width := g.right - g.left
	for _, sc := range sectionCracks {
		x0 := g.left + int(sc.xFrac*float64(width))
		yEnd := g.depthY(sc.depthUM)
		yStart := g.depthY(0)
		pts := []Point{{X: x0, Y: yStart - 2}}
		steps := 10
		drift := 0.0
		for i := 1; i <= steps; i++ {
			drift = drift*0.7 + r.rangeF(-3, 3)
			y := yStart + (yEnd-yStart)*i/steps
			pts = append(pts, Point{X: x0 + int(drift), Y: y})
		}
		c.Polyline(pts, sc.widthPx+2, colFissureHi)
		c.Polyline(pts, sc.widthPx, colFissure)
		// Termination ring marker, always above the support boundary.
		end := pts[len(pts)-1]
		c.Ring(end.X, end.Y, 7, 2, colHighlight)
		c.CenteredText(end.X, end.Y+11, 2, sc.id, colHighlight)
	}
}

func drawAperture(c *Canvas, g sectionGeom) {
	// Darken everything outside the circular field, then stroke the rim.
	for y := 0; y < microH; y++ {
		for x := 0; x < microW; x++ {
			dx := float64(x - g.cx)
			dy := float64(y - g.cy)
			if dx*dx+dy*dy > float64((g.radius-1)*(g.radius-1)) {
				c.Set(x, y, colField)
			}
		}
	}
	c.Ring(g.cx, g.cy, g.radius, 2, RGBA(110, 100, 82))
}

func drawScaleBar(c *Canvas, g sectionGeom) {
	barUM := 50.0
	barPx := int(barUM * g.scale)
	x0 := 846
	y0 := 526
	c.ThickLine(x0, y0, x0+barPx, y0, 3, colMicroText)
	c.ThickLine(x0, y0-7, x0, y0+7, 3, colMicroText)
	c.ThickLine(x0+barPx, y0-7, x0+barPx, y0+7, 3, colMicroText)
	c.CenteredText(x0+barPx/2, y0+12, 2, "50 UM", colMicroText)
}
