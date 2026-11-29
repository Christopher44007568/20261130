package museum

// paintMiddle 绘制中景建筑层 z=5.5：
// 柱廊 + 檐部 + 弧形山花 + 透视地面。柱间留出大开口，
// 保证后方壁画在整段相机扫动中始终有大面积可见区域。
func paintMiddle(im *Image) {
	pad := float64(ParallaxPadX)
	// 透视地面（向远处收束的地板）。
	floor := []Point{
		{pad, 528}, {pad + FrameW, 528},
		{pad + FrameW, 600}, {pad, 600},
	}
	im.FillPoly(floor, colFloor)
	vanishX := pad + FrameW/2
	for i := -6; i <= 6; i++ {
		bx := vanishX + float64(i)*180
		im.Line(vanishX, 528, bx, 600, 1, colFloorLn)
	}
	for _, fy := range []float64{548, 572, 596} {
		im.Line(pad, fy, pad+FrameW, fy, 1, colFloorLn)
	}

	// 四根立柱，中央两柱间距最大形成主开口。
	colXs := []float64{pad + 78, pad + 250, pad + FrameW - 250, pad + FrameW - 78}
	for _, cx := range colXs {
		paintColumn(im, cx)
	}

	// 檐部与装饰方块带。
	im.FillR(Rect{pad - 10, 176, FrameW + 20, 30}, colStoneDk)
	im.FillR(Rect{pad - 10, 150, FrameW + 20, 28}, colStone)
	for x := pad + 12; x < pad+FrameW-10; x += 62 {
		im.FillR(Rect{x, 156, 38, 18}, colStoneDk)
	}
	// 弧形山花（缓拱），用扁多边形近似。
	roof := []Point{
		{pad - 20, 150}, {pad + FrameW + 20, 150},
		{pad + FrameW + 20, 124},
	}
	steps := 24
	for i := steps; i >= 0; i-- {
		t := float64(i) / float64(steps)
		xx := pad - 20 + t*(FrameW+40)
		yy := 124 - archRise(t)*26
		roof = append(roof, Point{xx, yy})
	}
	im.FillPoly(roof, colRoof)
	// 山花下缘亮色压边。
	var lite []Point
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		xx := pad - 20 + t*(FrameW+40)
		lite = append(lite, Point{xx, 124 - archRise(t)*26})
	}
	lite = append(lite, Point{pad + FrameW + 20, 134}, Point{pad - 20, 134})
	im.FillPoly(lite, colRoofLite)
}

func archRise(t float64) float64 {
	// 平滑拱形：中点最高，两端为 0。
	return 4 * t * (1 - t)
}

func paintColumn(im *Image, cx float64) {
	// 柱础与柱头。
	im.FillR(Rect{cx - 34, 500, 68, 26}, colStoneDk)
	im.FillR(Rect{cx - 28, 484, 56, 18}, colStone)
	// 柱身（带凹槽的浅灰长方体）。
	im.FillR(Rect{cx - 22, 208, 44, 278}, colStone)
	for g := -12; g <= 12; g += 8 {
		im.Line(cx+float64(g), 214, cx+float64(g), 480, 1, colStoneDk)
	}
	im.FillR(Rect{cx - 26, 196, 52, 14}, colStoneDk)
	im.FillR(Rect{cx - 30, 182, 60, 16}, colStone)
}
