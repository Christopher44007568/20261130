package main

import "math"

// Vec3 is a point or vector in 3D space.
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Len() float64       { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

// Surface is a parametric sheet S(u,v) with u,v in [0,1].
// u runs along the scroll (reading direction), v across its width.
type Surface interface {
	Eval(u, v float64) Vec3
}

// ScrollSurface models the handscroll mounted over a gently curved
// support: a large cylinder blended with a low-frequency wave so the
// sheet stays developable (zero Gaussian curvature) and can be
// flattened isometrically.
type ScrollSurface struct {
	Radius   float64 // base cylinder radius
	ArcAngle float64 // total wrap angle in radians
	Width    float64 // scroll width (v direction, maps to Y)
	WaveAmp  float64 // radius modulation amplitude
	WaveFreq float64 // radius modulation frequency (cycles along u)
}

func NewScrollSurface() *ScrollSurface {
	return &ScrollSurface{
		Radius:   40,
		ArcAngle: 2.6,
		Width:    30,
		WaveAmp:  3.0,
		WaveFreq: 3.0,
	}
}

// Eval maps (u,v) to 3D. The surface is an extruded planar curve
// (a deformed cylinder), which is exactly developable.
func (s *ScrollSurface) Eval(u, v float64) Vec3 {
	theta := (u - 0.5) * s.ArcAngle
	r := s.Radius + s.WaveAmp*math.Sin(2*math.Pi*s.WaveFreq*u)
	return Vec3{
		X: r * math.Sin(theta),
		Y: (v - 0.5) * s.Width,
		Z: -r * math.Cos(theta),
	}
}

// Mesh is a regular grid sampled over the surface.
type Mesh struct {
	Surf   *ScrollSurface
	NU, NV int    // quads along u and v
	Points []Vec3 // (NU+1)*(NV+1) grid vertices, row-major over v
}

func BuildMesh(s *ScrollSurface, nu, nv int) *Mesh {
	m := &Mesh{Surf: s, NU: nu, NV: nv}
	m.Points = make([]Vec3, (nu+1)*(nv+1))
	for i := 0; i <= nu; i++ {
		for j := 0; j <= nv; j++ {
			u := float64(i) / float64(nu)
			v := float64(j) / float64(nv)
			m.Points[m.idx(i, j)] = s.Eval(u, v)
		}
	}
	return m
}

func (m *Mesh) idx(i, j int) int { return i*(m.NV+1) + j }

// At returns the grid vertex at column i, row j.
func (m *Mesh) At(i, j int) Vec3 { return m.Points[m.idx(i, j)] }

// Metric returns the first fundamental form coefficients (E,F,G) at
// (u,v) via central differences, used for stretch reporting.
func (s *ScrollSurface) Metric(u, v float64) (e, f, g float64) {
	const h = 1e-5
	su := s.Eval(u+h, v).Sub(s.Eval(u-h, v)).Scale(1 / (2 * h))
	sv := s.Eval(u, v+h).Sub(s.Eval(u, v-h)).Scale(1 / (2 * h))
	return su.Dot(su), su.Dot(sv), sv.Dot(sv)
}
