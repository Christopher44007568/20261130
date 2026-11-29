package bim

import (
	"math"

	"regtool/internal/geom"
)

// Triangle is a renderable facet with one (flat-shaded) color.
type Triangle struct {
	V     [3]geom.Vec3
	Color [3]float64
}

// Mesh triangulates all solids. Cylinders use 16 side segments and capped
// ends; boxes use 12 triangles.
func (m *Model) Mesh() []Triangle {
	var out []Triangle
	for _, pr := range m.Primitives {
		if pr.Kind == KindBox {
			out = append(out, boxMesh(pr)...)
		} else {
			out = append(out, cylinderMesh(pr, 16)...)
		}
	}
	return out
}

func boxMesh(p *Primitive) []Triangle {
	lo, hi := p.Min, p.Max
	v := [8]geom.Vec3{
		{X: lo.X, Y: lo.Y, Z: lo.Z}, {X: hi.X, Y: lo.Y, Z: lo.Z}, {X: hi.X, Y: hi.Y, Z: lo.Z}, {X: lo.X, Y: hi.Y, Z: lo.Z},
		{X: lo.X, Y: lo.Y, Z: hi.Z}, {X: hi.X, Y: lo.Y, Z: hi.Z}, {X: hi.X, Y: hi.Y, Z: hi.Z}, {X: lo.X, Y: hi.Y, Z: hi.Z},
	}
	faces := [6][4]int{
		{0, 3, 2, 1}, // bottom -Z
		{4, 5, 6, 7}, // top +Z
		{0, 1, 5, 4}, // -Y
		{2, 3, 7, 6}, // +Y
		{1, 2, 6, 5}, // +X
		{0, 4, 7, 3}, // -X
	}
	shade := [6]float64{0.62, 0.95, 0.75, 0.75, 0.82, 0.82}
	var tris []Triangle
	for fi, f := range faces {
		c := p.Color
		col := [3]float64{c[0] * shade[fi], c[1] * shade[fi], c[2] * shade[fi]}
		tris = append(tris,
			Triangle{V: [3]geom.Vec3{v[f[0]], v[f[1]], v[f[2]]}, Color: col},
			Triangle{V: [3]geom.Vec3{v[f[0]], v[f[2]], v[f[3]]}, Color: col},
		)
	}
	return tris
}

func cylinderMesh(p *Primitive, seg int) []Triangle {
	axis := geom.Vec3{}
	axis = axis.Set(p.Axis, 1)
	u := geom.Vec3{}
	u = u.Set((p.Axis+1)%3, 1)
	v := geom.Vec3{}
	v = v.Set((p.Axis+2)%3, 1)

	ring := func(center geom.Vec3) []geom.Vec3 {
		pts := make([]geom.Vec3, seg)
		for i := 0; i < seg; i++ {
			a := float64(i) * 2 * math.Pi / float64(seg)
			pts[i] = center.Add(u.Scale(math.Cos(a) * p.Radius)).Add(v.Scale(math.Sin(a) * p.Radius))
		}
		return pts
	}
	c0 := p.Center.Add(axis.Scale(-p.HalfLen))
	c1 := p.Center.Add(axis.Scale(p.HalfLen))
	r0, r1 := ring(c0), ring(c1)

	var tris []Triangle
	for i := 0; i < seg; i++ {
		j := (i + 1) % seg
		shade := 0.72 + 0.22*math.Cos(float64(i)*2*math.Pi/float64(seg))
		col := [3]float64{p.Color[0] * shade, p.Color[1] * shade, p.Color[2] * shade}
		tris = append(tris,
			Triangle{V: [3]geom.Vec3{r0[i], r1[i], r1[j]}, Color: col},
			Triangle{V: [3]geom.Vec3{r0[i], r1[j], r0[j]}, Color: col},
		)
		// End caps.
		capCol := [3]float64{p.Color[0] * 0.6, p.Color[1] * 0.6, p.Color[2] * 0.6}
		tris = append(tris,
			Triangle{V: [3]geom.Vec3{c0, r0[j], r0[i]}, Color: capCol},
			Triangle{V: [3]geom.Vec3{c1, r1[i], r1[j]}, Color: capCol},
		)
	}
	return tris
}
