package main

import (
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func writePNG(path string, c *Canvas) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, c.Img); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

func maxLum(patches []Patch) float64 {
	m := 0.0
	for _, p := range patches {
		if p.Kind != KindWindow && p.Lum > m {
			m = p.Lum
		}
	}
	return m
}

// renderSection draws the shaft section; heat mode uses the false-color ramp.
func renderSection(sc *Scene, patches []Patch, heatMode bool) *Canvas {
	lmax := maxLum(patches)
	c := NewCanvas(sc.Width+0.9, sc.Height, 100, 0.35)
	c.Fill(color.RGBA{12, 12, 16, 255})
	shade := func(lum float64) color.RGBA {
		if heatMode {
			return heat(tone(lum, lmax, 3))
		}
		return gray(lum, lmax)
	}
	body := color.RGBA{58, 58, 66, 255}
	if heatMode {
		body = color.RGBA{30, 30, 40, 255}
	}
	for _, f := range sc.Fills {
		c.Poly(f, body)
	}
	for _, p := range patches {
		col := shade(p.Lum)
		if p.Kind == KindWindow {
			col = color.RGBA{255, 250, 220, 255}
		}
		c.Line(p.A, p.B, 0.15, col)
	}
	if !heatMode {
		// structural outline so dark walls/steps keep their contour
		edge := color.RGBA{52, 52, 62, 255}
		for _, s := range sc.Segs {
			if s.Kind == KindWindow {
				continue
			}
			c.Line(s.A, s.B, 0.022, edge)
		}
	}
	for _, r := range sc.Rails {
		c.Rail(r)
	}
	if heatMode {
		drawLegend(c, patches, lmax)
	}
	return c
}

func drawLegend(c *Canvas, patches []Patch, lmax float64) {
	x0 := shaftW + 0.15
	z0, z1 := 0.6, 3.4
	steps := 120
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps-1)
		z := z0 + t*(z1-z0)
		c.Line(Vec2{x0, z}, Vec2{x0 + 0.14, z}, 0.03, heat(t))
	}
	// decade ticks matching the tone() mapping
	for k := 0; k <= 3; k++ {
		z := z1 - float64(k)/3*(z1-z0)
		lum := lmax * math.Pow(10, -float64(k))
		px, py := c.px(Vec2{x0 + 0.24, z})
		c.text(px, py-4, 2, fmt.Sprintf("%.4f", lum), color.RGBA{230, 230, 230, 255})
		c.Line(Vec2{x0 - 0.08, z}, Vec2{x0 - 0.03, z}, 0.015, color.RGBA{220, 220, 220, 255})
	}
	px, py := c.px(Vec2{x0, z1 + 0.45})
	c.text(px, py, 2, "LUM REL", color.RGBA{200, 200, 200, 255})
}

// renderFloor draws the plan view with a sampled floor-luminance field.
func renderFloor() *Canvas {
	segs, w, h := buildPlan()
	patches := buildPatches(segs, 0.1)
	F := formMatrix(patches, segs)
	solve(patches, F, 60)

	scale := 150.0
	c := NewCanvas(w, h, scale, 0.3)
	up := Vec2{0, 1}
	rhoFloor := 0.35
	lmax := 0.0
	lmin := math.Inf(1)
	gx := int(w*scale) + 1
	gy := int(h*scale) + 1
	grid := make([]float64, gx*gy)
	for iy := 0; iy < gy; iy++ {
		for ix := 0; ix < gx; ix++ {
			p := Vec2{float64(ix) / scale, float64(iy) / scale}
			e := rhoFloor * irradiance(p, up, patches, segs)
			grid[iy*gx+ix] = e
			if e > lmax {
				lmax = e
			}
			if e < lmin {
				lmin = e
			}
		}
	}
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			wx := c.Org.X + float64(x)/c.Scale
			wy := c.Org.Y + float64(c.H-1-y)/c.Scale
			if wx < 0 || wy < 0 || wx > w || wy > h {
				c.Set(x, y, color.RGBA{12, 12, 16, 255})
				continue
			}
			fx := wx * scale
			fy := wy * scale
			ix := int(fx)
			iy := int(fy)
			tx := fx - float64(ix)
			ty := fy - float64(iy)
			samp := func(ax, ay int) float64 {
				if ax < 0 {
					ax = 0
				}
				if ay < 0 {
					ay = 0
				}
				if ax >= gx {
					ax = gx - 1
				}
				if ay >= gy {
					ay = gy - 1
				}
				return grid[ay*gx+ax]
			}
			e := samp(ix, iy)*(1-tx)*(1-ty) + samp(ix+1, iy)*tx*(1-ty) +
				samp(ix, iy+1)*(1-tx)*ty + samp(ix+1, iy+1)*tx*ty
			// min-max stretch: the plan field is narrow, so normalize to
			// its actual range to keep the gradient legible
			t := (e - lmin) / (lmax - lmin)
			v := uint8(math.Pow(math.Max(0, math.Min(1, t)), 0.7) * 255)
			c.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	drawPlanOverlay(c, segs, w, h)
	return c
}

// drawPlanOverlay draws crisp vector detail over the shaded floor:
// walls, window, stair flights with exact tread spacing, handrails.
func drawPlanOverlay(c *Canvas, segs []Segment, w, h float64) {
	wallCol := color.RGBA{20, 20, 24, 255}
	for _, s := range segs {
		if s.Kind == KindWindow {
			c.Line(s.A, s.B, 0.09, color.RGBA{120, 220, 255, 255})
			continue
		}
		c.Line(s.A, s.B, 0.09, wallCol)
	}
	flight := func(x0, x1, y0, y1 float64, risers int) {
		edge := color.RGBA{40, 40, 48, 255}
		tread := color.RGBA{70, 70, 80, 255}
		c.Line(Vec2{x0, y0}, Vec2{x1, y0}, 0.03, edge)
		c.Line(Vec2{x0, y1}, Vec2{x1, y1}, 0.03, edge)
		c.Line(Vec2{x0, y0}, Vec2{x0, y1}, 0.03, edge)
		c.Line(Vec2{x1, y0}, Vec2{x1, y1}, 0.03, edge)
		for i := 0; i < risers; i++ {
			x := x0 + float64(i)*goingD
			c.Line(Vec2{x, y0}, Vec2{x, y1}, 0.015, tread)
		}
	}
	flight(flightX0, flightX1, 0.25, 1.35, risersPer)    // flight A (lower)
	flight(landX1-flyRun, landX1, 1.45, 2.55, risersPer) // flight B (upper)
	// landing outline
	c.Line(Vec2{flightX1, 0.25}, Vec2{flightX1, 1.35}, 0.02, color.RGBA{50, 50, 58, 255})
	// handrails with guaranteed contrast
	c.Rail([]Vec2{{flightX0, 0.8}, {flightX1, 0.8}})
	c.Rail([]Vec2{{landX1 - flyRun, 2.0}, {landX1, 2.0}})
	// slab edge of the stairwell void at this floor
	edgeX := landX1 - flyRun
	c.Line(Vec2{edgeX, 0.1}, Vec2{edgeX, h - 0.1}, 0.025, color.RGBA{45, 45, 55, 255})
}

// stats prints per-story tread luminance so the dark-band pattern is
// visible numerically as well as graphically.
func stats(patches []Patch) {
	names := map[SegKind]string{
		KindWall: "wall", KindFloor: "floor", KindCeil: "ceil",
		KindTread: "tread", KindRiser: "riser", KindSoffit: "soffit",
	}
	for k := 0; k < stories; k++ {
		z0 := floorH * float64(k)
		fmt.Printf("story %d (z %.0f-%.0f):\n", k, z0, z0+floorH)
		for kind := KindWall; kind <= KindSoffit; kind++ {
			var sum, mn, mx, n float64
			mn = math.Inf(1)
			for _, p := range patches {
				if p.Kind != kind {
					continue
				}
				if p.Mid.Y < z0-0.01 || p.Mid.Y > z0+floorH+0.01 {
					continue
				}
				sum += p.Lum
				n++
				mn = math.Min(mn, p.Lum)
				mx = math.Max(mx, p.Lum)
			}
			if n > 0 {
				fmt.Printf("  %-6s mean %.5f  min %.5f  max %.5f\n", names[kind], sum/n, mn, mx)
			}
		}
	}
}

func main() {
	outDir := "out"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	sc := buildSection()
	patches := buildPatches(sc.Segs, 0.12)
	fmt.Printf("section: %d segments, %d patches\n", len(sc.Segs), len(patches))
	F := formMatrix(patches, sc.Segs)
	solve(patches, F, 80)
	stats(patches)

	writePNG(filepath.Join(outDir, "section.png"), renderSection(sc, patches, false))
	writePNG(filepath.Join(outDir, "heatmap.png"), renderSection(sc, patches, true))
	writePNG(filepath.Join(outDir, "floor.png"), renderFloor())
}
