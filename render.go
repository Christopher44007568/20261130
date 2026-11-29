package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

type ViewMode int

const (
	ViewSingle ViewMode = iota
	ViewMulti
	ViewBlind
)

func ParseView(s string) ViewMode {
	switch strings.ToLower(s) {
	case "multi", "multipoint", "multi-point":
		return ViewMulti
	case "blind", "blindspot", "blind-spot":
		return ViewBlind
	default:
		return ViewSingle
	}
}

func (v ViewMode) Key() string {
	switch v {
	case ViewMulti:
		return "multi"
	case ViewBlind:
		return "blind"
	default:
		return "single"
	}
}

func (v ViewMode) Number() string {
	return fmt.Sprintf("%02d", int(v)+1)
}

func (v ViewMode) Label() string {
	switch v {
	case ViewMulti:
		return "MULTI-POINT LAYOUT"
	case ViewBlind:
		return "BLIND-SPOT MAP"
	default:
		return "SINGLE SENSOR"
	}
}

func (v ViewMode) Subtitle() string {
	switch v {
	case ViewMulti:
		return "Five sensors / merged quality / overlap outlines"
	case ViewBlind:
		return "Required coverage vs. unresolved floor area"
	default:
		return "Frustum footprint / wall-clipped rays / orientation"
	}
}

type Report struct {
	Mode      ViewMode
	Threshold float64
	Active    int
	Scene     Scene
	Sensors   []Sensor
	Grid      *CoverageGrid
	Stats     CoverageStats
}

func BuildReport(scene Scene, sensors []Sensor, mode ViewMode, threshold float64, active int) *Report {
	threshold = math.Max(0.05, math.Min(0.9, threshold))
	if active < 0 || active >= len(sensors) {
		active = 0
	}
	used := make([]Sensor, 0, len(sensors))
	if mode == ViewSingle {
		if len(sensors) > 0 {
			used = append(used, sensors[active])
		}
	} else {
		for _, sensor := range sensors {
			if sensor.Enabled {
				used = append(used, sensor)
			}
		}
	}
	grid := BuildCoverage(scene, used, 280, 190)
	stats := grid.Stats(threshold)
	return &Report{
		Mode: mode, Threshold: threshold, Active: active,
		Scene: scene, Sensors: used, Grid: grid, Stats: stats,
	}
}

const (
	designW = 1500
	designH = 940

	planX = 48
	planY = 144
	planW = 1038
	planH = 744

	sideX = 1110
	sideY = 144
	sideW = 342
	sideH = 744
)

type planMap struct {
	X0, Y0 float64
	Scale  float64
	Min    Vec2
	Max    Vec2
}

func (p planMap) W() float64 { return (p.Max.X - p.Min.X) * p.Scale }
func (p planMap) H() float64 { return (p.Max.Y - p.Min.Y) * p.Scale }

func (p planMap) ToScreen(v Vec2) Vec2 {
	return Vec2{
		X: p.X0 + (v.X-p.Min.X)*p.Scale,
		Y: p.Y0 + (p.Max.Y-v.Y)*p.Scale,
	}
}

func (p planMap) ToWorld(v Vec2) Vec2 {
	return Vec2{
		X: p.Min.X + (v.X-p.X0)/p.Scale,
		Y: p.Max.Y - (v.Y-p.Y0)/p.Scale,
	}
}

func buildPlanMap(scene Scene) planMap {
	innerW := float64(planW - 84)
	innerH := 646.0
	scale := math.Min(innerW/(scene.Max.X-scene.Min.X), innerH/(scene.Max.Y-scene.Min.Y))
	roomW := (scene.Max.X - scene.Min.X) * scale
	return planMap{
		X0:    float64(planX) + (float64(planW)-roomW)*0.5,
		Y0:    198,
		Scale: scale, Min: scene.Min, Max: scene.Max,
	}
}

func (r *Report) Render() *Canvas {
	c := NewCanvas(designW, designH)
	drawBackdrop(c)
	drawHeader(c, r)
	drawPanelShell(c, float64(planX), planY, planW, planH)
	drawPanelShell(c, float64(sideX), sideY, sideW, sideH)
	pm := buildPlanMap(r.Scene)
	drawPlan(c, pm, r)
	drawSidebar(c, r)
	drawFooter(c)
	return c
}

func drawBackdrop(c *Canvas) {
	c.Clear(colBG)
	for i := 0; i < 24; i++ {
		t := float64(i) / 23
		col := blendColor(rgb("#0c1a1e"), colBG, t)
		c.FillRect(0, float64(i*5), designW, 5, withAlpha(col, 255))
	}
	c.FillCircle(1200, 20, 440, color.NRGBA{R: 34, G: 176, B: 168, A: 8})
	c.FillCircle(120, 860, 380, color.NRGBA{R: 118, G: 212, B: 111, A: 5})
	for x := 0; x < designW; x += 48 {
		c.Line(float64(x), 0, float64(x), designH, 1, color.NRGBA{R: 88, G: 120, B: 128, A: 5})
	}
	for y := 0; y < designH; y += 48 {
		c.Line(0, float64(y), designW, float64(y), 1, color.NRGBA{R: 88, G: 120, B: 128, A: 5})
	}
}

func drawHeader(c *Canvas, r *Report) {
	drawLogo(c, 48, 35)
	c.Text(88, 31, "SIGHTFIELD", 4, colInk)
	c.Text(90, 73, "SENSOR COVERAGE / FRUSTUM + OCCLUSION", 2, colMuted)

	mode := r.Mode.Label()
	c.TextRight(1452, 35, "VIEW "+r.Mode.Number()+" / "+mode, 2, colAccent)
	c.TextRight(1452, 55, strings.ToUpper(r.Mode.Subtitle()), 1, colMuted)
	sceneLine := fmt.Sprintf("%s  /  THRESHOLD %.2f", r.Scene.Name, r.Threshold)
	c.TextRight(1452, 78, sceneLine, 1, colFaint)

	c.Line(48, 116, 1452, 116, 1, color.NRGBA{R: 105, G: 139, B: 145, A: 48})
	c.Line(48, 115, 300, 115, 2, colAccent)
	c.Line(300, 115, 520, 115, 2, withAlpha(colAccent, 35))
	drawStatusPill(c, 1262, 94, "MODEL / LIVE", colAccent)
}

func drawLogo(c *Canvas, x, y float64) {
	c.FillPolygon([]Vec2{
		{x + 18, y + 1}, {x + 35, y + 10}, {x + 35, y + 28},
		{x + 18, y + 37}, {x + 1, y + 28}, {x + 1, y + 10},
	}, withAlpha(colAccent, 34))
	c.Polygon([]Vec2{
		{x + 18, y + 1}, {x + 35, y + 10}, {x + 35, y + 28},
		{x + 18, y + 37}, {x + 1, y + 28}, {x + 1, y + 10},
	}, 1.5, colAccent)
	c.Circle(x+18, y+19, 7, 1.4, withAlpha(colAccent, 180))
	c.FillCircle(x+18, y+19, 2.4, colAccent2)
	c.Line(x+18, y+26, x+18, y+33, 1.3, withAlpha(colAccent, 165))
}

func drawStatusPill(c *Canvas, x, y float64, label string, col color.NRGBA) {
	w := float64(TextWidth(label, 1) + 26)
	c.RoundedRect(x, y, w, 22, 11, withAlpha(col, 18))
	c.StrokeRoundedRect(x, y, w, 22, 11, 1, withAlpha(col, 100))
	c.FillCircle(x+11, y+11, 3, col)
	c.Text(x+19, y+7, label, 1, col)
}

func drawPanelShell(c *Canvas, x float64, y int, w, h int) {
	c.RoundedRect(x, float64(y), float64(w), float64(h), 18, colPanel)
	c.StrokeRoundedRect(x, float64(y), float64(w), float64(h), 18, 1, color.NRGBA{R: 91, G: 125, B: 131, A: 45})
	c.Line(x+18, float64(y)+1, x+74, float64(y)+1, 2, withAlpha(colAccent, 130))
}

func drawFooter(c *Canvas) {
	c.Text(48, 911, "SIGHTFIELD / DETERMINISTIC COVERAGE MODEL", 1, colFaint)
	c.TextRight(1452, 911, "MAX-QUALITY FIELD   |   FINITE-HEIGHT WALL OCCLUSION", 1, colFaint)
}

func drawSectionTitle(c *Canvas, x, y float64, title, meta string) {
	c.Text(x, y, title, 2, colInk)
	if meta != "" {
		c.TextRight(x+sideW-44, y+3, meta, 1, colFaint)
	}
	c.Line(x, y+23, x+28, y+23, 2, colAccent)
	c.Line(x+28, y+23, x+sideW-44, y+23, 1, color.NRGBA{R: 95, G: 128, B: 134, A: 30})
}

func drawBar(c *Canvas, x, y, w, h, value float64, col color.NRGBA) {
	value = clamp01(value)
	c.RoundedRect(x, y, w, h, h*0.5, color.NRGBA{R: 28, G: 48, B: 53, A: 255})
	if value > 0 {
		c.RoundedRect(x, y, math.Max(h, w*value), h, h*0.5, col)
	}
}
