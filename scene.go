package main

import "math"

// Sphere is a rendered atom ball.
type Sphere struct {
	C     Vec3
	R     float64
	Col   Color
	Alpha float64
}

// Cylinder is a rendered bond stick (capped, between A and B).
type Cylinder struct {
	A, B  Vec3
	R     float64
	Col   Color
	Alpha float64
}

type Scene struct {
	Spheres   []Sphere
	Cylinders []Cylinder
}

const (
	stickRadius   = 0.13 // bond stick radius (Angstrom)
	ballScale     = 0.34 // atom ball radius = ballScale * vdw radius
	coordSegments = 9    // dash count for coordination bonds
)

// BuildScene expands a molecule into render primitives. Covalent bonds of
// order 2/3 become parallel offset sticks; aromatic bonds get a solid plus
// a dashed inner stick; coordination bonds become alternating two-tone
// dashed segments so they are never mistaken for plain single sticks.
func BuildScene(m *Molecule, fadeFrom Vec3, fadeDist float64) *Scene {
	s := &Scene{}
	for _, a := range m.Atoms {
		alpha := a.Alpha
		if fadeDist > 0 {
			if d := a.Pos.Dist(fadeFrom); d > fadeDist {
				alpha = minF(alpha, 0.18)
			}
		}
		s.Spheres = append(s.Spheres, Sphere{
			C:     a.Pos,
			R:     maxF(a.Elem.Rvdw*ballScale, 0.26),
			Col:   a.Elem.Color,
			Alpha: alpha,
		})
	}
	for _, b := range m.Bonds {
		if b.I < 0 || b.J < 0 || b.I >= len(m.Atoms) || b.J >= len(m.Atoms) {
			continue
		}
		pa, pb := m.Atoms[b.I].Pos, m.Atoms[b.J].Pos
		axis := pb.Sub(pa)
		if axis.Len() < 1e-6 {
			continue
		}
		if b.Coord {
			addCoordBond(s, pa, pb)
			continue
		}
		col := bondColor(m.Atoms[b.I], m.Atoms[b.J])
		switch b.Order {
		case 2:
			u, _ := OrthoBasis(axis)
			off := u.Scale(stickRadius * 1.15)
			s.addStick(pa.Add(off), pb.Add(off), col, 1)
			s.addStick(pa.Sub(off), pb.Sub(off), col, 1)
		case 3:
			u, v := OrthoBasis(axis)
			for k := 0; k < 3; k++ {
				ang := float64(k) * 2 * 3.141592653589793 / 3
				off := u.Scale(math.Cos(ang)).Add(v.Scale(math.Sin(ang))).Scale(stickRadius * 1.3)
				s.addStick(pa.Add(off), pb.Add(off), col, 1)
			}
		case 1.5:
			// Aromatic: one solid stick and one dashed stick side by side.
			u, _ := OrthoBasis(axis)
			off := u.Scale(stickRadius * 1.05)
			s.addStick(pa.Add(off), pb.Add(off), col, 1)
			addDashed(s, pa.Sub(off), pb.Sub(off), stickRadius*0.7,
				col.Lerp(RGB(1, 1, 1), 0.35), 7, 0.5)
		default:
			s.addStick(pa, pb, col, 1)
		}
	}
	return s
}

// addCoordBond renders a dative bond as alternating light/dark dashes.
func addCoordBond(s *Scene, a, b Vec3) {
	light := RGB(0.82, 0.84, 0.88)
	dark := RGB(0.30, 0.32, 0.38)
	for k := 0; k < coordSegments; k++ {
		t0 := float64(k) / coordSegments
		t1 := float64(k+1) / coordSegments
		// Leave a small gap between dashes.
		g0 := t0 + 0.5*(t1-t0)*0.16
		g1 := t1 - 0.5*(t1-t0)*0.16
		col := light
		if k%2 == 1 {
			col = dark
		}
		s.Cylinders = append(s.Cylinders, Cylinder{
			A: a.Lerp3(b, g0), B: a.Lerp3(b, g1),
			R: stickRadius * 0.95, Col: col, Alpha: 1,
		})
	}
}

// addDashed places n short sticks with gaps between a and b.
func addDashed(s *Scene, a, b Vec3, r float64, col Color, n int, duty float64) {
	for k := 0; k < n; k++ {
		t0 := float64(k) / float64(n)
		t1 := t0 + duty/float64(n)
		s.Cylinders = append(s.Cylinders, Cylinder{
			A: a.Lerp3(b, t0), B: a.Lerp3(b, t1),
			R: r, Col: col, Alpha: 1,
		})
	}
}

func (s *Scene) addStick(a, b Vec3, col Color, alpha float64) {
	s.Cylinders = append(s.Cylinders, Cylinder{A: a, B: b, R: stickRadius, Col: col, Alpha: alpha})
}

// bondColor blends the two endpoint element colors (split-stick look is
// approximated by the blend, which reads well at small stick radii).
func bondColor(a, b Atom) Color {
	return a.Elem.Color.Lerp(b.Elem.Color, 0.5).Lerp(RGB(1, 1, 1), 0.15)
}

// Lerp3 linearly interpolates between points a and b.
func (a Vec3) Lerp3(b Vec3, t float64) Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
