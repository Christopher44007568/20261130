package main

import "math"

// Plane is a section plane: point P, unit normal N pointing toward the
// KEPT half-space. The removed half-space is what the cut face faces,
// so cap normals are -N (outward, toward the viewer of the section).
type Plane struct {
	P Vec3
	N Vec3
}

func (pl Plane) dist(v Vec3) float64 { return v.Sub(pl.P).Dot(pl.N) }

// clipTri clips one triangle against the kept half-space, returning
// 0..2 triangles and the intersection segment endpoints (if any).
func clipTri(t Tri, pl Plane) ([]Tri, [2]Vec3, bool) {
	pts := [3]Vec3{t.A, t.B, t.C}
	d := [3]float64{pl.dist(t.A), pl.dist(t.B), pl.dist(t.C)}
	var in []Vec3
	var seg []Vec3
	for i := 0; i < 3; i++ {
		j := (i + 1) % 3
		if d[i] >= 0 {
			in = append(in, pts[i])
		}
		if (d[i] >= 0) != (d[j] >= 0) {
			tt := d[i] / (d[i] - d[j])
			ip := pts[i].Add(pts[j].Sub(pts[i]).Scale(tt))
			in = append(in, ip)
			seg = append(seg, ip)
		}
	}
	var out []Tri
	if len(in) == 3 {
		out = []Tri{{A: in[0], B: in[1], C: in[2], Color: t.Color}}
	} else if len(in) == 4 {
		out = []Tri{
			{A: in[0], B: in[1], C: in[2], Color: t.Color},
			{A: in[0], B: in[2], C: in[3], Color: t.Color},
		}
	}
	if len(seg) == 2 {
		return out, [2]Vec3{seg[0], seg[1]}, true
	}
	return out, [2]Vec3{}, false
}

// capPolygon builds the convex cross-section polygon of a box solid on
// the plane, triangulated as a fan, with normals facing the REMOVED side
// (-pl.N) so section inner surfaces read correctly from the cut side.
// cutU/cutV give planar coordinates for hatching.
func capPolygon(s Solid, pl Plane, col RGB) []Tri {
	c := s.boxCorners()
	var pts []Vec3
	for _, e := range boxEdges() {
		a, b := c[e[0]], c[e[1]]
		da, db := pl.dist(a), pl.dist(b)
		if (da >= 0) == (db >= 0) {
			continue
		}
		tt := da / (da - db)
		p := a.Add(b.Sub(a).Scale(tt))
		dup := false
		for _, q := range pts {
			if q.Sub(p).Len() < 1e-9 {
				dup = true
				break
			}
		}
		if !dup {
			pts = append(pts, p)
		}
	}
	if len(pts) < 3 {
		return nil
	}
	// plane basis
	n := pl.N
	u := n.Cross(Vec3{0, 0, 1})
	if u.Len() < 1e-6 {
		u = n.Cross(Vec3{0, 1, 0})
	}
	u = u.Norm()
	v := n.Cross(u).Norm()
	cen := Vec3{}
	for _, p := range pts {
		cen = cen.Add(p)
	}
	cen = cen.Scale(1 / float64(len(pts)))
	type ap struct {
		p   Vec3
		ang float64
	}
	aps := make([]ap, len(pts))
	for i, p := range pts {
		r := p.Sub(cen)
		aps[i] = ap{p, math.Atan2(r.Dot(v), r.Dot(u))}
	}
	// insertion sort by angle (few points)
	for i := 1; i < len(aps); i++ {
		for j := i; j > 0 && aps[j].ang < aps[j-1].ang; j-- {
			aps[j], aps[j-1] = aps[j-1], aps[j]
		}
	}
	// winding: normal must be -N (toward removed side / viewer)
	// CCW around +N in (u,v) gives +N; reverse for -N.
	uv := func(p Vec3) (float64, float64) {
		r := p.Sub(pl.P)
		return r.Dot(u), r.Dot(v)
	}
	out := make([]Tri, 0, len(aps)-2)
	for i := 1; i+1 < len(aps); i++ {
		t := Tri{A: aps[0].p, B: aps[i+1].p, C: aps[i].p, Color: col, Cut: true}
		ua, va := uv(t.A)
		ub, vb := uv(t.B)
		uc, vc := uv(t.C)
		t.CutU = [3]float64{ua, ub, uc}
		t.CutV = [3]float64{va, vb, vc}
		out = append(out, t)
	}
	return out
}

// SectionResult holds the kept geometry plus the cut cap faces.
type SectionResult struct {
	Kept []Tri
	Caps []Tri
}

// cutColor is the solid fill used under the hatch on cut faces.
var cutColor = RGB{0.55, 0.48, 0.44}

// Section clips all solids against the plane. Solids fully on the removed
// side are dropped entirely, so they can never cast shadows later.
func Section(solids []Solid, pl Plane) SectionResult {
	var res SectionResult
	for _, s := range solids {
		// quick reject: all 8 corners on removed side
		allOut := true
		for _, c := range s.boxCorners() {
			if pl.dist(c) >= 0 {
				allOut = false
				break
			}
		}
		if allOut {
			continue
		}
		for _, t := range s.tris() {
			clipped, _, _ := clipTri(t, pl)
			res.Kept = append(res.Kept, clipped...)
		}
		res.Caps = append(res.Caps, capPolygon(s, pl, cutColor)...)
	}
	return res
}
