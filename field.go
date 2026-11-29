package main

import "math"

// 合成雷达反射率场：一条东移的弯曲锋面雨带 + 嵌入的强对流核 +
// 层状云背景 + 海上孤立单体。t 为时间片序号（每片 10 分钟）。
// 场在经纬度空间中定义，渲染时按投影采样，几何与色标解耦。

type convectiveCore struct {
	lat0  float64 // 初始纬度
	peak  float64 // 峰值 dBZ
	width float64 // 高斯宽度（度）
	drift float64 // 相对雨带的经向偏移（度）
}

var cores = []convectiveCore{
	{24.5, 62, 0.45, 0.0},
	{27.0, 66, 0.40, 0.3},
	{30.0, 58, 0.55, -0.2},
	{33.5, 63, 0.45, 0.1},
}

// bandCenter 返回雨带轴线在给定纬度和时间片下的经度。
func bandCenter(lat, t float64) float64 {
	curve := 0.030 * (lat - 28.0) * (lat - 28.0)
	return 118.0 + 0.35*t + curve
}

// reflectivity 计算经纬度点在时间片 t 的反射率（dBZ）。
func reflectivity(lon, lat, t float64) float64 {
	// 锋面雨带：沿轴线的高斯剖面
	d := lon - bandCenter(lat, t)
	band := 42.0 * math.Exp(-(d*d)/(2*0.55*0.55))

	// 嵌入雨带的强对流核（随雨带一起东移，互不漂移）
	core := 0.0
	for _, c := range cores {
		clat := c.lat0 + 0.06*t*math.Sin(c.lat0)
		clon := bandCenter(clat, t) + c.drift
		dd := (lon-clon)*(lon-clon) + (lat-clat)*(lat-clat)
		if v := c.peak * math.Exp(-dd/(2*c.width*c.width)); v > core {
			core = v
		}
	}

	// 雨带后方的层状云弱回波区
	dt := lon - (bandCenter(lat, t) - 1.6)
	strat := 22.0 * math.Exp(-(dt*dt)/(2*1.1*1.1))

	// 海上孤立单体（生命周期随时间起伏）
	od := (lon-124.5)*(lon-124.5) + (lat-26.0)*(lat-26.0)
	pulse := 0.5 + 0.5*math.Sin(0.9*t)
	cell := (30.0 + 25.0*pulse) * math.Exp(-od/(2*0.6*0.6))

	v := math.Max(math.Max(band, core), math.Max(strat, cell))
	v += speckle(lon, lat)
	return v
}

// speckle 是确定性的弱噪声（地物杂波质感），不随时间变化。
func speckle(lon, lat float64) float64 {
	ix := int(math.Floor(lon * 8))
	iy := int(math.Floor(lat * 8))
	h := uint32(ix*374761393+iy*668265263) ^ 0x9e3779b9
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h%1000)/1000.0*3.0 - 1.5
}
