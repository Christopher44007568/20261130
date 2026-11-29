package main

import (
	"math"
)

type panelKind int

const (
	panelViewpoint panelKind = iota // 视点：地形 + 观测者
	panelVisible                    // 可见区
	panelShadow                     // 阴影区（遮蔽带）
)

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func lerpRGB(c1, c2 [3]uint8, t float64) [3]uint8 {
	return [3]uint8{
		uint8(lerp(float64(c1[0]), float64(c2[0]), t)),
		uint8(lerp(float64(c1[1]), float64(c2[1]), t)),
		uint8(lerp(float64(c1[2]), float64(c2[2]), t)),
	}
}

// hillshade 返回 [0,1] 的山体阴影系数，光源来自西北。
func hillshade(x, y float64) float64 {
	const e = 3.0
	dzdx := (Height(x+e, y) - Height(x-e, y)) / (2 * e)
	dzdy := (Height(x, y+e) - Height(x, y-e)) / (2 * e)
	// 法线 (-dzdx, -dzdy, 1)，光线 (-0.5, -0.6, 0.75) 归一化
	dot := -dzdx*-0.5 + -dzdy*-0.6 + 0.75
	norm := math.Sqrt(1+dzdx*dzdx+dzdy*dzdy) * math.Sqrt(0.25+0.36+0.5625)
	s := dot / norm
	if s < 0 {
		s = 0
	}
	return s
}

// terrainColor 高程分层设色 + 山体阴影。
func terrainColor(h float64) [3]uint8 {
	stops := []struct {
		h float64
		c [3]uint8
	}{
		{-30, [3]uint8{44, 78, 60}},
		{150, [3]uint8{74, 104, 62}},
		{450, [3]uint8{128, 116, 84}},
		{800, [3]uint8{150, 128, 108}},
		{1100, [3]uint8{226, 228, 234}},
	}
	c := stops[len(stops)-1].c
	for i := 0; i+1 < len(stops); i++ {
		if h < stops[i+1].h {
			t := (h - stops[i].h) / (stops[i+1].h - stops[i].h)
			if t < 0 {
				t = 0
			}
			c = lerpRGB(stops[i].c, stops[i+1].c, t)
			break
		}
	}
	return c
}

func scaleColor(c [3]uint8, k float64) [3]uint8 {
	clamp := func(v float64) uint8 {
		if v > 255 {
			return 255
		}
		if v < 0 {
			return 0
		}
		return uint8(v)
	}
	return [3]uint8{clamp(float64(c[0]) * k), clamp(float64(c[1]) * k), clamp(float64(c[2]) * k)}
}

// cellColor 计算世界点 (wx,wy) 在指定面板中的颜色。
func cellColor(v *Viewshed, wx, wy float64, p panelKind) [3]uint8 {
	h := Height(wx, wy)
	shade := 0.45 + 0.55*hillshade(wx, wy)
	switch p {
	case panelViewpoint:
		return scaleColor(terrainColor(h), shade)
	case panelVisible:
		if v.Visible(wx, wy) {
			g := uint8(120 + 100*shade)
			return [3]uint8{uint8(40 * shade), g, uint8(60 * shade)}
		}
		return scaleColor([3]uint8{52, 58, 76}, shade)
	case panelShadow:
		if depth := v.OcclusionDepth(wx, wy); depth > 0 {
			t := depth / 150
			if t > 1 {
				t = 1
			}
			return lerpRGB([3]uint8{70, 26, 34}, [3]uint8{235, 64, 52}, t)
		}
		return [3]uint8{20, 20, 26}
	}
	return [3]uint8{}
}
