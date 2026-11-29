package render

import (
	"fmt"
	"image/color"
	"math"

	"rooftop-hydrology/internal/garden"
)

func (s *Sheet) drawSection() {
	c := s.Canvas
	x, y, w, h := 64.0, 1000.0, 1110.0, 128.0
	c.FillRoundRect(x, y, w, h, 4, color.RGBA{R: 247, G: 244, B: 236, A: 255})
	c.StrokeRoundRect(x, y, w, h, 4, 1, rule)
	c.Text("SECTION A–A'", x+16, y+20, 9.5, FontBold, AlignLeft, ink)
	c.Text("剖面", x+100, y+20, 9, FontCJK, AlignLeft, muted)
	c.Text("VERTICAL EXAGGERATION ×12", x+w-16, y+20, 8, FontBold, AlignRight, muted)

	left, right := x+43, x+w-43
	roofY := y + 100
	zScale := 0.12
	toX := func(wx float64) float64 { return left + wx/garden.WorldW*(right-left) }
	toY := func(z float64) float64 { return roofY - z*zScale }

	for px := int(left); px <= int(right); px++ {
		wx := (float64(px) - left) / (right - left) * garden.WorldW
		wx = math.Max(0, math.Min(garden.WorldW, wx))
		z := s.Field.Sample(s.Field.Z, wx, 19.4)
		sy := toY(z)
		surf := s.Layout.SurfaceAt(wx, 19.4)
		col := color.RGBA{R: 177, G: 167, B: 146, A: 255}
		switch surf {
		case garden.SurfaceDrain:
			col = color.RGBA{R: 58, G: 70, B: 71, A: 255}
		case garden.SurfacePlanting:
			col = color.RGBA{R: 74, G: 106, B: 61, A: 255}
		case garden.SurfaceGravel:
			col = color.RGBA{R: 151, G: 145, B: 127, A: 255}
		}
		c.FillRect(float64(px), sy, 1, y+h-11-sy, col)
		c.FillRect(float64(px), sy+7, 1, 4, color.RGBA{R: 137, G: 130, B: 114, A: 255})
		c.FillRect(float64(px), sy+11, 1, y+h-11-(sy+11), withAlpha(color.RGBA{R: 215, G: 209, B: 194, A: 255}, 210))
		if surf == garden.SurfacePlanting {
			c.FillRect(float64(px), sy-3, 1, 3, color.RGBA{R: 72, G: 111, B: 64, A: 255})
		}
	}

	envelope := make([]float64, int(right-left)+2)
	for px := 0; px < len(envelope); px++ {
		wx := (float64(px)+0.5)/(right-left)*garden.WorldW + 0
		for wy := s.Layout.Parapet; wy < garden.WorldH-s.Layout.Parapet; wy += 0.10 {
			d := s.Field.Sample(s.Water, wx, wy)
			if d > envelope[px] {
				envelope[px] = d
			}
		}
	}
	for px := int(left); px <= int(right); px++ {
		wx := (float64(px) - left) / (right - left) * garden.WorldW
		if wx < s.Layout.Parapet || wx > garden.WorldW-s.Layout.Parapet {
			continue
		}
		depth := envelope[int(float64(px)-left)]
		if depth < 2.0 {
			continue
		}
		z := s.Field.Sample(s.Field.Z, wx, 19.4)
		top := toY(z) - depth*zScale
		c.FillRect(float64(px), top, 1, toY(z)-top, withAlpha(water, 160))
	}

	wallW := (right - left) * s.Layout.Parapet / garden.WorldW
	wallTop := roofY - 52
	for _, wx := range []float64{left, right - wallW} {
		c.FillRect(wx, wallTop, wallW, y+h-11-wallTop, color.RGBA{R: 91, G: 98, B: 92, A: 255})
		c.FillRect(wx, wallTop, wallW, 5, color.RGBA{R: 216, G: 207, B: 186, A: 255})
	}
	innerL, innerR := left+wallW, right-wallW
	c.Line(innerL, wallTop+4, innerL, y+h-12, 1.3, withAlpha(card, 210))
	c.Line(innerR, wallTop+4, innerR, y+h-12, 1.3, withAlpha(card, 210))

	for _, bx := range []float64{s.Layout.BranchA.X + s.Layout.BranchA.W/2, s.Layout.BranchB.X + s.Layout.BranchB.W/2} {
		px := toX(bx)
		c.FillRect(px-6, roofY-1, 12, 6, color.RGBA{R: 39, G: 51, B: 53, A: 255})
		for i := 0; i < 4; i++ {
			c.FillRect(px-4+float64(i)*3, roofY-1, 1, 6, color.RGBA{R: 112, G: 132, B: 131, A: 255})
		}
	}

	wallLabelX := toX(8.7)
	c.Text("PARAPET +900", wallLabelX, wallTop-7, 7.8, FontBold, AlignLeft, ink)
	c.Text("女儿墙", wallLabelX, wallTop+18, 8, FontCJK, AlignLeft, muted)
	if s.Result.MaxDepthMM > 2 {
		c.Text(fmt.Sprintf("MAX WATER ENVELOPE  %.0f mm", s.Result.MaxDepthMM), toX(17.0), y+56, 7.8, FontBold, AlignCenter, water)
		c.Text("最大积水包络", toX(17.0), y+68, 8, FontCJK, AlignCenter, muted)
	} else {
		c.Text("NO PONDING  /  DRY SURFACE", toX(17.0), y+56, 7.8, FontBold, AlignCenter, muted)
	}
	c.Text("DRAIN", toX(7.84), roofY+19, 7.5, FontBold, AlignCenter, withAlpha(card, 255))
	c.Text("DRAIN", toX(26.08), roofY+19, 7.5, FontBold, AlignCenter, withAlpha(card, 255))

	c.Text("ROOF SURFACE → DRAIN", toX(17.0), y+29, 8, FontBold, AlignCenter, muted)
	c.Line(toX(10.5), y+34, toX(7.9), roofY-2, 0.9, withAlpha(accent, 130))
	c.Line(toX(23.5), y+34, toX(26.0), roofY-2, 0.9, withAlpha(accent, 130))
	c.FillCircle(innerR-8, wallTop+28, 6, color.RGBA{R: 221, G: 234, B: 211, A: 255})
	c.Line(innerR-11, wallTop+28, innerR-9, wallTop+31, 1.5, green)
	c.Line(innerR-9, wallTop+31, innerR-5, wallTop+25, 1.5, green)
	c.Text("A", left-23, roofY+6, 9, FontBold, AlignCenter, ink)
	c.Text("A'", right+14, roofY+6, 9, FontBold, AlignCenter, ink)
}
