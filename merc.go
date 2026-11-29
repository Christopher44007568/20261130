package main

import "math"

// Web 墨卡托投影与 XYZ 瓦片数学。
// 几何映射只依赖经纬度和缩放级别，与色标/图例完全无关，
// 因此更新图例不会引起雨带位置漂移。

const tileSize = 256

// 渲染区域：华东—东海—黄海一带（示意）
const (
	regionLonMin = 110.0
	regionLonMax = 128.0
	regionLatMin = 20.0
	regionLatMax = 40.0
)

// lonLatToGlobalPixel 将经纬度投影为某缩放级别下的全局像素坐标。
func lonLatToGlobalPixel(lon, lat float64, z int) (float64, float64) {
	n := float64(int64(1) << uint(z))
	x := (lon + 180.0) / 360.0 * n * tileSize
	s := math.Sin(lat * math.Pi / 180.0)
	y := (0.5 - math.Log((1+s)/(1-s))/(4*math.Pi)) * n * tileSize
	return x, y
}

// globalPixelToLonLat 是 lonLatToGlobalPixel 的逆变换。
func globalPixelToLonLat(x, y float64, z int) (float64, float64) {
	n := float64(int64(1) << uint(z))
	lon := x/(n*tileSize)*360.0 - 180.0
	lat := math.Atan(math.Sinh(math.Pi*(1-2*y/(n*tileSize)))) * 180.0 / math.Pi
	return lon, lat
}

// tileRange 返回覆盖渲染区域的瓦片下标范围（含端点）。
func tileRange(z int) (x0, y0, x1, y1 int) {
	fx0, fy0 := lonLatToGlobalPixel(regionLonMin, regionLatMax, z)
	fx1, fy1 := lonLatToGlobalPixel(regionLonMax, regionLatMin, z)
	x0 = int(math.Floor(fx0 / tileSize))
	y0 = int(math.Floor(fy0 / tileSize))
	x1 = int(math.Floor(fx1 / tileSize))
	y1 = int(math.Floor(fy1 / tileSize))
	return
}
