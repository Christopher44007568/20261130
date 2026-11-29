package main

import "math"

const maxBounces = 5

// pathResult 分别保存直接光与间接光，支持输出“仅间接光”视图。
type pathResult struct {
	direct   Vec3
	indirect Vec3
}

// offsetPoint 沿法线与射线方向共同偏移，避免掠射角下重新进入薄盒墙体。
func offsetPoint(p, n, d Vec3) Vec3 {
	along := epsilon + epsilon*math.Abs(d.Dot(n))
	return p.Add(n.Scale(along)).Add(d.Scale(epsilon))
}

// tracePath 运行一条路径：
//   - 首次可见面积灯计入 direct（避免漏光）；
//   - 每个漫反射命中点做一次 NEE 直接光采样，计入 direct；
//   - 其余弹射（墙面/挑台底面/地面反弹、金属反射）计入 indirect。
func tracePath(m *Mesh, ray Ray, r *rng) pathResult {
	res := pathResult{}
	throughput := Vec3{1, 1, 1}
	for bounce := 0; bounce <= maxBounces; bounce++ {
		rec, ok := m.Intersect(ray)
		if !ok {
			break
		}
		mat := m.mats[rec.Mat]
		// 发光面仅正面（朝下）发射；俯视从上方看到的背面不发光，
		// 从而灯座呈现为灰色面板而非纯白。
		if mat.Emission.Len2() > 0 {
			if rec.Front {
				if bounce == 0 {
					res.direct = res.direct.Add(throughput.Mul(mat.Emission))
				} else {
					res.indirect = res.indirect.Add(throughput.Mul(mat.Emission))
				}
				break
			}
			// 背面：当作中灰灯座，继续走漫反射着色。
			mat = Material{Kind: kindLambert, Tex: texNone, Base: Vec3{0.62, 0.61, 0.6}, Rough: 0.6}
		}
		// 金属导体：按基色吸收、按粗糙度扩散反射瓣，全部属于间接反弹。
		if mat.Kind == kindMetal {
			reflDir := roughReflect(ray.Dir, rec.Normal, mat.Rough, r)
			if reflDir.Dot(rec.Normal) <= 0 {
				break
			}
			throughput = throughput.Mul(albedoAt(mat, rec.Point, rec.Normal))
			ray = Ray{Origin: offsetPoint(rec.Point, rec.Normal, reflDir), Dir: reflDir}
			if bounce >= 3 {
				if r.Float() > 0.75 {
					break
				}
				throughput = throughput.Scale(1 / 0.75)
			}
			continue
		}

		// 漫反射表面：NEE 直接光，首跳记 direct，弹射后记 indirect。
		albedo := albedoAt(mat, rec.Point, rec.Normal)
		direct := estimateDirect(m, rec, albedo, r)
		if bounce == 0 {
			res.direct = res.direct.Add(throughput.Mul(direct))
		} else {
			res.indirect = res.indirect.Add(throughput.Mul(direct))
		}

		nd, _ := cosineHemisphere(rec.Normal, r)
		throughput = throughput.Mul(albedo)
		ray = Ray{Origin: offsetPoint(rec.Point, rec.Normal, nd), Dir: nd}
		if bounce >= 3 {
			survive := clamp01(throughput.Luminance() * 1.4)
			survive = math.Max(survive, 0.25)
			if r.Float() > survive {
				break
			}
			throughput = throughput.Scale(1 / survive)
		}
	}
	return res
}

// estimateDirect 对面积灯做一次显式采样（NEE），被遮挡即生成软阴影。
func estimateDirect(m *Mesh, rec HitRecord, albedo Vec3, r *rng) Vec3 {
	if len(m.lightTris) == 0 {
		return Vec3{}
	}
	ls, lmat := sampleLight(m, r)
	toLight := ls.point.Sub(rec.Point)
	dist := toLight.Len()
	wi := toLight.Scale(1 / dist)
	cosSurface := wi.Dot(rec.Normal)
	cosLight := wi.Neg().Dot(ls.normal)
	if cosSurface <= 0 || cosLight <= 0 {
		return Vec3{}
	}
	shadowRay := Ray{Origin: offsetPoint(rec.Point, rec.Normal, wi), Dir: wi}
	if blocker, ok := m.intersect(shadowRay, rec.Tri); ok && blocker.T < dist-2*epsilon {
		// 命中的若正是发光面，则光线成功到达；其余物体（栏杆、柱、挑台）
		// 在此截断灯光，面积灯采样自然形成柔和半影。
		if m.mats[blocker.Mat].Emission.Len2() == 0 {
			return Vec3{}
		}
	}
	pdf := ls.pdf
	pdfW := pdf * dist * dist / cosLight
	return albedo.Mul(lmat.Emission).Scale(cosSurface / (math.Pi * pdfW))
}
