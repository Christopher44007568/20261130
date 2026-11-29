package main

import "math"

// WavySurface is a vertical extrusion of a smooth horizontal plan curve.
// Every point of the facade, including the two rails of every glass panel,
// is sampled from this one analytic surface.
type WavySurface struct {
	Width, Height float64
	arc           []arcSample
	totalArc      float64
}

type arcSample struct {
	U, S float64
}

func NewWavySurface() *WavySurface {
	s := &WavySurface{
		Width:  18.0,
		Height: 10.8,
	}
	const samples = 4096
	s.arc = make([]arcSample, samples+1)
	prev := s.Point(0, 0)
	s.arc[0] = arcSample{U: 0, S: 0}
	for i := 1; i <= samples; i++ {
		u := float64(i) / samples
		p := s.Point(u, 0)
		s.totalArc += p.Sub(prev).Len()
		s.arc[i] = arcSample{U: u, S: s.totalArc}
		prev = p
	}
	return s
}

// Point maps design parameters to the physical facade. v is vertical.
func (s *WavySurface) Point(u, v float64) Vec3 {
	u = clamp(u, 0, 1)
	return Vec3{
		X: s.Width * (u - 0.5),
		Y: s.Height * clamp(v, 0, 1),
		Z: 1.18*math.Sin(2*math.Pi*(0.84*u+0.06)) +
			0.36*math.Sin(2*math.Pi*(1.93*u+0.29)),
	}
}

func (s *WavySurface) TangentU(u, v float64) Vec3 {
	const du = 1e-5
	u0 := clamp(u-du, 0, 1)
	u1 := clamp(u+du, 0, 1)
	return s.Point(u1, v).Sub(s.Point(u0, v)).Normalize()
}

func (s *WavySurface) Normal(u, v float64) Vec3 {
	t := s.TangentU(u, v)
	up := Vec3{Y: 1}
	return t.Cross(up).Normalize()
}

func (s *WavySurface) Frame(u, v float64) (point, tangent, normal Vec3) {
	return s.Point(u, v), s.TangentU(u, v), s.Normal(u, v)
}

func (s *WavySurface) ArcAtU(u float64) float64 {
	u = clamp(u, 0, 1)
	x := u * float64(len(s.arc)-1)
	i := int(math.Floor(x))
	if i >= len(s.arc)-1 {
		return s.totalArc
	}
	f := x - float64(i)
	return mix(s.arc[i].S, s.arc[i+1].S, f)
}

func (s *WavySurface) UAtArc(distance float64) float64 {
	distance = clamp(distance, 0, s.totalArc)
	lo, hi := 0, len(s.arc)-1
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if s.arc[mid].S < distance {
			lo = mid
		} else {
			hi = mid
		}
	}
	a, b := s.arc[lo], s.arc[hi]
	if b.S-a.S < 1e-12 {
		return b.U
	}
	t := (distance - a.S) / (b.S - a.S)
	return mix(a.U, b.U, t)
}

func (s *WavySurface) TotalArc() float64 {
	return s.totalArc
}
