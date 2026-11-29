package main

import (
	"fmt"
	"sort"
)

type sceneView struct {
	scene CabinetScene
	cam   Camera
}

func boxCorners(min, max Vec3) [8]Vec3 {
	return [8]Vec3{
		V(min.X, min.Y, min.Z), V(max.X, min.Y, min.Z),
		V(max.X, max.Y, min.Z), V(min.X, max.Y, min.Z),
		V(min.X, min.Y, max.Z), V(max.X, min.Y, max.Z),
		V(max.X, max.Y, max.Z), V(min.X, max.Y, max.Z),
	}
}

var boxFaces = [6][4]int{
	{0, 3, 2, 1}, {4, 5, 6, 7}, {0, 1, 5, 4},
	{3, 7, 6, 2}, {1, 2, 6, 5}, {0, 4, 7, 3},
}

func (sv sceneView) drawBoxFaces(s *svgCanvas, min, max Vec3, fill, stroke string, opacity float64) {
	corners := boxCorners(min, max)
	projected := make([]Projected, 8)
	for i, c := range corners {
		projected[i] = sv.cam.Project(c)
	}
	type face struct {
		pts   []Projected
		depth float64
	}
	var faces []face
	for _, idx := range boxFaces {
		pts := []Projected{projected[idx[0]], projected[idx[1]], projected[idx[2]], projected[idx[3]]}
		ok, depth := true, 0.0
		for _, p := range pts {
			ok = ok && p.OK
			depth += p.Depth
		}
		if ok {
			faces = append(faces, face{pts: pts, depth: depth / 4})
		}
	}
	sort.Slice(faces, func(i, j int) bool { return faces[i].depth > faces[j].depth })
	for _, f := range faces {
		s.polygon(f.pts, fill, stroke, 1.1, opacity)
	}
}

func (sv sceneView) drawBoxEdges(s *svgCanvas, min, max Vec3, stroke string, width, opacity float64, dashed bool) {
	corners := boxCorners(min, max)
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	for _, e := range edges {
		a := sv.cam.Project(corners[e[0]])
		b := sv.cam.Project(corners[e[1]])
		if !a.OK || !b.OK {
			continue
		}
		if dashed {
			s.dashedLine(a.X, a.Y, b.X, b.Y, stroke, width, opacity)
		} else {
			s.line(a.X, a.Y, b.X, b.Y, stroke, width, opacity)
		}
	}
}

func (sv sceneView) drawBase(s *svgCanvas) {
	sc := sv.scene
	// Back-wall and floor grid establish scale without relying on a graphics API.
	for x := sc.BoundsMin.X; x <= sc.BoundsMax.X+1e-9; x += 0.08 {
		a := sv.cam.Project(V(x, sc.BoundsMax.Y, sc.BoundsMin.Z))
		b := sv.cam.Project(V(x, sc.BoundsMax.Y, sc.BoundsMax.Z))
		if a.OK && b.OK {
			s.line(a.X, a.Y, b.X, b.Y, "#28414f", 1, 0.45)
		}
	}
	for z := sc.BoundsMin.Z; z <= sc.BoundsMax.Z+1e-9; z += 0.08 {
		a := sv.cam.Project(V(sc.BoundsMin.X, sc.BoundsMax.Y, z))
		b := sv.cam.Project(V(sc.BoundsMax.X, sc.BoundsMax.Y, z))
		if a.OK && b.OK {
			s.line(a.X, a.Y, b.X, b.Y, "#28414f", 1, 0.45)
		}
	}
	for y := sc.BoundsMin.Y; y <= sc.BoundsMax.Y+1e-9; y += 0.08 {
		a := sv.cam.Project(V(sc.BoundsMin.X, y, sc.BoundsMin.Z))
		b := sv.cam.Project(V(sc.BoundsMax.X, y, sc.BoundsMin.Z))
		if a.OK && b.OK {
			s.line(a.X, a.Y, b.X, b.Y, "#1f3744", 1, 0.5)
		}
	}

	sv.drawBoxEdges(s, sc.BoundsMin, sc.BoundsMax, "#466578", 1.3, 0.8, false)
	for _, c := range sc.Components {
		sv.drawBoxFaces(s, c.Min, c.Max, c.Color, "#58798b", 0.36)
		sv.drawBoxEdges(s, c.Min, c.Max, "#6d91a4", 1, 0.75, false)
		label := sv.cam.Project(V((c.Min.X+c.Max.X)/2, (c.Min.Y+c.Max.Y)/2, c.Max.Z+0.025))
		if label.OK {
			s.text(label.X, label.Y, 10, 700, "#a9c1cb", "middle", c.Name)
		}
	}
	for _, b := range sc.Boxes {
		sv.drawBoxFaces(s, b.Min, b.Max, "#462b33", "#c76a78", 0.14)
		sv.drawBoxEdges(s, b.Min, b.Max, "#d97986", 1.1, 0.85, true)
		label := sv.cam.Project(V((b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2, b.Max.Z+0.02))
		if label.OK {
			s.monoText(label.X, label.Y, 8, "#d98a95", "middle", b.Name)
		}
	}

	for _, h := range sc.Harnesses {
		pts := make([]Projected, 0, len(h.Points))
		ok := true
		depth := 0.0
		for _, p := range h.Points {
			pp := sv.cam.Project(p)
			ok = ok && pp.OK
			pts = append(pts, pp)
			depth += pp.Depth
		}
		if !ok || len(pts) < 2 {
			continue
		}
		depth /= float64(len(pts))
		width := h.Radius * 2 * sv.cam.FocalLen / depth
		if width < 3 {
			width = 3
		}
		s.polyline(pts, "#0b141a", width+3.2, 0.8)
		s.polyline(pts, h.Color, width, 0.92)
		s.polyline(pts, "#ffffff", width*0.22, 0.30)
		mid := pts[len(pts)/2]
		s.monoText(mid.X+6, mid.Y-6, 8, h.Color, "start", h.Name)
	}

	for _, id := range sc.PortOrder {
		p := sc.Ports[id]
		pp := sv.cam.Project(p.Position)
		if !pp.OK {
			continue
		}
		tip := sv.cam.Project(p.Position.Add(p.Axis.Normalize().Mul(0.065)))
		if tip.OK {
			s.dashedLine(pp.X, pp.Y, tip.X, tip.Y, "#7ed6f2", 1.2, 0.85)
		}
		s.circle(pp.X, pp.Y, 8, "#0c1920", "#86d7ee", 2, 1)
		s.circle(pp.X, pp.Y, 2.6, "#86d7ee", "#86d7ee", 0.5, 1)
		anchor := "start"
		tx := pp.X + 12
		if p.Position.X > 0 {
			anchor = "end"
			tx = pp.X - 12
		}
		s.text(tx, pp.Y-8, 10, 700, "#d8edf3", anchor, "PORT "+p.ID)
	}

	frame := fmt.Sprintf("CABINET  %.0f x %.0f x %.0f mm",
		(sc.BoundsMax.X-sc.BoundsMin.X)*1000,
		(sc.BoundsMax.Y-sc.BoundsMin.Y)*1000,
		(sc.BoundsMax.Z-sc.BoundsMin.Z)*1000)
	s.monoText(34, 684, 9, "#5c7a87", "start", frame)
}
