package render

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"rooftop-hydrology/internal/garden"
)

const (
	SheetW = 1600
	SheetH = 1180
	PlanX  = 64
	PlanY  = 168
)

var (
	ink     = color.RGBA{R: 36, G: 50, B: 46, A: 255}
	muted   = color.RGBA{R: 103, G: 112, B: 104, A: 255}
	paper   = color.RGBA{R: 243, G: 240, B: 232, A: 255}
	card    = color.RGBA{R: 250, G: 248, B: 242, A: 255}
	rule    = color.RGBA{R: 214, G: 207, B: 192, A: 255}
	accent  = color.RGBA{R: 186, G: 88, B: 55, A: 255}
	water   = color.RGBA{R: 34, G: 116, B: 158, A: 255}
	waterHi = color.RGBA{R: 120, G: 195, B: 205, A: 255}
	green   = color.RGBA{R: 75, G: 112, B: 66, A: 255}
)

type Scenario struct {
	Index    int
	Key      string
	Title    string
	CN       string
	RainMMH  float64
	Duration string
}

func Scenarios() []Scenario {
	return []Scenario{
		{Index: 1, Key: "sunny", Title: "SUNNY", CN: "晴天", RainMMH: 0, Duration: "DRY BASELINE"},
		{Index: 2, Key: "light", Title: "LIGHT RAIN", CN: "小雨", RainMMH: 18, Duration: "35 MIN EVENT"},
		{Index: 3, Key: "heavy", Title: "HEAVY RAIN", CN: "暴雨", RainMMH: 144, Duration: "35 MIN EVENT"},
	}
}

type Sheet struct {
	Canvas *Canvas
	Plan   *image.RGBA
	Layout garden.Layout
	Field  *garden.Field
	Result garden.HydroResult
	Scene  Scenario
	Water  []float64
}

func RenderSheet(plan *image.RGBA, l garden.Layout, f *garden.Field, result garden.HydroResult, scene Scenario, wetArea float64) (*image.RGBA, error) {
	c, err := NewCanvas(SheetW, SheetH)
	if err != nil {
		return nil, err
	}
	s := &Sheet{Canvas: c, Plan: plan, Layout: l, Field: f, Result: result, Scene: scene, Water: SmoothWater(f, result.Water)}
	s.drawBackground()
	s.drawHeader(wetArea)
	s.drawPlan()
	s.drawSidebar(wetArea)
	s.drawSection()
	s.drawFooter()
	return c.Img, nil
}

func (s *Sheet) drawBackground() {
	c := s.Canvas
	c.FillRect(0, 0, SheetW, SheetH, paper)
	for x := 0; x < SheetW; x += 40 {
		c.BlendRect(float64(x), 0, 1, SheetH, withAlpha(color.RGBA{R: 210, G: 204, B: 191, A: 255}, 18))
	}
	c.FillRect(0, 0, SheetW, 7, ink)
	c.FillRect(0, 0, 12, SheetH, accent)
	c.FillRect(SheetW-5, 0, 5, SheetH, ink)
}

func (s *Sheet) drawHeader(wetArea float64) {
	c := s.Canvas
	c.Text("ROOFTOP HYDROLOGY  /  FIELD STUDY 03", 64, 55, 11, FontBold, AlignLeft, accent)
	c.Text("PONDING STUDY", 62, 105, 39, FontBold, AlignLeft, ink)
	c.Text("屋顶花园雨水研究", 64, 134, 14, FontCJK, AlignLeft, muted)

	c.Text(fmt.Sprintf("%02d", s.Scene.Index), 1218, 95, 54, FontBold, AlignLeft, withAlpha(rule, 255))
	c.Line(1288, 51, 1288, 118, 1.4, rule)
	c.Text(s.Scene.Title, 1310, 74, 21, FontBold, AlignLeft, ink)
	c.Text(s.Scene.CN, 1536, 74, 21, FontCJK, AlignRight, ink)
	c.Text(s.Scene.Duration, 1310, 97, 9.5, FontBold, AlignLeft, muted)
	c.Text(fmt.Sprintf("%.1f mm/h", s.Scene.RainMMH), 1536, 108, 19, FontBold, AlignRight, water)

	c.Text("高程 · 粗糙度 · 积水层", 64, 155, 11, FontCJK, AlignLeft, muted)
	c.Text(fmt.Sprintf("WET AREA  %05.1f m2", wetArea), 1536, 145, 9.5, FontBold, AlignRight, muted)
	c.Line(64, 150, 1536, 150, 1, rule)
	s.drawWeatherIcon(1182, 76)
}

func (s *Sheet) drawPlan() {
	c := s.Canvas
	c.BlendRect(PlanX+11, PlanY+13, PlanW, PlanH, withAlpha(color.RGBA{R: 42, G: 50, B: 45, A: 255}, 36))
	c.BlendRect(PlanX+5, PlanY+7, PlanW, PlanH, withAlpha(color.RGBA{R: 42, G: 50, B: 45, A: 255}, 24))
	c.DrawImage(s.Plan, PlanX, PlanY)
	c.StrokeRoundRect(PlanX-1, PlanY-1, PlanW+2, PlanH+2, 1, 1.2, withAlpha(ink, 150))
	s.drawPlanAnnotations()
	s.drawScaleAndNorth()
}

func (s *Sheet) canvasPoint(x, y float64) (float64, float64) {
	return PlanX + x/garden.WorldW*PlanW, PlanY + y/garden.WorldH*PlanH
}

func (s *Sheet) drawWeatherIcon(cx, cy float64) {
	c := s.Canvas
	switch s.Scene.Key {
	case "sunny":
		c.FillCircle(cx, cy, 10, color.RGBA{R: 222, G: 154, B: 63, A: 255})
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			c.Line(cx+math.Cos(a)*15, cy+math.Sin(a)*15, cx+math.Cos(a)*21, cy+math.Sin(a)*21, 2, color.RGBA{R: 222, G: 154, B: 63, A: 255})
		}
	case "light":
		c.FillCircle(cx-8, cy-3, 9, color.RGBA{R: 137, G: 151, B: 151, A: 255})
		c.FillCircle(cx+2, cy-7, 12, color.RGBA{R: 137, G: 151, B: 151, A: 255})
		c.FillCircle(cx+13, cy-2, 8, color.RGBA{R: 137, G: 151, B: 151, A: 255})
		c.FillRect(cx-16, cy-2, 35, 11, color.RGBA{R: 137, G: 151, B: 151, A: 255})
		for i := 0; i < 3; i++ {
			c.Line(cx-9+float64(i)*10, cy+13, cx-12+float64(i)*10, cy+23, 2, water)
		}
	case "heavy":
		c.FillCircle(cx-9, cy-4, 10, color.RGBA{R: 89, G: 105, B: 109, A: 255})
		c.FillCircle(cx+3, cy-8, 13, color.RGBA{R: 89, G: 105, B: 109, A: 255})
		c.FillCircle(cx+14, cy-3, 9, color.RGBA{R: 89, G: 105, B: 109, A: 255})
		c.FillRect(cx-17, cy-3, 38, 12, color.RGBA{R: 89, G: 105, B: 109, A: 255})
		for i := 0; i < 5; i++ {
			c.Line(cx-14+float64(i)*7, cy+12, cx-18+float64(i)*7, cy+25, 2, water)
		}
	}
}

func (s *Sheet) drawFooter() {
	c := s.Canvas
	c.Line(64, 1148, 1536, 1148, 1, rule)
	c.Text("GO PROCEDURAL RENDERER  /  NO GRAPHICS SDK  /  GRID 0.10 m  /  VERTICAL SCALE EXAGGERATED", 64, 1168, 9, FontBold, AlignLeft, muted)
	c.Text("ROOFTOP HYDROLOGY  2026.11", 1536, 1168, 9, FontBold, AlignRight, muted)
}
