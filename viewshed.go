package main

import (
	"math"
	"sort"
)

// Band 表示沿某条射线被遮蔽的距离区间 [Start, End)（米）。
type Band struct {
	Start, End float64
}

// hstep 记录地平线的一次抬升：从距离 d 起，地平线仰角正切为 tan。
// 地平线随距离单调不减，因此每条射线是一串阶梯。
type hstep struct {
	d, tan float64
}

type ray struct {
	steps []hstep
	bands []Band
	final float64 // 射线末端的地平线仰角 (rad)
}

// tanAt 返回距离 d 处（仅考虑比 d 更近的地形）的地平线仰角正切。
func (r *ray) tanAt(d float64) float64 {
	i := sort.Search(len(r.steps), func(i int) bool { return r.steps[i].d > d })
	if i == 0 {
		return math.Inf(-1)
	}
	return r.steps[i-1].tan
}

// Viewshed 保存一次视域分析的结果。
type Viewshed struct {
	Ox, Oy  float64   // 视点位置 (m)
	Oz      float64   // 视点高程 = 地面 + 观测高度 (m)
	Eye     float64   // 观测高度 (m)
	Rays    int       // 射线（方位）数量
	Horizon []float64 // 每个方位的地平线仰角 (rad)，即地平线线
	rays    []ray
}

// maxRayDist 是安全上限；正常情况下射线靠"上界不可逾越"条件提前终止，
// 该上限远高于场景中任何有意义的山峰距离，不会裁剪远峰。
const maxRayDist = 60000.0

// ComputeViewshed 从 (ox,oy) 站立、观测高度 eye 处做全向射线采样。
// 步长随距离几何增长（近密远疏），保证近处山脊分辨率与远处山峰不遗漏。
func ComputeViewshed(ox, oy, eye float64, rays int) *Viewshed {
	v := &Viewshed{
		Ox: ox, Oy: oy, Eye: eye, Rays: rays,
		Oz:      Height(ox, oy) + eye,
		Horizon: make([]float64, rays),
		rays:    make([]ray, rays),
	}
	for i := 0; i < rays; i++ {
		az := 2 * math.Pi * float64(i) / float64(rays)
		dx, dy := math.Cos(az), math.Sin(az)
		r := &v.rays[i]

		tanMax := math.Inf(-1) // 当前地平线仰角的正切
		inShadow := false
		bandStart := 0.0

		d := 1.0
		for d < maxRayDist {
			z := Height(ox+dx*d, oy+dy*d)
			tan := (z - v.Oz) / d
			if tan > tanMax {
				tanMax = tan // 刷新地平线
				r.steps = append(r.steps, hstep{d, tan})
				if inShadow {
					r.bands = append(r.bands, Band{bandStart, d})
					inShadow = false
				}
			} else if !inShadow && d > 2 {
				inShadow, bandStart = true, d
			}
			// 提前终止：最高可能地形也无法越过当前地平线，
			// 远处再不会有新峰改变结果 —— 但不会误裁真正可见的远峰。
			if (maxHeightBound-v.Oz)/d <= tanMax {
				break
			}
			d += math.Max(1.0, d*0.008)
		}
		if inShadow {
			r.bands = append(r.bands, Band{bandStart, d})
		}
		r.final = math.Atan(tanMax)
		v.Horizon[i] = r.final
	}
	return v
}

// horizonAt 按方位角与距离插值地平线仰角（只计入比 d 更近的地形）。
func (v *Viewshed) horizonAt(az, d float64) float64 {
	if az < 0 {
		az += 2 * math.Pi
	}
	f := az / (2 * math.Pi) * float64(v.Rays)
	i0 := int(f) % v.Rays
	i1 := (i0 + 1) % v.Rays
	t := f - math.Floor(f)
	h0 := math.Atan(v.rays[i0].tanAt(d))
	h1 := math.Atan(v.rays[i1].tanAt(d))
	return h0*(1-t) + h1*t
}

// Visible 判断世界点 (x,y) 的地面是否可见。
func (v *Viewshed) Visible(x, y float64) bool {
	dx, dy := x-v.Ox, y-v.Oy
	d := math.Hypot(dx, dy)
	if d < 1 {
		return true
	}
	ang := math.Atan2(Height(x, y)-v.Oz, d)
	return ang >= v.horizonAt(math.Atan2(dy, dx), d)-1e-4
}

// OcclusionDepth 返回遮蔽深度 (m)：地平线视线高出该点地面的量。
// 可见点返回 <= 0。
func (v *Viewshed) OcclusionDepth(x, y float64) float64 {
	dx, dy := x-v.Ox, y-v.Oy
	d := math.Hypot(dx, dy)
	if d < 1 {
		return 0
	}
	h := v.horizonAt(math.Atan2(dy, dx), d)
	return d*math.Tan(h) - (Height(x, y) - v.Oz)
}

// Bands 返回指定方位的遮蔽带序列（测试与调试用）。
func (v *Viewshed) Bands(az float64) []Band {
	i := int(az/(2*math.Pi)*float64(v.Rays)+0.5) % v.Rays
	return v.rays[i].bands
}
