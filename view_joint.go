package main

import "fmt"

// renderJoint draws the local joint: a flanged valve on the pipe run.
// Insulation is generated from PipeSpec.InsulationSegments, which stops
// ValveGap short of the valve body, so it can never enter the valve.
func renderJoint(p PipeSpec) *Canvas {
	c := NewCanvas(760, 440)
	ox, cy := 90.0, 210.0
	rM, rW, rI := p.MediumR, p.WallR, p.InsulR
	// Flow bore (medium) runs straight through the whole joint.
	c.Rect(ox, cy-rM, p.Length, 2*rM, cutFill(MatMedium), "")
	c.Rect(ox, cy-rM, p.Length, 2*rM, "none", `stroke="#222222" stroke-width="1"`)
	// Sectioned pipe wall runs the full length as well.
	CutFace(c, ox, cy-rW, p.Length, rW-rM, MatWall)
	CutFace(c, ox, cy+rM, p.Length, rW-rM, MatWall)
	// Insulation only on the cleared segments, never over the valve.
	for _, seg := range p.InsulationSegments() {
		w := seg[1] - seg[0]
		CutFace(c, ox+seg[0], cy-rI, w, rI-rW, MatInsulation)
		CutFace(c, ox+seg[0], cy+rW, w, rI-rW, MatInsulation)
	}
	drawValve(c, ox, cy, p)
	// Material number tags.
	materialTag(c, ox+60, cy-rI-30, ox+60, cy-rI+4, MatInsulation)
	materialTag(c, ox+p.Length-60, cy+rI+30, ox+p.Length-60, cy+rW+4, MatWall)
	materialTag(c, ox+p.Length-150, cy+rI+30, ox+p.Length-150, cy+rM-4, MatMedium)
	vx := ox + (p.ValveStart+p.ValveEnd)/2
	materialTag(c, vx, cy-rI-70, vx, cy-rI-22, MatValve)
	c.Text(20, 30, 16, "start", "#111111", "局部接头详图（阀门处保温层断开）")
	drawLegend(c, 560, 300)
	return c
}

// drawValve renders a flanged gate valve schematic between ValveStart/End.
func drawValve(c *Canvas, ox, cy float64, p PipeSpec) {
	x0 := ox + p.ValveStart
	x1 := ox + p.ValveEnd
	xm := (x0 + x1) / 2
	bodyH := p.InsulR + 14
	flangeW := 8.0
	// Flanges at both ends of the valve body.
	for _, fx := range []float64{x0 - flangeW, x1} {
		CutFace(c, fx, cy-bodyH, flangeW, 2*bodyH, MatValve)
	}
	// Valve body (sectioned).
	CutFace(c, x0, cy-bodyH+8, x1-x0, 2*(bodyH-8), MatValve)
	// Bonnet, stem and handwheel.
	CutFace(c, xm-12, cy-bodyH-22, 24, 24, MatValve)
	c.Line(xm, cy-bodyH-22, xm, cy-bodyH-44, `stroke="#222222" stroke-width="3"`)
	c.Line(xm-18, cy-bodyH-44, xm+18, cy-bodyH-44, `stroke="#222222" stroke-width="4"`)
	// Gate wedge inside the body.
	d := fmt.Sprintf("M %.2f %.2f L %.2f %.2f L %.2f %.2f Z",
		xm-14, cy-p.MediumR, xm+14, cy-p.MediumR, xm, cy+p.MediumR)
	c.Path(d, cutFill(MatValve), `stroke="#222222" stroke-width="1"`)
}
