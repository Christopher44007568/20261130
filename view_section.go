package main

// renderSection draws the cross-section: three concentric cut layers
// with material number tags and the legend.
func renderSection(p PipeSpec) *Canvas {
	c := NewCanvas(640, 420)
	cx, cy := 210.0, 200.0
	scale := 2.4
	rM := p.MediumR * scale
	rW := p.WallR * scale
	rI := p.InsulR * scale
	// Concentric cut faces, outermost first.
	CutRing(c, cx, cy, rI, rW, MatInsulation)
	CutRing(c, cx, cy, rW, rM, MatWall)
	c.Circle(cx, cy, rM, cutFill(MatMedium), "")
	c.Circle(cx, cy, rM, "none", `stroke="#222222" stroke-width="1"`)
	// Centerlines.
	c.Line(cx-rI-16, cy, cx+rI+16, cy, `stroke="#888888" stroke-width="0.7" stroke-dasharray="8 3 2 3"`)
	c.Line(cx, cy-rI-16, cx, cy+rI+16, `stroke="#888888" stroke-width="0.7" stroke-dasharray="8 3 2 3"`)
	// Material number tags with leader lines.
	materialTag(c, cx+rI+80, cy-rI-20, cx+rI*0.72, cy-rI*0.72, MatInsulation)
	materialTag(c, cx+rI+80, cy+20, cx+(rM+rW)/2, cy, MatWall)
	materialTag(c, cx+rI+80, cy+rI+30, cx+rM*0.5, cy+rM*0.5, MatMedium)
	// Radius dimension ticks on the lower horizontal centerline, staggered.
	ticks := []struct {
		r    float64
		name string
		dy   float64
	}{{rM, "R介质", 20}, {rW, "R管壁", 34}, {rI, "R保温", 20}}
	for _, d := range ticks {
		c.Line(cx+d.r, cy, cx+d.r, cy+d.dy-8, `stroke="#444444" stroke-width="0.8"`)
		c.Text(cx+d.r, cy+d.dy+2, 10, "middle", "#444444", d.name)
	}
	c.Text(20, 30, 16, "start", "#111111", "剖面图 A-A（多层同心剖切）")
	drawLegend(c, 470, 60)
	return c
}
