package main

import "math"

type Scene struct {
	Triangles []Triangle
}

func (s *Scene) addTriangle(a, b, c Vertex, mat Material) {
	normal := b.P.Sub(a.P).Cross(c.P.Sub(a.P))
	if normal.Len() < 1e-10 {
		return
	}
	if mat.Kind != matGlass {
		n := normal.Normalize()
		a.N, b.N, c.N = n, n, n
	}
	s.Triangles = append(s.Triangles, Triangle{
		V: [3]Vertex{a, b, c},
		M: mat,
	})
}

func (s *Scene) addQuad(a, b, c, d Vertex, mat Material) {
	s.addTriangle(a, b, c, mat)
	s.addTriangle(a, c, d, mat)
}

func glassMaterial(panel int, cell [4]float64) Material {
	return Material{
		Kind:      matGlass,
		Base:      srgb(36, 53, 59),
		Panel:     panel,
		Cell:      cell,
		Roughness: 0.06,
	}
}

func metalMaterial(roughness float64) Material {
	return Material{
		Kind:      matMetal,
		Base:      srgb(144, 154, 160),
		Roughness: roughness,
	}
}

func jointMaterial() Material {
	return Material{
		Kind:      matJoint,
		Base:      srgb(87, 96, 102),
		Roughness: 0.24,
	}
}

func BuildScene(layout *GridLayout) *Scene {
	s := &Scene{}
	s.addGlass(layout)
	s.addMullions(layout)
	s.addTransoms(layout)
	s.addNodes(layout)
	return s
}

func (s *Scene) addGlass(l *GridLayout) {
	for panelIndex, p := range l.Panels {
		useg := max(5, int(math.Ceil((p.U1-p.U0)*l.Surface.TotalArc()/0.22)))
		vseg := max(3, int(math.Ceil((p.V1-p.V0)*l.Surface.Height/0.30)))
		mat := glassMaterial(panelIndex+1, [4]float64{p.U0, p.U1, p.V0, p.V1})
		for iv := 0; iv < vseg; iv++ {
			for iu := 0; iu < useg; iu++ {
				tu0 := float64(iu) / float64(useg)
				tu1 := float64(iu+1) / float64(useg)
				tv0 := float64(iv) / float64(vseg)
				tv1 := float64(iv+1) / float64(vseg)
				a := glassVertex(l, p, tu0, tv0)
				b := glassVertex(l, p, tu1, tv0)
				c := glassVertex(l, p, tu1, tv1)
				d := glassVertex(l, p, tu0, tv1)
				s.addQuad(a, b, c, d, mat)
			}
		}
	}
}

func glassVertex(l *GridLayout, p Panel, tu, tv float64) Vertex {
	u := mix(p.U0, p.U1, tu)
	v := mix(p.V0, p.V1, tv)
	return Vertex{
		P: l.Surface.Point(u, v),
		N: l.Surface.Normal(u, v),
		U: u,
		V: v,
	}
}

func mullionSection(halfWidth float64) []Vec2 {
	w := halfWidth
	const bevel = 0.012
	return []Vec2{
		{X: -w, Y: -0.018},
		{X: -w, Y: 0.075},
		{X: -w + bevel, Y: 0.086},
		{X: w - bevel, Y: 0.086},
		{X: w, Y: 0.075},
		{X: w, Y: -0.018},
	}
}

func transomSection(halfHeight float64) []Vec2 {
	h := halfHeight
	const bevel = 0.010
	return []Vec2{
		{X: -h, Y: -0.016},
		{X: -h, Y: 0.059},
		{X: -h + bevel, Y: 0.070},
		{X: h - bevel, Y: 0.070},
		{X: h, Y: 0.059},
		{X: h, Y: -0.016},
	}
}

func makeRing(center, axisA, axisB Vec3, section []Vec2) []Vertex {
	ring := make([]Vertex, len(section))
	for i, p := range section {
		ring[i] = Vertex{
			P: center.Add(axisA.Mul(p.X)).Add(axisB.Mul(p.Y)),
			N: axisB,
		}
	}
	return ring
}

func (s *Scene) addRibbon(rings [][]Vertex, mat Material) {
	for i := 0; i+1 < len(rings); i++ {
		a, b := rings[i], rings[i+1]
		for j := range a {
			k := (j + 1) % len(a)
			s.addQuad(a[j], a[k], b[k], b[j], mat)
		}
	}
}

func (s *Scene) addCap(ring []Vertex, center Vec3, mat Material) {
	c := Vertex{P: center, N: Vec3{Y: 1}}
	for i := range ring {
		s.addTriangle(c, ring[i], ring[(i+1)%len(ring)], mat)
	}
}

func (s *Scene) addMullions(l *GridLayout) {
	mat := metalMaterial(0.22)
	sec := mullionSection(l.MullionWidth / 2)
	const segments = 20
	for i := 0; i <= l.Columns; i++ {
		u := l.ULines[i]
		rings := make([][]Vertex, 0, segments+1)
		for j := 0; j <= segments; j++ {
			v := float64(j) / segments
			p, tangent, normal := l.Surface.Frame(u, v)
			rings = append(rings, makeRing(p, tangent, normal, sec))
		}
		s.addRibbon(rings, mat)
		s.addCap(rings[0], l.Surface.Point(u, 0), mat)
		s.addCap(rings[len(rings)-1], l.Surface.Point(u, 1), mat)
	}
}

func (s *Scene) addTransoms(l *GridLayout) {
	mat := metalMaterial(0.27)
	sec := transomSection(l.TransomWidth / 2)
	const segments = 110
	up := Vec3{Y: 1}
	for j := 0; j <= l.Rows; j++ {
		v := l.VLines[j]
		rings := make([][]Vertex, 0, segments+1)
		for i := 0; i <= segments; i++ {
			u := float64(i) / segments
			p, _, normal := l.Surface.Frame(u, v)
			rings = append(rings, makeRing(p, up, normal, sec))
		}
		s.addRibbon(rings, mat)
		s.addCap(rings[0], l.Surface.Point(0, v), mat)
		s.addCap(rings[len(rings)-1], l.Surface.Point(1, v), mat)
	}
}

func (s *Scene) addNodes(l *GridLayout) {
	plate := jointMaterial()
	accent := metalMaterial(0.12)
	for j := 0; j <= l.Rows; j++ {
		for i := 0; i <= l.Columns; i++ {
			p := l.Node(i, j)
			tangent := l.Surface.TangentU(l.ULines[i], l.VLines[j])
			normal := l.NodeNormal(i, j)
			up := Vec3{Y: 1}
			center := p.Add(normal.Mul(0.103))

			s.addOrientedBox(p.Add(normal.Mul(0.091)), tangent, up, normal,
				0.142, 0.012, 0.012, plate)
			s.addOrientedBox(p.Add(normal.Mul(0.091)), tangent, up, normal,
				0.012, 0.142, 0.012, plate)
			s.addCylinder(center.Add(normal.Mul(-0.010)), tangent, up, normal,
				0.091, 0.016, 24, accent)
			s.addCylinder(center, tangent, up, normal, 0.078, 0.029, 24, accent)
			s.addCylinder(center.Add(normal.Mul(0.020)), tangent, up, normal,
				0.043, 0.011, 18, plate)
		}
	}
}

func (s *Scene) addCylinder(center, tangent, up, axis Vec3, radius, thickness float64, segments int, mat Material) {
	ringAt := func(offset float64) []Vertex {
		c := center.Add(axis.Mul(offset))
		ring := make([]Vertex, segments)
		for i := 0; i < segments; i++ {
			a := 2 * math.Pi * float64(i) / float64(segments)
			ring[i] = Vertex{
				P: c.Add(tangent.Mul(math.Cos(a) * radius)).
					Add(up.Mul(math.Sin(a) * radius)),
				N: axis,
			}
		}
		return ring
	}
	back := ringAt(-thickness / 2)
	front := ringAt(thickness / 2)
	s.addRibbon([][]Vertex{back, front}, mat)
	s.addCap(front, center.Add(axis.Mul(thickness/2)), mat)
	s.addCap(back, center.Add(axis.Mul(-thickness/2)), mat)
}

func (s *Scene) addOrientedBox(center, a, b, c Vec3, ha, hb, hc float64, mat Material) {
	corners := [8]Vertex{}
	for i := 0; i < 8; i++ {
		sa := -1.0
		if i&1 != 0 {
			sa = 1
		}
		sb := -1.0
		if i&2 != 0 {
			sb = 1
		}
		sc := -1.0
		if i&4 != 0 {
			sc = 1
		}
		corners[i] = Vertex{
			P: center.Add(a.Mul(sa * ha)).Add(b.Mul(sb * hb)).Add(c.Mul(sc * hc)),
			N: c,
		}
	}
	faces := [6][4]int{
		{0, 1, 3, 2}, {4, 6, 7, 5},
		{0, 4, 5, 1}, {2, 3, 7, 6},
		{0, 2, 6, 4}, {1, 5, 7, 3},
	}
	for _, f := range faces {
		s.addQuad(corners[f[0]], corners[f[1]], corners[f[2]], corners[f[3]], mat)
	}
}
