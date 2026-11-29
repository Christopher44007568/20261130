package main

import (
	"image"
	"image/color"
)

const (
	mapW, mapH = 1000, 640
)

var (
	colMapBg     = RGBA(236, 232, 218)
	colMapBlue   = RGBA(28, 60, 126)
	colMapRed    = RGBA(150, 40, 34)
	colBadge     = RGBA(30, 44, 92)
	colBadgeText = RGBA(240, 236, 222)
	colMapInk    = RGBA(52, 44, 38)
)

var layerNames = [4]string{"VARNISH", "UPPER PIGMENT", "LOWER PIGMENT", "SILK SUPPORT"}
var layerLegend = [4]color.Color{
	RGBA(212, 178, 112),
	RGBA(178, 84, 58),
	RGBA(112, 82, 58),
	RGBA(196, 184, 150),
}

type mapSection struct {
	x0, y0, w, h int
	bounds       [5]int
	scale        float64
}

func buildMapSection() mapSection {
	x0, y0, w, h := 412, 168, 458, 290
	scale := float64(h) / thkTotal
	bounds := [5]int{}
	depths := [5]float64{0, thkVarnish, thkVarnish + thkUpper, thkVarnish + thkUpper + thkLower, thkTotal}
	for i, d := range depths {
		bounds[i] = y0 + int(d*scale+0.5)
	}
	return mapSection{x0: x0, y0: y0, w: w, h: h, bounds: bounds, scale: scale}
}

func renderLayerMap(surfacePath, outPath string) error {
	src, err := loadPNG(surfacePath)
	if err != nil {
		return err
	}
	c := NewCanvas(mapW, mapH, colMapBg)
	r := newRNG(31337)
	m := buildMapSection()

	c.CenteredText(mapW/2, 20, 4, "LAYER NUMBER MAP - MAGNIFIED SECTION", colMapInk)
	c.CenteredText(mapW/2, 60, 2, "NUMBERS 1-4 = VARNISH / UPPER PIGMENT / LOWER PIGMENT / SUPPORT", colSubtitle)

	drawMiniSurface(c, src)
	drawCallout(c, m)
	drawMagnifiedBands(c, r, m)
	drawMapCracks(c, r, m)
	drawDepthRuler(c, m)
	drawBadges(c, m)
	drawLegend(c)

	return c.Save(outPath)
}

func drawMiniSurface(c *Canvas, src image.Image) {
	const (
		mx, my, mw, mh = 42, 128, 308, 222
	)
	c.Text(mx, my-26, 3, "FULL PAINTING (SURFACE)", colMapInk)
	c.FillRect(mx-4, my-4, mw+8, mh+8, RGBA(250, 247, 238))
	c.FrameRect(mx-4, my-4, mw+8, mh+8, 2, colMapInk)

	b := src.Bounds()
	sx := float64(b.Dx()) / float64(mw)
	sy := float64(b.Dy()) / float64(mh)
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			c.Set(mx+x, my+y, src.At(b.Min.X+int(float64(x)*sx), b.Min.Y+int(float64(y)*sy)))
		}
	}
	// Sampling window on the miniature, matching the cut line position.
	cutRatio := float64(sectionCutY) / float64(surfH)
	cutTop := my + int(cutRatio*float64(mh))
	half := 10
	c.FrameRect(mx+10, cutTop-half, mw-20, half*2, 2, colMapBlue)
	c.Text(mx, my+mh+12, 2, "BLUE BOX = MAGNIFIED CUT", colMapBlue)
}

func drawCallout(c *Canvas, m mapSection) {
	// Connector from the mini sampling window to the magnified block.
	c.ThickLine(350, 300, m.x0, m.y0+30, 3, colMapBlue)
	c.ThickLine(350, 332, m.x0, m.y0+78, 3, colMapBlue)
	c.Text(m.x0, 128, 2, "MAGNIFIED CROSS-SECTION (1.5 UM / PX)", colMapBlue)
}

func drawMagnifiedBands(c *Canvas, r *rng, m mapSection) {
	for layer := 0; layer < 4; layer++ {
		y0, y1 := m.bounds[layer], m.bounds[layer+1]
		base := layerLegend[layer]
		for y := y0; y < y1; y++ {
			for x := m.x0; x < m.x0+m.w; x++ {
				noise := r.rangeF(-0.09, 0.09)
				if layer == LayerSupport && x%6 == 0 {
					noise -= 0.08
				}
				c.Set(x, y, Shade(base, 1+noise))
			}
		}
		// Interface highlight at the top edge of every band.
		for x := m.x0; x < m.x0+m.w; x++ {
			c.Set(x, y0, colHighlight)
			c.Set(x, y0+1, Shade(colHighlight, 0.85))
		}
		c.Text(m.x0+10, y0+5, 2, layerNames[layer], RGBA(40, 32, 26))
	}
	c.FrameRect(m.x0, m.y0, m.w, m.h, 2, colMapInk)

	// Warning strip exactly on the upper-pigment / lower-pigment boundary,
	// i.e. well above the support.
	upperTop := m.bounds[LayerUpper]
	upperBottom := m.bounds[LayerLower]
	msg := "CRACKS STOP HERE - NO PIGMENT ENTERS SUPPORT"
	c.TextRight(m.x0+m.w-8, upperBottom-12, 1, msg, colMapRed)
	_ = upperTop
}

func drawMapCracks(c *Canvas, r *rng, m mapSection) {
	for _, sc := range sectionCracks {
		x := m.x0 + int(sc.xFrac*float64(m.w))
		yStart := m.y0
		yEnd := m.y0 + int(sc.depthUM*m.scale)
		pts := []Point{{X: x, Y: yStart - 2}}
		drift := 0.0
		for i := 1; i <= 8; i++ {
			drift = drift*0.7 + r.rangeF(-2.4, 2.4)
			pts = append(pts, Point{
				X: x + int(drift),
				Y: yStart + (yEnd-yStart)*i/8,
			})
		}
		c.Polyline(pts, sc.widthPx, colFissure)
		end := pts[len(pts)-1]
		if sc.termLabel {
			c.Ring(end.X, end.Y, 8, 2, colMapRed)
			if sc.id == "C1" {
				c.TextRight(end.X-12, end.Y-4, 2, sc.id, colMapRed)
			} else {
				c.Text(end.X+12, end.Y-4, 2, sc.id, colMapRed)
			}
		}
	}
}

func drawDepthRuler(c *Canvas, m mapSection) {
	rx := m.x0 - 30
	c.ThickLine(rx, m.y0, rx, m.y0+m.h, 2, colMapInk)
	depths := []float64{0, thkVarnish, thkVarnish + thkUpper, thkVarnish + thkUpper + thkLower, thkTotal}
	for _, d := range depths {
		y := m.y0 + int(d*m.scale+0.5)
		c.ThickLine(rx-6, y, rx+6, y, 2, colMapInk)
		label := depthLabel(d)
		c.TextRight(rx-10, y-3, 1, label, colMapInk)
	}
}

func depthLabel(d float64) string {
	switch d {
	case 0:
		return "0 UM"
	case thkVarnish:
		return "30 UM"
	case thkVarnish + thkUpper:
		return "55 UM"
	case thkVarnish + thkUpper + thkLower:
		return "115 UM"
	default:
		return "190 UM"
	}
}

func drawBadges(c *Canvas, m mapSection) {
	bx := m.x0 + m.w + 22
	for layer := 0; layer < 4; layer++ {
		y0, y1 := m.bounds[layer], m.bounds[layer+1]
		cy := (y0 + y1) / 2
		// Leader line from band to badge.
		c.ThickLine(m.x0+m.w, cy, bx, cy, 2, colMapBlue)
		c.FillRect(bx, cy-13, 28, 26, colBadge)
		c.CenteredText(bx+14, cy-8, 3, string(rune('1'+layer)), colBadgeText)
	}
}

func drawLegend(c *Canvas) {
	y := 588
	x := 42
	for layer := 0; layer < 4; layer++ {
		c.FillRect(x, y, 26, 26, layerLegend[layer])
		c.FrameRect(x, y, 26, 26, 1, colMapInk)
		label := string(rune('1'+layer)) + " " + layerNames[layer]
		c.Text(x+34, y+7, 2, label, colMapInk)
		x += 34 + TextWidth(label, 2) + 22
	}
}

func loadPNG(path string) (image.Image, error) {
	f, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decodePNG(f)
}
