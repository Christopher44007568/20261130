package main

import "math"

// bvhNode 使用独立的三角形下标数组 order，节点索引与三角形索引互不干扰。
type bvhNode struct {
	box         bbox
	left, right int32
	first, n    int32 // 叶子节点使用
}

type BVH struct {
	mesh  *Mesh
	nodes []bvhNode
	order []int
}

func (m *Mesh) triBox(k int) bbox {
	t := m.tris[k]
	b := bbox{min: m.verts[t.a], max: m.verts[t.a]}
	return b.extend(m.verts[t.b]).extend(m.verts[t.c])
}

func (m *Mesh) triCentroid(k int) Vec3 {
	t := m.tris[k]
	return m.verts[t.a].Add(m.verts[t.b]).Add(m.verts[t.c]).Scale(1.0 / 3.0)
}

// BuildBVH 以质心中点递归分块，叶子最多含 4 个三角形。
func (m *Mesh) BuildBVH() {
	b := &BVH{mesh: m}
	b.order = make([]int, len(m.tris))
	for i := range b.order {
		b.order[i] = i
	}
	b.build(0, len(b.order))
	m.bvh = b
	m.lightTris = m.lightTris[:0]
	lightMat := m.lightMaterialIndex
	for k, t := range m.tris {
		if lightMat >= 0 && t.mat == lightMat {
			m.lightTris = append(m.lightTris, k)
		}
	}
}

func (b *BVH) build(lo, hi int) int32 {
	box := b.mesh.triBox(b.order[lo])
	for _, k := range b.order[lo+1 : hi] {
		box = box.extend(b.mesh.triBox(k).min)
		box = box.extend(b.mesh.triBox(k).max)
	}
	ni := int32(len(b.nodes))
	b.nodes = append(b.nodes, bvhNode{box: box})
	n := hi - lo
	if n <= 4 {
		b.nodes[ni].first = int32(lo)
		b.nodes[ni].n = int32(n)
		return ni
	}
	ext := box.max.Sub(box.min)
	axis := 0
	if ext.Y > ext.X && ext.Y > ext.Z {
		axis = 1
	} else if ext.Z > ext.X {
		axis = 2
	}
	pivot := lo + partition(b.order[lo:hi], func(k int) bool {
		return b.mesh.triCentroid(k).component(axis) < box.center().component(axis)
	})
	if pivot == lo || pivot == hi {
		pivot = lo + n/2
	}
	left := b.build(lo, pivot)
	right := b.build(pivot, hi)
	b.nodes[ni].left, b.nodes[ni].right = left, right
	return ni
}

func partition(s []int, less func(int) bool) int {
	i := 0
	for j := len(s) - 1; i <= j; {
		if less(s[i]) {
			i++
		} else {
			s[i], s[j] = s[j], s[i]
			j--
		}
	}
	return i
}

// Intersect 遍历 BVH 求最近相交，未命中返回 false。
// skipTri >= 0 时忽略该三角形（用于阴影射线避免表面自遮挡）。
func (m *Mesh) Intersect(ray Ray) (HitRecord, bool) {
	return m.intersect(ray, -1)
}

func (m *Mesh) intersect(ray Ray, skipTri int) (HitRecord, bool) {
	inv := Vec3{
		1 / ray.Dir.X,
		1 / ray.Dir.Y,
		1 / ray.Dir.Z,
	}
	best := HitRecord{T: math.Inf(1)}
	hit := false
	stack := make([]int32, 0, 32)
	stack = append(stack, 0)
	for len(stack) > 0 {
		ni := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		node := m.bvh.nodes[ni]
		if !node.box.hit(ray.Origin, inv, best.T) {
			continue
		}
		if node.n > 0 {
			for q := node.first; q < node.first+node.n; q++ {
				triIdx := m.bvh.order[q]
				if triIdx == skipTri {
					continue
				}
				if rec, ok := m.hitTri(triIdx, ray, best.T); ok {
					best = rec
					hit = true
				}
			}
			continue
		}
		stack = append(stack, node.left, node.right)
	}
	return best, hit
}

// hitTri 使用 Möller–Trumbore 算法，命中距离小于 tMax 才接受。
func (m *Mesh) hitTri(k int, ray Ray, tMax float64) (HitRecord, bool) {
	t := m.tris[k]
	a, b, c := m.verts[t.a], m.verts[t.b], m.verts[t.c]
	edge1 := b.Sub(a)
	edge2 := c.Sub(a)
	h := ray.Dir.Cross(edge2)
	det := edge1.Dot(h)
	if math.Abs(det) < 1e-10 {
		return HitRecord{}, false
	}
	invDet := 1 / det
	s := ray.Origin.Sub(a)
	u := invDet * s.Dot(h)
	if u < 0 || u > 1 {
		return HitRecord{}, false
	}
	q := s.Cross(edge1)
	v := invDet * ray.Dir.Dot(q)
	if v < 0 || u+v > 1 {
		return HitRecord{}, false
	}
	tt := invDet * edge2.Dot(q)
	if tt < epsilon || tt >= tMax {
		return HitRecord{}, false
	}
	geomN := edge1.Cross(edge2).Normalize()
	front := ray.Dir.Dot(geomN) < 0
	return HitRecord{
		Point: ray.At(tt),
		// 保留几何法线（朝房间内），Front 标记射线命中的是正面还是背面。
		Normal: geomN,
		T:      tt,
		Mat:    t.mat,
		Front:  front,
		Tri:    k,
	}, true
}
