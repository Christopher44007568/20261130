package main

import "math"

// 地形为解析函数而非固定网格：任意坐标都能求高程，
// 因此视点移动、射线延伸都不会把远处山峰"剪没"。

type peak struct {
	x, y  float64 // 峰心 (m)
	h     float64 // 峰高 (m)
	sigma float64 // 高斯半径 (m)
}

// 场景中散布若干山峰，包含 5~8km 外的远峰，用于验证远距不裁剪。
var peaks = []peak{
	{0, 0, 620, 260},       // 主场主峰
	{900, 400, 540, 220},   //
	{-700, 900, 480, 200},  // 近邻山脊
	{1500, -800, 700, 300}, //
	{-1800, -600, 760, 340},
	{2600, 1800, 900, 380},
	{-3200, 2400, 860, 360},
	{4200, -2600, 1050, 420},  // 远峰
	{-5200, -3800, 1150, 460}, // 更远、更高
	{6800, 3200, 1250, 520},   // 最远最高，检验不裁剪
	{-7800, 1500, 980, 440},
	{2400, 6200, 880, 400},
	{-1500, -5600, 940, 380},
	{5600, -5600, 1020, 460},
}

var (
	baseAmp1 = 14.0 // 缓坡起伏振幅
	baseAmp2 = 6.0  // 细起伏振幅
)

// Height 返回世界坐标 (x,y) 处的地面高程 (m)。
func Height(x, y float64) float64 {
	h := baseAmp1*math.Sin(x*0.004)*math.Cos(y*0.0031) +
		baseAmp2*math.Sin(x*0.017+1.3)*math.Sin(y*0.013+0.7)
	for _, p := range peaks {
		dx, dy := x-p.x, y-p.y
		r2 := dx*dx + dy*dy
		cut := 16 * p.sigma * p.sigma // 4σ 之外贡献 < 0.04% 峰高
		if r2 < cut {
			h += p.h * math.Exp(-r2/(2*p.sigma*p.sigma))
		}
	}
	return h
}

// maxHeightBound 是地形高程的保守上界，用于射线提前终止：
// 当连最高可能地形都无法越过当前地平线仰角时，射线即可停止。
var maxHeightBound = func() float64 {
	sum := baseAmp1 + baseAmp2
	for _, p := range peaks {
		sum += p.h
	}
	return sum
}()
