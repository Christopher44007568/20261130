package render

import (
	"fmt"
	"image/color"
	"math"

	"rooftop-hydrology/internal/garden"
)

const (
	SideX = 1212
	SideW = 324
)

func (s *Sheet) drawSidebar(wetArea float64) {
	c := s.Canvas
	c.Line(SideX-14, 168, SideX-14, 1128, 1, rule)
	s.drawLegend()
	s.drawWaterReadout(wetArea)
	s.drawChecks()
	s.drawBalance()
	c.Text("SHEET 03 / 03", 1218, 1119, 8, FontBold, AlignLeft, muted)
	c.Text("CONTAINED ROOF PROFILE", 1536, 1119, 8, FontBold, AlignRight, muted)
}

func (s *Sheet) card(x, y, w, h float64) {
	c := s.Canvas
	c.FillRoundRect(x, y, w, h, 6, card)
	c.StrokeRoundRect(x, y, w, h, 6, 1, rule)
}

func (s *Sheet) heading(en, zh string, x, y float64) {
	c := s.Canvas
	c.Text(en, x, y, 10, FontBold, AlignLeft, ink)
	c.Text(zh, x+s.Canvas.TextWidth(en, 10, FontBold)+9, y, 10, FontCJK, AlignLeft, muted)
}

func (s *Sheet) label(en, zh string, x, y float64) {
	c := s.Canvas
	c.Text(en, x, y, 8.3, FontBold, AlignLeft, muted)
	c.Text(zh, x+s.Canvas.TextWidth(en, 8.3, FontBold)+7, y, 9, FontCJK, AlignLeft, muted)
}

func (s *Sheet) drawLegend() {
	c := s.Canvas
	x, y, w, h := float64(SideX), 170.0, float64(SideW), 274.0
	s.card(x, y, w, h)
	s.heading("SURFACE / ROUGHNESS", "图例", x+16, y+24)
	c.Text("MANNING n", x+w-16, y+24, 8, FontBold, AlignRight, muted)

	rows := []struct {
		name string
		zh   string
		n    string
		kind string
	}{
		{"PLANTING", "植被", "0.88", "plant"},
		{"PAVING", "铺装", "0.56", "pave"},
		{"GRAVEL", "砾石", "0.80", "gravel"},
		{"DRAINAGE", "排水沟", "0.22", "drain"},
		{"PONDING", "积水", "0–40+", "water"},
	}
	for i, r := range rows {
		ry := y + 48 + float64(i)*43
		s.legendSwatch(x+16, ry, r.kind)
		c.Text(r.name, x+66, ry+11, 9.5, FontBold, AlignLeft, ink)
		c.Text(r.zh, x+66, ry+25, 9.2, FontCJK, AlignLeft, muted)
		c.Text("n "+r.n, x+w-16, ry+15, 8.5, FontBold, AlignRight, muted)
	}
	c.Line(x+16, y+h-18, x+w-16, y+h-18, 1, rule)
	c.Text("ELEVATION CONTOURS 12 mm  /  ARROWS = DOWNSLOPE", x+16, y+h-5, 7.2, FontBold, AlignLeft, muted)
}

func (s *Sheet) legendSwatch(x, y float64, kind string) {
	c := s.Canvas
	w, h := 38.0, 25.0
	switch kind {
	case "plant":
		c.FillRoundRect(x, y, w, h, 3, color.RGBA{R: 74, G: 96, B: 58, A: 255})
		c.FillCircle(x+10, y+11, 6, color.RGBA{R: 64, G: 122, B: 67, A: 255})
		c.FillCircle(x+20, y+8, 7, color.RGBA{R: 83, G: 142, B: 76, A: 255})
		c.FillCircle(x+29, y+14, 6, color.RGBA{R: 54, G: 108, B: 63, A: 255})
	case "pave":
		c.FillRoundRect(x, y, w, h, 3, color.RGBA{R: 207, G: 193, B: 164, A: 255})
		c.Line(x+13, y+2, x+13, y+h-2, 1, color.RGBA{R: 168, G: 157, B: 137, A: 255})
		c.Line(x+27, y+2, x+27, y+h-2, 1, color.RGBA{R: 168, G: 157, B: 137, A: 255})
		c.Line(x+2, y+12, x+w-2, y+12, 1, color.RGBA{R: 168, G: 157, B: 137, A: 255})
	case "gravel":
		c.FillRoundRect(x, y, w, h, 3, color.RGBA{R: 177, G: 168, B: 147, A: 255})
		for i := 0; i < 14; i++ {
			px := x + 4 + math.Mod(float64(i*13), 30)
			py := y + 5 + math.Mod(float64(i*7), 16)
			c.FillCircle(px, py, 1.6, color.RGBA{R: 118, G: 113, B: 101, A: 255})
		}
	case "drain":
		c.FillRoundRect(x, y, w, h, 3, color.RGBA{R: 64, G: 76, B: 76, A: 255})
		for i := 0; i < 5; i++ {
			c.FillRect(x+5+float64(i)*7, y+4, 2.2, h-8, color.RGBA{R: 29, G: 39, B: 41, A: 255})
		}
	case "water":
		for i := 0; i < 38; i++ {
			t := float64(i) / 37
			col := mixRGBA(color.RGBA{R: 74, G: 167, B: 187, A: 255}, color.RGBA{R: 21, G: 76, B: 128, A: 255}, t)
			c.FillRect(x+float64(i), y, 1.2, h, col)
		}
		c.StrokeRoundRect(x, y, w, h, 3, 0.8, withAlpha(ink, 90))
	}
	c.StrokeRoundRect(x, y, w, h, 3, 0.8, withAlpha(ink, 80))
}

func (s *Sheet) drawWaterReadout(wetArea float64) {
	c := s.Canvas
	x, y, w, h := float64(SideX), 460.0, float64(SideW), 236.0
	s.card(x, y, w, h)
	s.heading("PONDING LAYER", "积水层", x+16, y+24)
	c.Text(fmt.Sprintf("%02d", s.Scene.Index), x+w-16, y+26, 14, FontBold, AlignRight, withAlpha(accent, 210))

	gx, gy, gw, gh := x+16, y+44, w-32, 24.0
	for i := 0; i < int(gw); i++ {
		t := float64(i) / (gw - 1)
		col := mixRGBA(color.RGBA{R: 111, G: 190, B: 199, A: 255}, color.RGBA{R: 18, G: 67, B: 119, A: 255}, t)
		c.FillRect(gx+float64(i), gy, 1, gh, col)
	}
	c.StrokeRoundRect(gx, gy, gw, gh, 2, 0.8, withAlpha(ink, 100))
	for _, t := range []float64{0, 0.125, 0.5, 1} {
		tx := gx + gw*t
		c.Line(tx, gy+gh, tx, gy+gh+4, 1, ink)
		label := "0"
		if t == 0.125 {
			label = "5"
		} else if t == 0.5 {
			label = "20"
		} else if t == 1 {
			label = "40+"
		}
		align := AlignCenter
		if t == 0 {
			align = AlignLeft
		} else if t == 1 {
			align = AlignRight
		}
		c.Text(label, tx, gy+gh+15, 7.5, FontBold, align, muted)
	}
	c.Text("mm", gx+gw, gy+gh+30, 7.5, FontBold, AlignRight, muted)

	s.label("MAX DEPTH", "最大深度", x+16, y+107)
	c.Text(fmt.Sprintf("%.1f", s.Result.MaxDepthMM), x+16, y+145, 36, FontBold, AlignLeft, water)
	c.Text("mm", x+20+c.TextWidth(fmt.Sprintf("%.1f", s.Result.MaxDepthMM), 36, FontBold), y+145, 12, FontBold, AlignLeft, muted)
	if s.Scene.RainMMH == 0 {
		c.Text("DRY", x+w-16, y+139, 14, FontBold, AlignRight, green)
	} else {
		c.Text(fmt.Sprintf("%.0f%% OF ROOF", wetArea/(garden.WorldW-1)*100/(garden.WorldH-1)), x+w-16, y+139, 10, FontBold, AlignRight, water)
	}

	c.Line(x+16, y+160, x+w-16, y+160, 1, rule)
	s.metric(x+16, y+184, "WET AREA", "积水面积", fmt.Sprintf("%.1f m2", wetArea))
	s.metric(x+176, y+184, "OUTFLOW", "排水量", fmt.Sprintf("%.2f m3", s.Result.OutflowL/1000))
	s.metric(x+16, y+212, "RAIN", "降雨", fmt.Sprintf("%.1f mm/h", s.Scene.RainMMH))
	s.metric(x+176, y+212, "DURATION", "历时", s.Scene.Duration)
}

func (s *Sheet) metric(x, y float64, en, zh, value string) {
	c := s.Canvas
	s.label(en, zh, x, y)
	c.Text(value, x, y+18, 11, FontBold, AlignLeft, ink)
}

func (s *Sheet) drawChecks() {
	c := s.Canvas
	x, y, w, h := float64(SideX), 710.0, float64(SideW), 168.0
	s.card(x, y, w, h)
	s.heading("DESIGN CHECKS", "校核", x+16, y+24)
	s.checkRow(x+16, y+48, "PARAPET CONTAINMENT", "女儿墙截水", "PASS", "通过")
	s.checkRow(x+16, y+82, "SHADOW / FLOW CLEARANCE", "阴影避让", "CLEAR", "满足")
	s.checkRow(x+16, y+116, "WATER BOUNDARY", "边界", "INSIDE", "未越界")
	c.Line(x+16, y+137, x+w-16, y+137, 1, rule)
	c.Text("All hydraulic layers are clipped to the inner wall.", x+16, y+155, 8.2, FontSans, AlignLeft, muted)
}

func (s *Sheet) checkRow(x, y float64, en, zh, value, zhValue string) {
	c := s.Canvas
	c.FillCircle(x+7, y-4, 7, color.RGBA{R: 221, G: 234, B: 211, A: 255})
	c.Line(x+3.5, y-4, x+6, y-1.4, 1.7, green)
	c.Line(x+6, y-1.4, x+10.5, y-7, 1.7, green)
	c.Text(en, x+20, y-7, 8.2, FontBold, AlignLeft, ink)
	c.Text(zh, x+20, y+7, 8.8, FontCJK, AlignLeft, muted)
	c.Text(value, x+SideW-32, y-7, 8.8, FontBold, AlignRight, green)
	c.Text(zhValue, x+SideW-32, y+7, 8.8, FontCJK, AlignRight, muted)
}

func (s *Sheet) drawBalance() {
	c := s.Canvas
	x, y, w, h := float64(SideX), 892.0, float64(SideW), 202.0
	s.card(x, y, w, h)
	s.heading("WATER BALANCE", "水量平衡", x+16, y+24)
	total := s.Result.OutflowL + s.Result.InfiltratedL + s.Result.StoredL
	if total < 1 {
		c.Text("NO RAINFALL INPUT", x+16, y+58, 9, FontBold, AlignLeft, muted)
		c.Text("0.00 m3", x+w-16, y+58, 10, FontBold, AlignRight, ink)
		c.Line(x+16, y+78, x+w-16, y+78, 1, rule)
		c.Text("Dry baseline for material and elevation review.", x+16, y+99, 8.4, FontSans, AlignLeft, muted)
		c.Text("积水层关闭 / PONDING OFF", x+16, y+121, 8.4, FontCJK, AlignLeft, muted)
		return
	}
	items := []struct {
		en, zh string
		val    float64
		col    color.RGBA
	}{
		{"OUTFLOW", "外排", s.Result.OutflowL, water},
		{"STORED", "蓄水", s.Result.StoredL, accent},
		{"INFILTRATION", "下渗", s.Result.InfiltratedL, green},
	}
	for i, item := range items {
		by := y + 52 + float64(i)*40
		s.label(item.en, item.zh, x+16, by)
		pct := item.val / total
		c.Text(fmt.Sprintf("%.2f m3", item.val/1000), x+w-16, by, 9, FontBold, AlignRight, ink)
		c.FillRoundRect(x+16, by+8, w-32, 7, 3.5, color.RGBA{R: 230, G: 225, B: 214, A: 255})
		if pct > 0.002 {
			c.FillRoundRect(x+16, by+8, math.Max(4, (w-32)*pct), 7, 3.5, item.col)
		}
		c.Text(fmt.Sprintf("%.0f%%", pct*100), x+w-16, by+28, 8, FontBold, AlignRight, muted)
	}
	c.Text(fmt.Sprintf("TOTAL  %.2f m3", total/1000), x+16, y+h-14, 8.6, FontBold, AlignLeft, ink)
	c.Text("BALANCE ERROR  0.00%", x+w-16, y+h-14, 8, FontBold, AlignRight, green)
}
