package main

// renderLongitudinal draws the full insulated pipe segment with a stepped
// cutaway: each layer ends at a different x so every cut face is visible.
// Sectioned bands and cut faces share the legend colors plus hatch lines.
func renderLongitudinal(p PipeSpec) *Canvas {
	c := NewCanvas(760, 420)
	ox, cy := 90.0, 170.0
	rM, rW, rI := p.MediumR, p.WallR, p.InsulR
	L := p.Length
	// Stepped cut positions: insulation ends first, then wall, then medium.
	xInsul := L * 0.45
	xWall := L * 0.58
	xMed := L * 0.71
	// Medium bore, visible through the whole cut.
	c.Rect(ox, cy-rM, L, 2*rM, cutFill(MatMedium), "")
	c.Rect(ox, cy-rM, L, 2*rM, "none", `stroke="#222222" stroke-width="1"`)
	// Sectioned wall and insulation bands (top and bottom).
	for _, s := range []float64{-1, 1} {
		yw := cy - rW
		yi := cy - rI
		if s > 0 {
			yw = cy + rM
			yi = cy + rW
		}
		CutFace(c, ox, yw, xWall, rW-rM, MatWall)
		CutFace(c, ox, yi, xInsul, rI-rW, MatInsulation)
	}
	// Cut end faces of each layer (sectioned, legend colors).
	CutFace(c, ox+xInsul, cy-rI, 9, rI-rW, MatInsulation)
	CutFace(c, ox+xInsul, cy+rW, 9, rI-rW, MatInsulation)
	CutFace(c, ox+xWall, cy-rW, 9, rW-rM, MatWall)
	CutFace(c, ox+xWall, cy+rM, 9, rW-rM, MatWall)
	CutFace(c, ox+xMed, cy-rM, 9, 2*rM, MatMedium)
	// Axis and material number tags.
	c.Line(ox-14, cy, ox+L+14, cy, `stroke="#888888" stroke-width="0.7" stroke-dasharray="10 3 2 3"`)
	materialTag(c, ox+xInsul+4, cy-rI-34, ox+xInsul+4, cy-rI+4, MatInsulation)
	materialTag(c, ox+xWall+4, cy-rW-20, ox+xWall+4, cy-rW+10, MatWall)
	materialTag(c, ox+xMed+4, cy+rI+34, ox+xMed+4, cy+rM-4, MatMedium)
	c.Text(20, 30, 16, "start", "#111111", "完整管段纵剖图（阶梯剖切）")
	drawLegend(c, 560, 250)
	return c
}
