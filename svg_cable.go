package main

import (
	"math"
	"sort"
)

type renderedTriangle struct {
	pts   [3]Projected
	fill  string
	depth float64
}

func (sv sceneView) drawCableSolid(s *svgCanvas, path *CablePath, mesh *TubeMesh, minR float64) {
	projected := make([]Projected, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		projected[i] = sv.cam.Project(v.P)
	}
	lightDir := V(-0.35, -0.65, 0.72).Normalize()
	tris := make([]renderedTriangle, 0, len(mesh.Triangles))
	for _, t := range mesh.Triangles {
		a, b, c := mesh.Vertices[t.I], mesh.Vertices[t.J], mesh.Vertices[t.K]
		pa, pb, pc := projected[t.I], projected[t.J], projected[t.K]
		if !pa.OK || !pb.OK || !pc.OK {
			continue
		}
		normal := a.N.Add(b.N).Add(c.N)
		if normal.Len() < 1e-9 {
			normal = b.P.Sub(a.P).Cross(c.P.Sub(a.P))
		}
		normal = normal.Normalize()
		center := a.P.Add(b.P).Add(c.P).Mul(1.0 / 3.0)
		toEye := sv.cam.Eye.Sub(center).Normalize()
		if normal.Dot(toEye) <= 0.015 {
			continue
		}
		diffuse := math.Max(0, normal.Dot(lightDir))
		heat := clamp01(t.Heat)
		fill := heatColor(heat).Shade(0.18+0.82*diffuse, 0.48)
		tris = append(tris, renderedTriangle{
			pts: [3]Projected{pa, pb, pc}, fill: fill,
			depth: (pa.Depth + pb.Depth + pc.Depth) / 3,
		})
	}
	sort.Slice(tris, func(i, j int) bool { return tris[i].depth > tris[j].depth })
	s.printf(`<g clip-path="url(#cableClip)" shape-rendering="geometricPrecision">`)
	for _, t := range tris {
		s.polygon(t.pts[:], t.fill, t.fill, 0.32, 1)
	}
	s.printf(`</g>`)

	// A small tag follows the rendered body and doubles as the path readout.
	tagAt := path.Samples[len(path.Samples)*58/100]
	pt := sv.cam.Project(tagAt.P)
	if pt.OK {
		x, y := pt.X+18, pt.Y-24
		if x > 665 {
			x = pt.X - 118
		}
		s.printf(`<g>`)
		s.rect(x, y, 100, 30, 7, "#0b1820", "#456675", 1, 0.92)
		s.text(x+10, y+13, 10, 700, "#e8f4f7", "start", "W12-HV")
		s.monoText(x+10, y+24, 8, "#8eb0bd", "start", "SPLINE TUBE")
		s.printf(`</g>`)
	}

}
