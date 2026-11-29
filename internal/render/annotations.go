package render

import (
	"fmt"
	"image/color"
	"math"

	"rooftop-hydrology/internal/garden"
)

func (s *Sheet) drawPlanAnnotations() {
	c := s.Canvas
	s.drawFlowArrows()
	s.drawChannelArrows()

	for i, o := range s.Layout.Outlets {
		x, y := s.canvasPoint(o.X, o.Y)
		c.FillCircle(x, y, 5.2, withAlpha(card, 235))
		c.StrokeCircle(x, y, 5.2, 1.1, ink)
		labelY := y - 10
		if i == 0 {
			labelY = y - 14
		}
		c.FillRoundRect(x-14, labelY-12, 28, 15, 3, withAlpha(ink, 225))
		c.Text(fmt.Sprintf("D%d", i+1), x, labelY, 9, FontBold, AlignCenter, card)
	}

	s.drawSpotHeight(13.45, 7.55, "+0.060")
	s.drawSpotHeight(2.75, 2.6, "+0.122")
	s.drawSpotHeight(30.8, 15.1, "+0.094")

	x1, y1 := s.canvasPoint(1.1, 19.4)
	x2, y2 := s.canvasPoint(32.9, 19.4)
	c.DashedLine(x1, y1, x2, y2, 8, 6, 1.1, withAlpha(ink, 150))
	c.FillCircle(x1, y1, 8, withAlpha(card, 235))
	c.StrokeCircle(x1, y1, 8, 1.1, ink)
	c.Text("A", x1, y1+3.5, 8.5, FontBold, AlignCenter, ink)
	c.FillCircle(x2, y2, 8, withAlpha(card, 235))
	c.StrokeCircle(x2, y2, 8, 1.1, ink)
	c.Text("A'", x2, y2+3.5, 8.5, FontBold, AlignCenter, ink)
}

func (s *Sheet) drawSpotHeight(x, y float64, text string) {
	c := s.Canvas
	px, py := s.canvasPoint(x, y)
	c.FillCircle(px, py, 2.2, withAlpha(ink, 190))
	c.StrokeCircle(px, py, 4.2, 0.8, withAlpha(ink, 110))
	c.Text(text, px+7, py+3, 7.5, FontBold, AlignLeft, withAlpha(ink, 195))
}

func (s *Sheet) drawFlowArrows() {
	c := s.Canvas
	rain := s.Scene.RainMMH > 0
	top := withAlpha(ink, 205)
	under := withAlpha(card, 150)
	if rain {
		top = withAlpha(waterHi, 235)
		under = withAlpha(color.RGBA{R: 15, G: 55, B: 74, A: 255}, 190)
	}
	for iy, y := 0, 2.2; y < 23.2; iy, y = iy+1, y+2.55 {
		for x := 2.0; x < 32.0; x += 2.62 {
			xx := x
			if iy%2 == 1 {
				xx += 1.25
			}
			if s.Layout.DrainClearance(xx, y, 0.48) {
				continue
			}
			if _, ok := s.Layout.BedAt(xx, y); ok {
				continue
			}
			dx, dy, ok := s.flowVector(xx, y)
			if !ok {
				continue
			}
			px, py := s.canvasPoint(xx, y)
			scale := PlanW / garden.WorldW
			length := 0.72 * scale
			x1, y1 := px-dx*length*0.45, py-dy*length*0.45
			x2, y2 := px+dx*length*0.55, py+dy*length*0.55
			c.Arrow(x1, y1, x2, y2, 2.7, 6.2, under)
			c.Arrow(x1, y1, x2, y2, 1.25, 4.2, top)
		}
	}
}

func (s *Sheet) flowVector(x, y float64) (float64, float64, bool) {
	if s.Layout.DrainAt(x, y) {
		return 0, 1, true
	}
	const e = 0.18
	zl := s.Field.Sample(s.Field.Z, x-e, y)
	zr := s.Field.Sample(s.Field.Z, x+e, y)
	zu := s.Field.Sample(s.Field.Z, x, y-e)
	zd := s.Field.Sample(s.Field.Z, x, y+e)
	dx := -(zr - zl)
	dy := -(zd - zu)
	l := math.Hypot(dx, dy)
	if l < 0.025 {
		return 0, 0, false
	}
	return dx / l, dy / l, true
}

func (s *Sheet) drawChannelArrows() {
	col := withAlpha(waterHi, 245)
	dark := withAlpha(color.RGBA{R: 9, G: 42, B: 58, A: 255}, 210)
	branchAX := s.Layout.BranchA.X + s.Layout.BranchA.W/2
	branchBX := s.Layout.BranchB.X + s.Layout.BranchB.W/2
	for x := 1.7; x < 32.4; x += 2.25 {
		if s.Layout.DrainClearance(x, 16.98, 0.34) && !s.Layout.MainDrain.Contains(x, 16.98) {
			continue
		}
		dx := 1.0
		if x > (branchAX+branchBX)/2 {
			dx = -1
		}
		if math.Abs(x-branchAX) < 0.45 || math.Abs(x-branchBX) < 0.45 {
			continue
		}
		s.channelArrow(x, 16.98, dx, 0, col, dark)
	}
	for _, bx := range []float64{branchAX, branchBX} {
		for y := 18.0; y < 23.0; y += 1.65 {
			s.channelArrow(bx, y, 0, 1, col, dark)
		}
	}
}

func (s *Sheet) channelArrow(x, y, dx, dy float64, col, dark color.Color) {
	px, py := s.canvasPoint(x, y)
	l := 0.62 * PlanW / garden.WorldW
	x1, y1 := px-dx*l*0.45, py-dy*l*0.45
	x2, y2 := px+dx*l*0.55, py+dy*l*0.55
	s.Canvas.Arrow(x1, y1, x2, y2, 2.6, 6.5, dark)
	s.Canvas.Arrow(x1, y1, x2, y2, 1.25, 4.5, col)
}

func (s *Sheet) drawScaleAndNorth() {
	c := s.Canvas
	y := float64(PlanY + PlanH + 13)
	x := float64(PlanX)
	c.Text("0", x, y+9, 7.5, FontBold, AlignLeft, muted)
	c.Line(x+12, y+5, x+78, y+5, 1.3, ink)
	c.Text("5 m", x+83, y+9, 7.5, FontBold, AlignLeft, muted)
	c.Line(x+12, y+1, x+12, y+9, 1, ink)
	c.Line(x+78, y+1, x+78, y+9, 1, ink)

	nx := float64(PlanX + PlanW - 18)
	c.Line(nx, y+10, nx, y, 1.2, ink)
	c.FillPolygon([]point{{nx, y - 2}, {nx - 4, y + 6}, {nx + 4, y + 6}}, ink)
	c.Text("N", nx, y-3, 7.5, FontBold, AlignCenter, ink)
}
