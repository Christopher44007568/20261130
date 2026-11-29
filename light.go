package main

import "math"

// Patch is a small emitter/receiver element of a parent segment.
type Patch struct {
	Mid  Vec2
	N    Vec2
	A, B Vec2
	Rho  float64
	Emit float64
	Kind SegKind
	Seg  int
	Lum  float64 // solved exit luminance (relative, sky = 1)
}

// buildPatches subdivides every segment into pieces of at most size.
func buildPatches(segs []Segment, size float64) []Patch {
	var out []Patch
	for i, s := range segs {
		n := int(math.Ceil(s.Len() / size))
		if n < 1 {
			n = 1
		}
		for k := 0; k < n; k++ {
			t0 := float64(k) / float64(n)
			t1 := float64(k+1) / float64(n)
			a := s.A.Add(s.B.Sub(s.A).Scale(t0))
			b := s.A.Add(s.B.Sub(s.A).Scale(t1))
			out = append(out, Patch{
				Mid:  a.Add(b).Scale(0.5),
				N:    s.Normal(),
				A:    a,
				B:    b,
				Rho:  s.Rho,
				Emit: s.Emit,
				Kind: s.Kind,
				Seg:  i,
			})
		}
	}
	return out
}

// pointSegFactor is the 2D (flatland) form factor from a differential
// point with normal n to a finite segment ab: the fraction of the
// cosine-weighted angular hemisphere subtended by the segment.
func pointSegFactor(p, n, a, b Vec2) float64 {
	t := Vec2{n.Y, -n.X}
	phi := func(q Vec2) float64 {
		r := q.Sub(p)
		return math.Atan2(r.Dot(t), r.Dot(n))
	}
	p1, p2 := phi(a), phi(b)
	if p1 > p2 {
		p1, p2 = p2, p1
	}
	lo := math.Max(p1, -math.Pi/2)
	hi := math.Min(p2, math.Pi/2)
	if hi <= lo {
		return 0
	}
	return (math.Sin(hi) - math.Sin(lo)) / 2
}

// formMatrix computes patch-to-patch form factors with visibility.
func formMatrix(patches []Patch, segs []Segment) [][]float64 {
	n := len(patches)
	F := make([][]float64, n)
	for i := range F {
		F[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		pi := patches[i]
		src := pi.Mid.Add(pi.N.Scale(1e-4))
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			pj := patches[j]
			if pj.Seg == pi.Seg {
				continue
			}
			// mutual facing test
			d := pj.Mid.Sub(pi.Mid)
			if d.Dot(pi.N) <= 0 || d.Scale(-1).Dot(pj.N) <= 0 {
				continue
			}
			f := pointSegFactor(pi.Mid, pi.N, pj.A, pj.B)
			if f <= 0 {
				continue
			}
			dst := pj.Mid.Add(pj.N.Scale(1e-4))
			if occluded(src, dst, segs, pi.Seg, pj.Seg) {
				continue
			}
			F[i][j] = f
		}
	}
	return F
}

// solve runs Jacobi iteration for B = E + rho * F * B.
func solve(patches []Patch, F [][]float64, iters int) {
	n := len(patches)
	cur := make([]float64, n)
	next := make([]float64, n)
	for i, p := range patches {
		cur[i] = p.Emit
	}
	for it := 0; it < iters; it++ {
		for i := 0; i < n; i++ {
			acc := patches[i].Emit
			row := F[i]
			for j := 0; j < n; j++ {
				if row[j] != 0 {
					acc += patches[i].Rho * row[j] * cur[j]
				}
			}
			next[i] = acc
		}
		cur, next = next, cur
	}
	for i := range patches {
		patches[i].Lum = cur[i]
	}
}

// irradiance gathers luminance at point p with normal n from all patches.
func irradiance(p, n Vec2, patches []Patch, segs []Segment) float64 {
	var e float64
	src := p.Add(n.Scale(1e-4))
	for j := range patches {
		pj := &patches[j]
		d := pj.Mid.Sub(p)
		if d.Dot(n) <= 0 || d.Scale(-1).Dot(pj.N) <= 0 {
			continue
		}
		f := pointSegFactor(p, n, pj.A, pj.B)
		if f <= 0 {
			continue
		}
		dst := pj.Mid.Add(pj.N.Scale(1e-4))
		if occluded(src, dst, segs, -1, pj.Seg) {
			continue
		}
		e += f * pj.Lum
	}
	return e
}
