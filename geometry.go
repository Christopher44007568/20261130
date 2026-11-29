package main

import "math"

// Component identifies which solid a triangle belongs to.
type Component int

const (
	CompBoxTall Component = iota
	CompBoxMain
	CompCylinder
	CompCount
)

// Triangle is a single mesh face with a precomputed geometric normal.
type Triangle struct {
	V    [3]Vec3
	N    Vec3
	Comp Component
}

// Mesh holds all scene triangles plus per-component bounding boxes.
type Mesh struct {
	Tris []Triangle
	Box  [CompCount]AABB
}

func newMesh() *Mesh {
	m := &Mesh{Tris: make([]Triangle, 0, 256)}
	inf := math.Inf(1)
	for i := range m.Box {
		m.Box[i] = AABB{Min: Vec3{inf, inf, inf}, Max: Vec3{-inf, -inf, -inf}}
	}
	return m
}

func (m *Mesh) addTri(a, b, c Vec3, comp Component) {
	n := b.Sub(a).Cross(c.Sub(a)).Normalize()
	// Primitives are built from mixed windings; force every normal to point
	// away from the solid's centroid so ray back-face tests stay consistent.
	center := m.Box[comp].Min.Add(m.Box[comp].Max).Scale(0.5)
	faceCenter := a.Add(b).Add(c).Scale(1.0 / 3.0)
	if n.Dot(faceCenter.Sub(center)) < 0 {
		n = n.Scale(-1)
	}
	m.Tris = append(m.Tris, Triangle{V: [3]Vec3{a, b, c}, N: n, Comp: comp})
	for _, p := range []Vec3{a, b, c} {
		m.Box[comp] = m.Box[comp].Expand(p)
	}
}

func (m *Mesh) addQuad(a, b, c, d Vec3, comp Component) {
	m.addTri(a, b, c, comp)
	m.addTri(a, c, d, comp)
}

// addBox builds a tessellated axis-aligned box; subdivisions let temperature
// vary smoothly across a face instead of one value per large triangle.
func (m *Mesh) addBox(min, max Vec3, sub int, comp Component) {
	xs := linspace(min.X, max.X, sub)
	ys := linspace(min.Y, max.Y, sub)
	zs := linspace(min.Z, max.Z, sub)

	// Faces perpendicular to Z (front/back).
	for i := 0; i < sub; i++ {
		for j := 0; j < sub; j++ {
			m.addQuad(
				Vec3{xs[i], ys[j], max.Z}, Vec3{xs[i+1], ys[j], max.Z},
				Vec3{xs[i+1], ys[j+1], max.Z}, Vec3{xs[i], ys[j+1], max.Z}, comp)
			m.addQuad(
				Vec3{xs[i+1], ys[j], min.Z}, Vec3{xs[i], ys[j], min.Z},
				Vec3{xs[i], ys[j+1], min.Z}, Vec3{xs[i+1], ys[j+1], min.Z}, comp)
		}
	}
	// Faces perpendicular to X (left/right).
	for i := 0; i < sub; i++ {
		for j := 0; j < sub; j++ {
			m.addQuad(
				Vec3{min.X, ys[j], zs[i]}, Vec3{min.X, ys[j], zs[i+1]},
				Vec3{min.X, ys[j+1], zs[i+1]}, Vec3{min.X, ys[j+1], zs[i]}, comp)
			m.addQuad(
				Vec3{max.X, ys[j], zs[i+1]}, Vec3{max.X, ys[j], zs[i]},
				Vec3{max.X, ys[j+1], zs[i]}, Vec3{max.X, ys[j+1], zs[i+1]}, comp)
		}
	}
	// Faces perpendicular to Y (top/bottom).
	for i := 0; i < sub; i++ {
		for j := 0; j < sub; j++ {
			m.addQuad(
				Vec3{xs[i], min.Y, zs[j+1]}, Vec3{xs[i+1], min.Y, zs[j+1]},
				Vec3{xs[i+1], min.Y, zs[j]}, Vec3{xs[i], min.Y, zs[j]}, comp)
			m.addQuad(
				Vec3{xs[i], max.Y, zs[j]}, Vec3{xs[i+1], max.Y, zs[j]},
				Vec3{xs[i+1], max.Y, zs[j+1]}, Vec3{xs[i], max.Y, zs[j+1]}, comp)
		}
	}
}

// addCylinder builds a closed cylinder around the Y axis.
func (m *Mesh) addCylinder(center Vec3, radius, height float64, seg, rings int, comp Component) {
	y0 := center.Y - height/2
	y1 := center.Y + height/2
	ys := linspace(y0, y1, rings)

	point := func(segI, ringI int) Vec3 {
		a := 2 * math.Pi * float64(segI) / float64(seg)
		return Vec3{center.X + radius*math.Cos(a), ys[ringI], center.Z + radius*math.Sin(a)}
	}
	for i := 0; i < seg; i++ {
		for j := 0; j < rings; j++ {
			m.addQuad(point(i, j), point(i+1, j), point(i+1, j+1), point(i, j+1), comp)
		}
	}
	m.addDisk(center, radius, y1, seg, true, comp)
	m.addDisk(center, radius, y0, seg, false, comp)
}

// addDisk builds a cap as a small center fan plus concentric ring quads so
// temperature interpolation stays local instead of spanning the whole disk.
func (m *Mesh) addDisk(center Vec3, radius, y float64, seg int, top bool, comp Component) {
	c := Vec3{center.X, y, center.Z}
	ringR := []float64{radius * 0.18, radius * 0.45, radius * 0.72, radius}
	at := func(r, a float64) Vec3 {
		return Vec3{center.X + r*math.Cos(a), y, center.Z + r*math.Sin(a)}
	}
	for i := 0; i < seg; i++ {
		a0 := 2 * math.Pi * float64(i) / float64(seg)
		a1 := 2 * math.Pi * float64(i+1) / float64(seg)
		if top {
			m.addTri(c, at(ringR[0], a1), at(ringR[0], a0), comp)
		} else {
			m.addTri(c, at(ringR[0], a0), at(ringR[0], a1), comp)
		}
		for r := 1; r < len(ringR); r++ {
			r0, r1 := ringR[r-1], ringR[r]
			if top {
				m.addQuad(at(r0, a0), at(r0, a1), at(r1, a1), at(r1, a0), comp)
			} else {
				m.addQuad(at(r0, a1), at(r0, a0), at(r1, a0), at(r1, a1), comp)
			}
		}
	}
}

func linspace(a, b float64, n int) []float64 {
	out := make([]float64, n+1)
	for i := range out {
		out[i] = a + (b-a)*float64(i)/float64(n)
	}
	return out
}

// buildScene constructs the three-device scene used by every renderer.
func buildScene() *Mesh {
	m := newMesh()
	// Tall thin cabinet on the left.
	m.addBox(Vec3{-24, 0, -2}, Vec3{-16, 42, 4}, 8, CompBoxTall)
	// Main cabinet in the center.
	m.addBox(Vec3{-12, 0, -2}, Vec3{12, 30, 6}, 16, CompBoxMain)
	// Pump/can on the right.
	m.addCylinder(Vec3{20, 0, 2}, 7, 16, 64, 8, CompCylinder)
	return m
}
