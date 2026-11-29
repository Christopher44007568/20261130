package main

import (
	"math"
)

// Palette for the aged silk landscape.
var (
	colPaper     = RGBA(236, 232, 218)
	colSilkBase  = RGBA(214, 201, 165)
	colSilkDark  = RGBA(188, 172, 132)
	colWood      = RGBA(92, 62, 38)
	colWoodDark  = RGBA(66, 42, 26)
	colWoodLight = RGBA(122, 88, 56)
	colInk       = RGBA(38, 30, 26)
	colInkSoft   = RGBA(72, 62, 52)
	colMistFar   = RGBA(178, 176, 158)
	colMistMid   = RGBA(143, 150, 132)
	colMistNear  = RGBA(112, 124, 108)
	colWater     = RGBA(150, 158, 142)
	colCut       = RGBA(28, 60, 126)
	colVarnish   = RGBA(240, 226, 178)
	colSeal      = RGBA(166, 48, 38)
	colTitle     = RGBA(48, 42, 38)
	colSubtitle  = RGBA(112, 104, 92)
)

func renderSurface(path string) error {
	c := NewCanvas(surfW, surfH, colPaper)
	r := newRNG(424242)

	c.CenteredText(surfW/2, 18, 4, "ANCIENT SILK PAINTING - SURFACE VIEW", colTitle)
	c.CenteredText(surfW/2, 58, 2, "LAYERED VARNISH / PIGMENT / SUPPORT - DASHED LINE = SECTION CUT", colSubtitle)

	// Wooden mounting frame around the silk.
	drawFrame(c, r)

	// Aged silk support weave.
	drawSilkWeave(c, r)

	// Landscape pigment washes painted on the silk.
	drawLandscape(c, r)

	// Translucent varnish film with age mottling.
	drawVarnishFilm(c, r)

	cracks := buildMajorCracks()
	fines := buildFineCracks()
	drawFineCracks(c, fines)
	drawMajorCracks(c, cracks)

	drawCutLine(c, cracks)
	drawSeal(c)

	return c.Save(path)
}

func drawFrame(c *Canvas, r *rng) {
	t := 22
	c.FillRect(paintX-t, paintY-t, paintW+2*t, paintH+2*t, colWood)
	for x := paintX - t; x < paintX-t+paintW+2*t; x++ {
		f := 0.85 + 0.3*r.float()
		c.FillRect(x, paintY-t, 1, t, Shade(colWoodLight, f))
		c.FillRect(x, paintY+paintH, 1, t, Shade(colWood, f))
	}
	for y := paintY - t; y < paintY+paintH+t; y++ {
		f := 0.8 + 0.35*r.float()
		c.FillRect(paintX-t, y, t, 1, Shade(colWoodDark, f))
		c.FillRect(paintX+paintW, y, t, 1, Shade(colWood, f))
	}
	c.FrameRect(paintX-t, paintY-t, paintW+2*t, paintH+2*t, 2, colWoodDark)
	c.FrameRect(paintX-4, paintY-4, paintW+8, paintH+8, 1, Shade(colWoodDark, 1.25))
}

func drawSilkWeave(c *Canvas, r *rng) {
	c.FillRect(paintX, paintY, paintW, paintH, colSilkBase)
	for y := paintY; y < paintY+paintH; y++ {
		for x := paintX; x < paintX+paintW; x++ {
			weave := 0
			if (x-paintX)%4 == 0 {
				weave += 8
			}
			if (y-paintY)%4 == 0 {
				weave -= 8
			}
			if (x+y)%9 == 0 {
				weave += int(r.rangeF(-6, 6))
			}
			base := colSilkBase
			c.Set(x, y, Shade(base, 1+float64(weave)/255))
		}
	}
	// Soft age staining that grows toward each corner, avoiding hard bands.
	radius := 170.0
	for y := paintY; y < paintY+paintH; y++ {
		for x := paintX; x < paintX+paintW; x++ {
			dx := minInt(x-paintX, paintX+paintW-1-x)
			dy := minInt(y-paintY, paintY+paintH-1-y)
			dist := mathHypot(dx, dy)
			if dist < radius {
				t := 1 - dist/radius
				t = t * t * 0.35
				c.Set(x, y, Blend(c.Img.RGBAAt(x, y), colSilkDark, t))
			}
		}
	}
}

func drawLandscape(c *Canvas, r *rng) {
	// Distant mist ridge.
	far := ridge(paintX, paintY+180, paintW, 120, r, 0.55)
	c.FilledPolygon(far, colMistFar)
	// Mid ridge.
	mid := ridge(paintX, paintY+250, paintW, 150, r, 0.7)
	c.FilledPolygon(mid, colMistMid)
	// Near ridge with pavilion level.
	near := ridge(paintX, paintY+330, paintW, 170, r, 0.9)
	c.FilledPolygon(near, colMistNear)

	// Water band in the foreground.
	waterTop := paintY + 400
	c.FillRect(paintX, waterTop, paintW, paintY+paintH-waterTop, colWater)
	for i := 0; i < 60; i++ {
		y := waterTop + 12 + r.intN(paintH-420)
		x := paintX + r.intN(paintW-120)
		w := 40 + r.intN(90)
		c.ThickLine(x, y, x+w, y+r.intN(3)-1, 1, Shade(colWater, 0.82))
	}

	drawPavilion(c, paintX+470, paintY+338)
	drawPine(c, paintX+140, paintY+392, 1.0)
	drawPine(c, paintX+790, paintY+388, 0.92)

	// Soft contour strokes along the ridges.
	for _, p := range near {
		c.Set(p.X, p.Y, colInkSoft)
	}
}

func ridge(x0, baseY, w, amp int, r *rng, jag float64) []Point {
	pts := []Point{{X: x0, Y: baseY + amp}}
	steps := 12
	for i := 0; i <= steps; i++ {
		x := x0 + w*i/steps
		y := baseY - int(float64(amp)*jag*(0.35+0.65*r.float()))
		pts = append(pts, Point{X: x, Y: y})
	}
	pts = append(pts, Point{X: x0 + w, Y: baseY + amp}, Point{X: x0, Y: baseY + amp})
	return pts
}

func drawPavilion(c *Canvas, x, y int) {
	roof := []Point{{X: x - 46, Y: y}, {X: x, Y: y - 26}, {X: x + 46, Y: y}}
	c.FilledPolygon(roof, colInk)
	c.ThickLine(x-52, y, x+52, y, 3, colInk)
	c.FillRect(x-34, y, 68, 8, colInk)
	c.ThickLine(x-26, y+8, x-26, y+52, 3, colInk)
	c.ThickLine(x+26, y+8, x+26, y+52, 3, colInk)
	c.ThickLine(x-34, y+52, x+34, y+52, 3, colInk)
}

func drawPine(c *Canvas, x, y int, scale float64) {
	top := y - int(120*scale)
	c.ThickLine(x, top, x, y+8, 3, colInk)
	for b := 0; b < 7; b++ {
		by := top + 14 + b*int(14*scale)
		span := int(float64(52-b*5) * scale)
		c.ThickLine(x, by, x-span, by+10, 2, colInk)
		c.ThickLine(x, by, x+span, by+10, 2, colInk)
	}
}

func drawVarnishFilm(c *Canvas, r *rng) {
	// Sparse warm mottling communicates the continuous varnish layer without
	// hiding the pigment beneath.
	for i := 0; i < 2600; i++ {
		x := paintX + r.intN(paintW)
		y := paintY + r.intN(paintH)
		if r.float() < 0.5 {
			c.Set(x, y, Blend(c.Img.RGBAAt(x, y), colVarnish, 0.10))
		}
	}
	// Glossy specular band along the top edge of the film.
	for i := 0; i < 3; i++ {
		c.Line(paintX, paintY+i, paintX+paintW, paintY+i, Shade(colVarnish, 1.05))
	}
}

func drawFineCracks(c *Canvas, fines []fineCrack) {
	for _, f := range fines {
		x, y := f.x, f.y
		for s := 0; s < f.segments; s++ {
			nx := x + int(float64(f.length/f.segments)*cosApprox(f.angle))
			ny := y + int(float64(f.length/f.segments)*sinApprox(f.angle))
			nx = maxInt(paintX+4, minInt(paintX+paintW-4, nx))
			ny = maxInt(paintY+4, minInt(paintY+paintH-4, ny))
			c.ThickLine(x, y, nx, ny, 1, colInkSoft)
			x, y = nx, ny
		}
	}
}

func drawMajorCracks(c *Canvas, cracks []Crack) {
	for _, ck := range cracks {
		// Dark fissure with a thin lighter shoulder for a fractured edge.
		c.Polyline(ck.Jagged, ck.WidthPx+2, RGBA(96, 82, 66))
		c.Polyline(ck.Jagged, ck.WidthPx, colInk)
		// Small branch fissures.
		r := newRNG(uint64(ck.SurfaceX)*7 + 11)
		for b := 0; b < 3; b++ {
			idx := 6 + r.intN(len(ck.Jagged)-12)
			p := ck.Jagged[idx]
			dir := -1
			if b%2 == 0 {
				dir = 1
			}
			ex := p.X + dir*(18+r.intN(20))
			ey := p.Y + 8 + r.intN(16)
			c.ThickLine(p.X, p.Y, ex, ey, 1, colInkSoft)
		}
	}
}

func drawCutLine(c *Canvas, cracks []Crack) {
	// Sampling window rectangle.
	c.FrameRect(paintX+30, sectionCutY-sampleHalf, paintW-60, sampleHalf*2, 1, colCut)
	c.DashedLine(paintX, sectionCutY, paintX+paintW, sectionCutY, 14, 9, 2, colCut)
	c.Text(paintX+36, sectionCutY-34, 2, "SECTION CUT Y=470  (SAMPLING WINDOW)", colCut)

	inter := crackIntersections(cracks)
	for i, p := range inter {
		c.Ring(p.X, p.Y, 10, 2, colCut)
		c.CenteredText(p.X, p.Y+16, 2, cracks[i].ID, colCut)
	}
}

func drawSeal(c *Canvas) {
	x, y := paintX+paintW-70, paintY+paintH-64
	c.FillRect(x, y, 46, 46, colSeal)
	c.FrameRect(x, y, 46, 46, 2, RGBA(120, 30, 24))
	c.CenteredText(x+23, y+8, 2, "SHEN", RGBA(238, 226, 200))
	c.CenteredText(x+23, y+26, 2, "PIN", RGBA(238, 226, 200))
}

func cosApprox(a float64) float64 { return sinApprox(a + 3.14159265/2) }

func mathHypot(x, y int) float64 {
	return math.Hypot(float64(x), float64(y))
}

func sinApprox(a float64) float64 {
	// Small local sine via Taylor series; angles here stay near-horizontal.
	for a > 3.14159265 {
		a -= 2 * 3.14159265
	}
	for a < -3.14159265 {
		a += 2 * 3.14159265
	}
	return a - a*a*a/6 + a*a*a*a*a/120
}
