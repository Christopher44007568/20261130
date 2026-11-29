package main

import "fmt"

// Material describes one layer. Color is the single source of truth used by
// both the cut-face fills and the legend swatches, so they can never drift.
type Material struct {
	ID    int
	Name  string
	Color string
}

var (
	MatMedium     = Material{ID: 1, Name: "内部介质", Color: "#7ec8e3"}
	MatWall       = Material{ID: 2, Name: "管壁(钢)", Color: "#9aa0a6"}
	MatInsulation = Material{ID: 3, Name: "保温层", Color: "#f4c542"}
	MatValve      = Material{ID: 4, Name: "阀门", Color: "#7fb069"}
	AllMaterials  = []Material{MatMedium, MatWall, MatInsulation, MatValve}
)

// cutFill returns the fill used on any cut (sectioned) face of the material.
// It is exactly the legend color; section lines are drawn on top.
func cutFill(m Material) string { return m.Color }

// CutFace draws a sectioned rectangle: legend color + hatch + outline.
func CutFace(c *Canvas, x, y, w, h float64, m Material) {
	c.Rect(x, y, w, h, cutFill(m), "")
	hatchRect(c, x, y, w, h)
	c.Rect(x, y, w, h, "none", `stroke="#222222" stroke-width="1"`)
}

// CutRing draws a sectioned annulus (used by the cross-section view).
func CutRing(c *Canvas, cx, cy, rOuter, rInner float64, m Material) {
	c.Ring(cx, cy, rOuter, rInner, cutFill(m), "")
	hatchAnnulus(c, cx, cy, rOuter, rInner)
	c.Ring(cx, cy, rOuter, rInner, "none", `stroke="#222222" stroke-width="1"`)
}

// materialTag draws the circled material number with a leader line.
func materialTag(c *Canvas, x, y, tx, ty float64, m Material) {
	c.Line(tx, ty, x, y, `stroke="#222222" stroke-width="0.8"`)
	c.Circle(x, y, 10, "#ffffff", `stroke="#222222" stroke-width="1"`)
	c.Text(x, y+3.5, 11, "middle", "#111111", fmt.Sprintf("%d", m.ID))
}

// drawLegend renders the material legend table at (x, y). Swatches use the
// same cutFill color and hatch style as the sectioned faces in the views.
func drawLegend(c *Canvas, x, y float64) {
	c.Text(x, y, 14, "start", "#111111", "图例 / 材质编号")
	rowH := 24.0
	for i, m := range AllMaterials {
		ry := y + 10 + float64(i)*rowH
		CutFace(c, x, ry, 26, 14, m)
		c.Text(x+34, ry+11.5, 12, "start", "#111111",
			fmt.Sprintf("%d  %s  %s", m.ID, m.Name, m.Color))
	}
}
