package main

import (
	"math"
)

const (
	sunDiskSamples = 14
	sunAngularRad  = 0.018
	shadowMapRes   = 640
	shadowExtent   = 24.0
)

type shadowMap struct {
	Depth  []float64
	U, W   Vec3
	Center Vec3
}

type shadowSet struct {
	Maps []shadowMap
	Dir  Vec3
}

func buildShadowSet(scene *Scene, sun SunPosition) *shadowSet {
	baseU, baseV := sunBasis(sun.Dir)
	directions := make([]Vec3, sunDiskSamples)
	for i := 0; i < sunDiskSamples; i++ {
		r := math.Sqrt((float64(i)+0.5)/sunDiskSamples) * sunAngularRad
		a := 2*math.Pi*float64(i)/sunDiskSamples + 0.43
		offsU := math.Cos(a) * r
		offsV := math.Sin(a) * r
		directions[i] = sun.Dir.Add(baseU.Scale(offsU)).
			Add(baseV.Scale(offsV)).Unit()
	}

	center := V(0, 3.0, 0)
	set := &shadowSet{Dir: sun.Dir, Maps: make([]shadowMap, len(directions))}
	for i, dir := range directions {
		m := buildShadowMap(scene.Opaque, dir, center, shadowMapRes)
		set.Maps[i] = m
	}
	return set
}

func buildShadowMap(tris []Triangle, dir, center Vec3, res int) shadowMap {
	u, _ := sunBasis(dir)
	depth := make([]float64, res*res)
	for i := range depth {
		depth[i] = math.Inf(-1)
	}
	m := shadowMap{Depth: depth, U: u, W: dir, Center: center}
	for _, tri := range tris {
		if tri.Mat == matGround || tri.Mat == matGlass {
			continue
		}
		project := func(p Vec3) (float64, float64, float64, bool) {
			q := p.Sub(center)
			su := (q.Dot(u) + shadowExtent) / (2 * shadowExtent) * float64(res)
			sv := (q.Dot(m.V()) + shadowExtent) / (2 * shadowExtent) * float64(res)
			ok := su >= -1 && sv >= -1 && su <= float64(res)+1 && sv <= float64(res)+1
			return su, sv, p.Dot(dir), ok
		}
		ax, ay, ad, oka := project(tri.A)
		bx, by, bd, okb := project(tri.B)
		cx, cy, cd, okc := project(tri.C)
		if !oka && !okb && !okc {
			continue
		}
		rasterShadowTri(m, ax, ay, ad, bx, by, bd, cx, cy, cd)
	}
	return m
}

func (m shadowMap) V() Vec3 {
	return m.W.Cross(m.U).Unit()
}

func rasterShadowTri(m shadowMap, ax, ay, ad, bx, by, bd, cx, cy, cd float64) {
	area := edge2(ax, ay, bx, by, cx, cy)
	if math.Abs(area) < 1e-9 {
		return
	}
	res := int(math.Sqrt(float64(len(m.Depth))))
	minX := maxInt(0, int(math.Floor(math.Min(ax, math.Min(bx, cx)))))
	maxX := minInt(res-1, int(math.Ceil(math.Max(ax, math.Max(bx, cx)))))
	minY := maxInt(0, int(math.Floor(math.Min(ay, math.Min(by, cy)))))
	maxY := minInt(res-1, int(math.Ceil(math.Max(ay, math.Max(by, cy)))))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge2(bx, by, cx, cy, px, py) / area
			w1 := edge2(cx, cy, ax, ay, px, py) / area
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			d := w0*ad + w1*bd + w2*cd
			idx := y*res + x
			if d > m.Depth[idx] {
				m.Depth[idx] = d
			}
		}
	}
}

func sunBasis(dir Vec3) (Vec3, Vec3) {
	u := V(0, 1, 0).Cross(dir).Unit()
	if u.Len() < 1e-5 {
		u = V(1, 0, 0)
	}
	v := dir.Cross(u).Unit()
	return u, v
}

func (s *shadowSet) Visibility(p Vec3) float64 {
	if s == nil {
		return 1
	}
	lit := 0
	for i := range s.Maps {
		m := &s.Maps[i]
		q := p.Sub(m.Center)
		su := (q.Dot(m.U) + shadowExtent) / (2 * shadowExtent) * shadowMapRes
		sv := (q.Dot(m.V()) + shadowExtent) / (2 * shadowExtent) * shadowMapRes
		tx := int(math.Floor(su))
		ty := int(math.Floor(sv))
		if tx < 0 || ty < 0 || tx >= shadowMapRes || ty >= shadowMapRes {
			lit++
			continue
		}
		if m.Depth[ty*shadowMapRes+tx] <= p.Dot(m.W)+0.035 {
			lit++
		}
	}
	return float64(lit) / float64(len(s.Maps))
}
