package main

// Map geometry is authored at camera zoom 1.0 in the 300x225 design space.
// Every view scales these silhouettes around the same pivot, so the coastline
// and the land collision test remain consistent across zoom levels.
var mapPivot = Vec2{X: 149.5, Y: 112}

func buildPortMap() Land {
	mainland := Polygon{Points: []Vec2{
		{X: -20, Y: -20}, {X: 320, Y: -20}, {X: 320, Y: 66},
		{X: 202, Y: 66}, {X: 204, Y: 70}, {X: 205, Y: 78},
		{X: 205, Y: 85}, {X: 202, Y: 90}, {X: 198, Y: 94},
		{X: 193, Y: 100}, {X: 190, Y: 103}, {X: 184, Y: 103},
		{X: 184, Y: 98}, {X: 187, Y: 94}, {X: 192, Y: 90},
		{X: 195, Y: 86}, {X: 195, Y: 66}, {X: 195, Y: 44},
		{X: 104, Y: 44}, {X: 104, Y: 66}, {X: 104, Y: 76},
		{X: 103, Y: 81}, {X: 105, Y: 86}, {X: 109, Y: 91},
		{X: 111, Y: 95}, {X: 111, Y: 103}, {X: 106, Y: 104},
		{X: 102, Y: 100}, {X: 98, Y: 95}, {X: 95, Y: 89},
		{X: 94, Y: 82}, {X: 94, Y: 75}, {X: 96, Y: 68},
		{X: 96, Y: 66}, {X: -20, Y: 66},
	}}
	island := Polygon{Points: []Vec2{
		{X: 148, Y: 95}, {X: 155, Y: 96}, {X: 162, Y: 99},
		{X: 169, Y: 103}, {X: 172, Y: 108}, {X: 174, Y: 116},
		{X: 174, Y: 124}, {X: 171, Y: 128}, {X: 165, Y: 132},
		{X: 158, Y: 135}, {X: 151, Y: 137}, {X: 145, Y: 135},
		{X: 138, Y: 134}, {X: 133, Y: 131}, {X: 130, Y: 127},
		{X: 128, Y: 123}, {X: 127, Y: 118}, {X: 125, Y: 112},
		{X: 125, Y: 107}, {X: 128, Y: 102}, {X: 133, Y: 99},
		{X: 140, Y: 96},
	}}
	return Land{Polygons: []Polygon{mainland, island}}
}

// View is one level-of-detail camera. Spacing is the on-screen sample pitch;
// it grows as the camera zooms out so arrows never collapse into a black mat.
type View struct {
	Name    string
	Zoom    float64
	Spacing float64
}

func demoViews() []View {
	return []View{
		{Name: "l0", Zoom: 1.00, Spacing: 18},
		{Name: "l1", Zoom: 1.31, Spacing: 48},
		{Name: "l2", Zoom: 1.98, Spacing: 144},
	}
}

func (v View) project(p Vec2) Vec2 {
	d := p.Sub(mapPivot)
	return mapPivot.Add(d.Mul(v.Zoom))
}

func (v View) unproject(p Vec2) Vec2 {
	d := p.Sub(mapPivot)
	return mapPivot.Add(d.Mul(1 / v.Zoom))
}

func (v View) projectPolygon(p Polygon) []Vec2 {
	out := make([]Vec2, len(p.Points))
	for i, q := range p.Points {
		out[i] = v.project(q)
	}
	return out
}
