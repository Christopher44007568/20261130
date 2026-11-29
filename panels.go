package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
)

// view maps model coordinates (mm) into one panel rectangle.
type view struct {
	x0, y0 int // panel origin (px)
	minX   float64
	maxY   float64
	sc     float64 // px per mm
}

func (v view) px(x, y float64) (int, int) {
	return v.x0 + int((x-v.minX)*v.sc+0.5), v.y0 + int((v.maxY-y)*v.sc+0.5)
}

func (v view) tri(pos []Node, e Element) [3][2]float64 {
	var p [3][2]float64
	for k := 0; k < 3; k++ {
		x, y := v.px(pos[e[k]].X, pos[e[k]].Y)
		p[k] = [2]float64{float64(x), float64(y)}
	}
	return p
}

// deformed returns node positions displaced by mag*U. Constrained DOFs
// carry U == 0, so supports keep their original coordinates exactly.
func deformed(m *Mesh, res *Result, mag float64) []Node {
	pos := make([]Node, len(m.Nodes))
	for i, n := range m.Nodes {
		pos[i] = Node{X: n.X + mag*res.U[2*i], Y: n.Y + mag*res.U[2*i+1]}
	}
	return pos
}

func fitView(x0, y0, w, h int, minX, minY, maxX, maxY float64) view {
	sc := math.Min(float64(w)/(maxX-minX), float64(h)/(maxY-minY))
	ox := x0 + int((float64(w)-(maxX-minX)*sc)/2)
	oy := y0 + int((float64(h)-(maxY-minY)*sc)/2)
	return view{x0: ox, y0: oy, minX: minX, maxY: maxY, sc: sc}
}

func renderTriptych(out string, m *Mesh, res *Result, mag, vmin, vmax float64) error {
	const (
		panelW = 500
		panelH = 420
		topPad = 46
		barW   = 90
	)
	W := panelW*3 + barW
	H := panelH + topPad
	cv := newCanvas(W, H, white)

	def := deformed(m, res, mag)

	// Shared bounding box (undeformed + deformed) so all panels align.
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	grow := func(n Node) {
		minX, minY = math.Min(minX, n.X), math.Min(minY, n.Y)
		maxX, maxY = math.Max(maxX, n.X), math.Max(maxY, n.Y)
	}
	for _, n := range m.Nodes {
		grow(n)
	}
	for _, n := range def {
		grow(n)
	}
	padX, padY := (maxX-minX)*0.06, (maxY-minY)*0.15
	minX, maxX = minX-padX, maxX+padX
	minY, maxY = minY-padY, maxY+padY

	views := make([]view, 3)
	for i := 0; i < 3; i++ {
		views[i] = fitView(i*panelW, topPad, panelW, panelH-topPad, minX, minY, maxX, maxY)
	}

	// Panel 1: undeformed mesh.
	drawMesh(cv, views[0], m, m.Nodes, black, lgray, 0.3)
	drawSupports(cv, views[0], m, m.Nodes)

	// Panel 2: deformed mesh over a faint undeformed ghost.
	drawMesh(cv, views[1], m, m.Nodes, lgray, rgb{245, 245, 245, 255}, 0.2)
	drawMesh(cv, views[1], m, def, black, rgb{190, 220, 250, 255}, 0.35)
	drawSupports(cv, views[1], m, def)

	// Panel 3: von Mises heat map on the deformed shape + contour lines.
	cmap := func(v float64) rgb { return jet((v - vmin) / (vmax - vmin)) }
	nodalOf := func(e Element) [3]float64 {
		return [3]float64{res.NodalVM[e[0]], res.NodalVM[e[1]], res.NodalVM[e[2]]}
	}
	for _, e := range m.Elems {
		cv.fillTriSmooth(views[2].tri(def, e), nodalOf(e), cmap)
	}
	drawMeshEdges(cv, views[2], m, def, rgb{60, 60, 60, 255}, 0.18)
	const nLevels = 9
	for li := 1; li <= nLevels; li++ {
		lvl := vmin + float64(li)*(vmax-vmin)/(nLevels+1)
		for _, e := range m.Elems {
			cv.contourTri(views[2].tri(def, e), nodalOf(e), lvl, rgb{30, 30, 30, 255})
		}
	}
	drawSupports(cv, views[2], m, def)

	// Colour bar with the true numeric range.
	barX := 3*panelW + 18
	barY0, barY1 := topPad+10, H-60
	for y := barY0; y <= barY1; y++ {
		t := 1 - float64(y-barY0)/float64(barY1-barY0)
		cv.fillRect(barX, y, barX+22, y, jet(t))
	}
	for _, f := range []float64{0, 0.25, 0.5, 0.75, 1} {
		val := vmin + f*(vmax-vmin)
		y := barY1 - int(f*float64(barY1-barY0)+0.5)
		cv.line(barX+22, y, barX+27, y, black)
		cv.drawText(barX+30, y-3, fmt.Sprintf("%.1f", val), black, 1)
	}
	cv.drawText(barX-6, H-40, "MPa", black, 1)

	// Titles.
	center := func(panel int, s string) int {
		return panel*panelW + (panelW-textWidth(s, 2))/2
	}
	cv.drawText(center(0, "Undeformed"), 14, "Undeformed", black, 2)
	t1 := fmt.Sprintf("Deformed x%.0f", mag)
	cv.drawText(center(1, t1), 14, t1, black, 2)
	cv.drawText(center(2, "von Mises [MPa]"), 14, "von Mises [MPa]", black, 2)

	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, cv.img)
}

func drawMesh(cv *canvas, v view, m *Mesh, pos []Node, edge, fill rgb, alpha float64) {
	for _, e := range m.Elems {
		cv.fillTriFlat(v.tri(pos, e), fill)
	}
	drawMeshEdges(cv, v, m, pos, edge, alpha)
}

func drawMeshEdges(cv *canvas, v view, m *Mesh, pos []Node, edge rgb, alpha float64) {
	for _, e := range m.Elems {
		p := v.tri(pos, e)
		for k := 0; k < 3; k++ {
			a, b := p[k], p[(k+1)%3]
			cv.lineA(int(a[0]), int(a[1]), int(b[0]), int(b[1]), edge, alpha)
		}
	}
}

// drawSupports marks clamped nodes with a small anchor triangle.
func drawSupports(cv *canvas, v view, m *Mesh, pos []Node) {
	col := rgb{200, 40, 40, 255}
	for dof := range m.Fixed {
		if dof%2 != 0 {
			continue
		}
		n := pos[dof/2]
		x, y := v.px(n.X, n.Y)
		cv.fillTriFlat([3][2]float64{
			{float64(x), float64(y)},
			{float64(x - 8), float64(y - 6)},
			{float64(x - 8), float64(y + 6)},
		}, col)
	}
}
