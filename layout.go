package main

import "math"

type GridLayout struct {
	Surface       *WavySurface
	Columns       int
	Rows          int
	BoundaryArc   []float64
	ULines        []float64
	VLines        []float64
	MullionWidth  float64
	MullionGap    float64
	TransomWidth  float64
	TransomGap    float64
	Panels        []Panel
	NominalPanelW float64
	NominalPanelH float64
}

type Panel struct {
	Column, Row    int
	U0, U1         float64
	V0, V1         float64
	CellU0, CellU1 float64
	CellV0, CellV1 float64
}

func NewGridLayout(surface *WavySurface) *GridLayout {
	l := &GridLayout{
		Surface:       surface,
		MullionWidth:  0.132,
		MullionGap:    0.112,
		TransomWidth:  0.108,
		TransomGap:    0.094,
		NominalPanelW: 1.50,
		NominalPanelH: 1.53,
	}
	l.Columns = max(1, int(math.Round(surface.TotalArc()/l.NominalPanelW)))
	l.Rows = max(1, int(math.Round(surface.Height/l.NominalPanelH)))
	l.NominalPanelW = surface.TotalArc() / float64(l.Columns)
	l.NominalPanelH = surface.Height / float64(l.Rows)

	l.BoundaryArc = make([]float64, l.Columns+1)
	l.ULines = make([]float64, l.Columns+1)
	for i := 0; i <= l.Columns; i++ {
		s := surface.TotalArc() * float64(i) / float64(l.Columns)
		l.BoundaryArc[i] = s
		l.ULines[i] = surface.UAtArc(s)
	}
	l.VLines = make([]float64, l.Rows+1)
	for j := 0; j <= l.Rows; j++ {
		l.VLines[j] = float64(j) / float64(l.Rows)
	}

	l.rebuildPanels()
	return l
}

// rebuildPanels applies seam widths only to the glass edges. The structural
// grid lines, wall width and total surface arc remain untouched.
func (l *GridLayout) rebuildPanels() {
	l.Panels = make([]Panel, 0, l.Columns*l.Rows)
	for j := 0; j < l.Rows; j++ {
		for i := 0; i < l.Columns; i++ {
			p := Panel{
				Column: i,
				Row:    j,
				CellU0: l.ULines[i],
				CellU1: l.ULines[i+1],
				CellV0: l.VLines[j],
				CellV1: l.VLines[j+1],
			}
			p.U0 = l.Surface.UAtArc(l.BoundaryArc[i] + l.MullionGap/2)
			p.U1 = l.Surface.UAtArc(l.BoundaryArc[i+1] - l.MullionGap/2)
			p.V0 = p.CellV0 + l.TransomGap/(2*l.Surface.Height)
			p.V1 = p.CellV1 - l.TransomGap/(2*l.Surface.Height)
			l.Panels = append(l.Panels, p)
		}
	}
}

func (l *GridLayout) Node(column, row int) Vec3 {
	return l.Surface.Point(l.ULines[column], l.VLines[row])
}

func (l *GridLayout) NodeNormal(column, row int) Vec3 {
	return l.Surface.Normal(l.ULines[column], l.VLines[row])
}

// PanelPoint samples the exact design surface, not a bilinear panel plane.
func (l *GridLayout) PanelPoint(p Panel, tu, tv float64) Vec3 {
	u := mix(p.U0, p.U1, tu)
	v := mix(p.V0, p.V1, tv)
	return l.Surface.Point(u, v)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
