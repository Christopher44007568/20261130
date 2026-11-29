package main

import "math"

// cosineHemisphere 返回法线 n 半球内余弦加权的方向与概率密度。
func cosineHemisphere(n Vec3, r *rng) (Vec3, float64) {
	r1 := r.Float()
	r2 := r.Float()
	phi := 2 * math.Pi * r1
	rz := math.Sqrt(r2)
	rr := math.Sqrt(1 - r2)
	local := Vec3{rr * math.Cos(phi), rr * math.Sin(phi), rz}
	return localToWorld(local, n), rz / math.Pi
}

// localToWorld 把以 +Z 为极轴的局部方向变换到以 n 为法线的世界坐标。
func localToWorld(d, n Vec3) Vec3 {
	ref := Vec3{0, 1, 0}
	if math.Abs(n.Y) > 0.95 {
		ref = Vec3{1, 0, 0}
	}
	t := n.Cross(ref).Normalize()
	b := n.Cross(t)
	return t.Scale(d.X).Add(b.Scale(d.Y)).Add(n.Scale(d.Z)).Normalize()
}

// roughReflect 对理想反射方向按粗糙度做微表面扰动，返回新方向。
func roughReflect(view, n Vec3, rough float64, r *rng) Vec3 {
	refl := view.Reflect(n)
	// 在反射方向周围按 rough^2 方差采样余弦瓣，rough=0 时退化为镜面。
	if rough <= 0 {
		return refl
	}
	sample, _ := cosineHemisphere(refl, r)
	return refl.Lerp(sample, rough*rough).Normalize()
}

// schlick 计算菲涅耳反射比例，f0 为垂直入射反射率。
func schlick(f0, cosTheta float64) float64 {
	x := 1 - clamp01(cosTheta)
	return f0 + (1-f0)*x*x*x*x*x
}

// lightSample 描述一次面积灯采样的几何结果。
type lightSample struct {
	point  Vec3
	normal Vec3
	pdf    float64
}

// sampleLight 按三角形面积加权在发光面板上均匀取点。
func sampleLight(m *Mesh, r *rng) (lightSample, Material) {
	if len(m.lightTris) == 0 {
		return lightSample{}, Material{}
	}
	// 累计面积后做轮盘选择，保证多光源扩展时仍然无偏。
	areas := make([]float64, len(m.lightTris))
	total := 0.0
	for i, k := range m.lightTris {
		areas[i] = triArea(m, k)
		total += areas[i]
	}
	pick := r.Float() * total
	chosen := 0
	for i, a := range areas {
		pick -= a
		if pick <= 0 {
			chosen = i
			break
		}
	}
	k := m.lightTris[chosen]
	tri := m.tris[k]
	a, b, c := m.verts[tri.a], m.verts[tri.b], m.verts[tri.c]
	su, sv := r.Float(), r.Float()
	if su+sv > 1 {
		su, sv = 1-su, 1-sv
	}
	point := a.Add(b.Sub(a).Scale(su)).Add(c.Sub(a).Scale(sv))
	normal := b.Sub(a).Cross(c.Sub(a)).Normalize()
	return lightSample{
		point:  point,
		normal: normal,
		pdf:    1 / total,
	}, m.mats[tri.mat]
}

func triArea(m *Mesh, k int) float64 {
	t := m.tris[k]
	e1 := m.verts[t.b].Sub(m.verts[t.a])
	e2 := m.verts[t.c].Sub(m.verts[t.a])
	return 0.5 * e1.Cross(e2).Len()
}
