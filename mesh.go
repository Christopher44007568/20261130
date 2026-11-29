package main

import "math"

// tri 是一个由顶点索引构成的三角形，附带材质编号。
type tri struct {
	a, b, c int
	mat     int
}

type bbox struct {
	min, max Vec3
}

func (b bbox) extend(p Vec3) bbox {
	return bbox{min: b.min.Min(p), max: b.max.Max(p)}
}

func (b bbox) center() Vec3 {
	return b.min.Add(b.max).Scale(0.5)
}

// hit 采用 slab 测试，invDir 为方向分量倒数。
func (b bbox) hit(origin, invDir Vec3, tMax float64) bool {
	tmin := 0.0
	tmax := tMax
	for i := 0; i < 3; i++ {
		lo := (b.min.component(i) - origin.component(i)) * invDir.component(i)
		hi := (b.max.component(i) - origin.component(i)) * invDir.component(i)
		if lo > hi {
			lo, hi = hi, lo
		}
		if lo > tmin {
			tmin = lo
		}
		if hi < tmax {
			tmax = hi
		}
	}
	return tmax >= tmin
}

func (v Vec3) component(i int) float64 {
	switch i {
	case 0:
		return v.X
	case 1:
		return v.Y
	default:
		return v.Z
	}
}

// Mesh 汇总全部顶点、三角形、材质以及加速结构。
type Mesh struct {
	verts              []Vec3
	tris               []tri
	mats               []Material
	bvh                *BVH
	lightMaterialIndex int
	// lightTris 是发光三角形在 tris 中的下标，供直接光采样。
	lightTris []int
}

func NewMesh() *Mesh {
	return &Mesh{mats: []Material{}, lightMaterialIndex: -1}
}

func (m *Mesh) AddMaterial(mat Material) int {
	m.mats = append(m.mats, mat)
	return len(m.mats) - 1
}

func (m *Mesh) addVertex(v Vec3) int {
	m.verts = append(m.verts, v)
	return len(m.verts) - 1
}

func (m *Mesh) addTri(a, b, c, mat int) {
	m.tris = append(m.tris, tri{a, b, c, mat})
}

// addBox 以中心+尺寸生成轴对齐立方体的 12 个三角形。
func (m *Mesh) addBox(center, size Vec3, mat int) {
	h := size.Scale(0.5)
	base := len(m.verts)
	for i := 0; i < 8; i++ {
		sx := float64(1 - 2*(i&1))
		sy := float64(1 - 2*((i>>1)&1))
		sz := float64(1 - 2*((i>>2)&1))
		_ = i
		m.addVertex(center.Add(Vec3{sx * h.X, sy * h.Y, sz * h.Z}))
	}
	faces := [12][3]int{
		{0, 1, 3}, {0, 3, 2},
		{4, 6, 7}, {4, 7, 5},
		{0, 4, 5}, {0, 5, 1},
		{2, 3, 7}, {2, 7, 6},
		{1, 5, 7}, {1, 7, 3},
		{0, 2, 6}, {0, 6, 4},
	}
	for _, f := range faces {
		m.addTri(base+f[0], base+f[1], base+f[2], mat)
	}
}

// addCylinder 在 p0、p1 之间生成带端面的圆柱，seg 为圆周分段数。
func (m *Mesh) addCylinder(p0, p1 Vec3, radius float64, seg int, mat int) {
	axis := p1.Sub(p0)
	w := axis.Normalize()
	ref := Vec3{0, 1, 0}
	if math.Abs(w.Y) > 0.9 {
		ref = Vec3{1, 0, 0}
	}
	u := w.Cross(ref).Normalize()
	v := w.Cross(u).Normalize()
	ring := func(center Vec3) []int {
		idx := make([]int, seg)
		for i := 0; i < seg; i++ {
			ang := 2 * math.Pi * float64(i) / float64(seg)
			off := u.Scale(math.Cos(ang) * radius).Add(v.Scale(math.Sin(ang) * radius))
			idx[i] = m.addVertex(center.Add(off))
		}
		return idx
	}
	r0 := ring(p0)
	r1 := ring(p1)
	for i := 0; i < seg; i++ {
		j := (i + 1) % seg
		m.addTri(r0[i], r0[j], r1[j], mat)
		m.addTri(r0[i], r1[j], r1[i], mat)
	}
	c0 := m.addVertex(p0)
	c1 := m.addVertex(p1)
	for i := 0; i < seg; i++ {
		j := (i + 1) % seg
		m.addTri(c0, r0[j], r0[i], mat)
		m.addTri(c1, r1[i], r1[j], mat)
	}
}

// addQuad 按给定四点（顺时针）生成两个三角形，用于发光面板等。
func (m *Mesh) addQuad(p0, p1, p2, p3 Vec3, mat int) {
	base := len(m.verts)
	for _, p := range []Vec3{p0, p1, p2, p3} {
		m.addVertex(p)
	}
	m.addTri(base, base+2, base+1, mat)
	m.addTri(base, base+3, base+2, mat)
}
