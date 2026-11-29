package main

import "image/color"

// 离散色阶：每 5 dBZ 一档，强回波区继续细分为
// 红(50/55) -> 品红(60/65) -> 白(70+)，避免连续色阶或截断
// 把 >=50 dBZ 全部压成同一个红块。
//
// 色标是 dBZ -> RGBA 的纯函数，不参与任何几何计算。

type colorBin struct {
	minDBZ float64
	rgba   color.RGBA
}

var bins = []colorBin{
	{5, color.RGBA{0x04, 0xe9, 0xe7, 0xff}},
	{10, color.RGBA{0x01, 0x9f, 0xf4, 0xff}},
	{15, color.RGBA{0x03, 0x00, 0xf4, 0xff}},
	{20, color.RGBA{0x02, 0xfd, 0x02, 0xff}},
	{25, color.RGBA{0x01, 0xc5, 0x01, 0xff}},
	{30, color.RGBA{0x00, 0x8e, 0x00, 0xff}},
	{35, color.RGBA{0xfd, 0xf8, 0x02, 0xff}},
	{40, color.RGBA{0xe5, 0xbc, 0x00, 0xff}},
	{45, color.RGBA{0xfd, 0x95, 0x00, 0xff}},
	{50, color.RGBA{0xfd, 0x00, 0x00, 0xff}},
	{55, color.RGBA{0xd4, 0x00, 0x00, 0xff}},
	{60, color.RGBA{0xf8, 0x00, 0xfd, 0xff}},
	{65, color.RGBA{0x98, 0x54, 0xc6, 0xff}},
	{70, color.RGBA{0xfd, 0xfd, 0xfd, 0xff}},
}

// overlayAlpha 是雷达回波叠加到底图上的不透明度（半透明叠加）。
const overlayAlpha = 0.70

// colorForDBZ 返回某反射率值对应的离散档颜色；ok=false 表示无回波。
func colorForDBZ(dbz float64) (color.RGBA, bool) {
	if dbz < bins[0].minDBZ {
		return color.RGBA{}, false
	}
	c := bins[0].rgba
	for _, b := range bins {
		if dbz >= b.minDBZ {
			c = b.rgba
		}
	}
	return c, true
}

// blend 按 alpha 将前景色混合到背景色上。
func blend(fg, bg color.RGBA, alpha float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(fg.R)*alpha + float64(bg.R)*(1-alpha)),
		G: uint8(float64(fg.G)*alpha + float64(bg.G)*(1-alpha)),
		B: uint8(float64(fg.B)*alpha + float64(bg.B)*(1-alpha)),
		A: 0xff,
	}
}
