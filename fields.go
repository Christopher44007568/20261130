package main

import "math"

type FieldGrid struct {
	W, H    int
	U0, V0  float64
	DU, DV  float64
	WrapU   bool
	Samples []Surface
}

func newFieldGrid(w, h int, u0, v0, u1, v1 float64, wrap bool, solver *SurfaceSolver) *FieldGrid {
	g := &FieldGrid{
		W: w, H: h, U0: u0, V0: v0,
		DU: (u1 - u0) / float64(w), DV: (v1 - v0) / float64(h),
		WrapU: wrap, Samples: make([]Surface, w*h),
	}
	for y := 0; y < h; y++ {
		v := v0 + (float64(y)+0.5)*g.DV
		for x := 0; x < w; x++ {
			u := u0 + (float64(x)+0.5)*g.DU
			if wrap {
				u = wrap01(u)
			}
			g.Samples[y*w+x] = solver.Sample(u, v)
		}
	}
	return g
}

func (g *FieldGrid) At(x, y int) Surface {
	if x < 0 {
		if g.WrapU {
			x = positiveMod(x, g.W)
		} else {
			x = 0
		}
	}
	if x >= g.W {
		if g.WrapU {
			x = positiveMod(x, g.W)
		} else {
			x = g.W - 1
		}
	}
	if y < 0 {
		y = 0
	}
	if y >= g.H {
		y = g.H - 1
	}
	return g.Samples[y*g.W+x]
}

func (g *FieldGrid) Sample(u, v float64) Surface {
	fx := (u - g.U0) / g.DU
	fy := (v - g.V0) / g.DV
	if g.WrapU {
		fx = math.Mod(fx, float64(g.W))
		if fx < 0 {
			fx += float64(g.W)
		}
	} else {
		fx = math.Max(0, math.Min(float64(g.W)-1.001, fx))
	}
	fy = math.Max(0, math.Min(float64(g.H)-1.001, fy))
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	x1, y1 := x0+1, y0+1
	if g.WrapU {
		x0, x1 = positiveMod(x0, g.W), positiveMod(x1, g.W)
	} else {
		x0, x1 = minInt(x0, g.W-1), minInt(x1, g.W-1)
	}
	y0, y1 = minInt(y0, g.H-1), minInt(y1, g.H-1)
	a, b := g.Samples[y0*g.W+x0], g.Samples[y0*g.W+x1]
	c, d := g.Samples[y1*g.W+x0], g.Samples[y1*g.W+x1]
	blend := func(a, b, c, d float64) float64 {
		return lerp(lerp(a, b, tx), lerp(c, d, tx), ty)
	}
	return Surface{
		Height:    blend(a.Height, b.Height, c.Height, d.Height),
		Wet:       blend(a.Wet, b.Wet, c.Wet, d.Wet),
		Patina:    blend(a.Patina, b.Patina, c.Patina, d.Patina),
		Groove:    blend(a.Groove, b.Groove, c.Groove, d.Groove),
		GrooveRim: blend(a.GrooveRim, b.GrooveRim, c.GrooveRim, d.GrooveRim),
		Crack:     blend(a.Crack, b.Crack, c.Crack, d.Crack),
		CrackCore: blend(a.CrackCore, b.CrackCore, c.CrackCore, d.CrackCore),
		Gap:       blend(a.Gap, b.Gap, c.Gap, d.Gap),
		Band:      blend(a.Band, b.Band, c.Band, d.Band),
		Meander:   blend(a.Meander, b.Meander, c.Meander, d.Meander),
		Grain:     blend(a.Grain, b.Grain, c.Grain, d.Grain),
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (g *FieldGrid) NormalXY(x, y int, relief float64) vec3 {
	dx := g.At(x+1, y).Height - g.At(x-1, y).Height
	dy := g.At(x, y+1).Height - g.At(x, y-1).Height
	n := vec3{-dx * relief, dy * relief, 1}
	return n.normalized()
}

func (g *FieldGrid) NormalUV(u, v float64, relief float64) vec3 {
	step := math.Min(g.DU, g.DV) * 1.25
	dx := g.Sample(u+step, v).Height - g.Sample(u-step, v).Height
	dy := g.Sample(u, v+step).Height - g.Sample(u, v-step).Height
	n := vec3{-dx * relief, dy * relief, 1}
	return n.normalized()
}
