package main

import (
	"encoding/json"
	"os"
)

type exportVec3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type exportLine struct {
	Index     int          `json:"index"`
	Arc       float64      `json:"arc"`
	Parameter float64      `json:"parameter"`
	NodeCount int          `json:"nodeCount"`
	Points    []exportVec3 `json:"points,omitempty"`
}

type exportPanel struct {
	ID         string         `json:"id"`
	Column     int            `json:"column"`
	Row        int            `json:"row"`
	U0         float64        `json:"u0"`
	U1         float64        `json:"u1"`
	V0         float64        `json:"v0"`
	V1         float64        `json:"v1"`
	Corners    []exportVec3   `json:"surfaceCorners"`
	SampleGrid [][]exportVec3 `json:"surfaceSamples"`
}

type exportNode struct {
	Column int        `json:"column"`
	Row    int        `json:"row"`
	Point  exportVec3 `json:"point"`
	Normal exportVec3 `json:"normal"`
}

type exportLayout struct {
	Surface struct {
		Type       string  `json:"type"`
		Width      float64 `json:"width"`
		Height     float64 `json:"height"`
		TotalArc   float64 `json:"totalArc"`
		Definition string  `json:"definition"`
	} `json:"surface"`
	Grid struct {
		Columns      int     `json:"columns"`
		Rows         int     `json:"rows"`
		PanelWidth   float64 `json:"nominalPanelWidth"`
		PanelHeight  float64 `json:"nominalPanelHeight"`
		MullionWidth float64 `json:"mullionWidth"`
		MullionGap   float64 `json:"mullionGap"`
		TransomWidth float64 `json:"transomWidth"`
		TransomGap   float64 `json:"transomGap"`
	} `json:"grid"`
	Columns []exportLine  `json:"verticalGridLines"`
	Rows    []exportLine  `json:"horizontalGridLines"`
	Nodes   []exportNode  `json:"nodes"`
	Panels  []exportPanel `json:"panels"`
}

func toExport(p Vec3) exportVec3 {
	return exportVec3{X: p.X, Y: p.Y, Z: p.Z}
}

func writeLayout(path string, l *GridLayout) error {
	data := exportLayout{}
	data.Surface.Type = "vertical_extrusion_sine_profile"
	data.Surface.Width = l.Surface.Width
	data.Surface.Height = l.Surface.Height
	data.Surface.TotalArc = l.Surface.TotalArc()
	data.Surface.Definition = "x=W*(u-0.5); y=H*v; z=1.18*sin(2pi*(0.84u+0.06))+0.36*sin(2pi*(1.93u+0.29))"
	data.Grid.Columns = l.Columns
	data.Grid.Rows = l.Rows
	data.Grid.PanelWidth = l.NominalPanelW
	data.Grid.PanelHeight = l.NominalPanelH
	data.Grid.MullionWidth = l.MullionWidth
	data.Grid.MullionGap = l.MullionGap
	data.Grid.TransomWidth = l.TransomWidth
	data.Grid.TransomGap = l.TransomGap

	for i, u := range l.ULines {
		line := exportLine{Index: i, Arc: l.BoundaryArc[i], Parameter: u, NodeCount: l.Rows + 1}
		for j := 0; j <= l.Rows; j++ {
			line.Points = append(line.Points, toExport(l.Node(i, j)))
		}
		data.Columns = append(data.Columns, line)
	}
	for j, v := range l.VLines {
		line := exportLine{Index: j, Arc: v * l.Surface.Height, Parameter: v, NodeCount: l.Columns + 1}
		for i := 0; i <= l.Columns; i++ {
			line.Points = append(line.Points, toExport(l.Node(i, j)))
		}
		data.Rows = append(data.Rows, line)
	}
	for j := 0; j <= l.Rows; j++ {
		for i := 0; i <= l.Columns; i++ {
			data.Nodes = append(data.Nodes, exportNode{
				Column: i, Row: j, Point: toExport(l.Node(i, j)),
				Normal: toExport(l.NodeNormal(i, j)),
			})
		}
	}
	for _, p := range l.Panels {
		ep := exportPanel{
			ID: pID(p.Column, p.Row), Column: p.Column, Row: p.Row,
			U0: p.U0, U1: p.U1, V0: p.V0, V1: p.V1,
		}
		for _, c := range [][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
			ep.Corners = append(ep.Corners, toExport(l.PanelPoint(p, c[0], c[1])))
		}
		for iv := 0; iv <= 2; iv++ {
			var row []exportVec3
			for iu := 0; iu <= 2; iu++ {
				row = append(row, toExport(l.PanelPoint(p, float64(iu)/2, float64(iv)/2)))
			}
			ep.SampleGrid = append(ep.SampleGrid, row)
		}
		data.Panels = append(data.Panels, ep)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func pID(column, row int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if column < len(letters) {
		return string(letters[column]) + "-" + itoa(row+1)
	}
	return "C" + itoa(column+1) + "-" + itoa(row+1)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	buf := [12]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
