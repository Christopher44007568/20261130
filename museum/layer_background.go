package museum

// paintBackground 绘制远景壁画层 z=10：
// 深色展厅墙 + 描金画框 + 山水画（天空/水面/群山/亭台/树木/太阳）。
// 只占据画面中部约 y260..540 的一条横向区域，四周留透明。
func paintBackground(im *Image) {
	pad := ParallaxPadX
	// 墙体背板。
	im.FillR(Rect{float64(pad) + 40, 262, FrameW - 80, 286}, colWallDark)
	// 外层描金画框。
	frame := Rect{float64(pad) + 64, 278, FrameW - 128, 246}
	im.FillR(frame, colFrame)
	// 框顶装饰带与菱形纹样。
	band := Rect{frame.X, frame.Y, frame.W, 30}
	im.FillR(band, colWall)
	for x := band.X + 26; x < band.X+band.W-10; x += 52 {
		im.FillPoly(diamond(x, band.Y+15, 12), colGoldDim)
	}
	// 两侧壁龛灯格。
	for _, side := range []float64{frame.X + 18, frame.X + frame.W - 46} {
		im.FillR(Rect{side, frame.Y + 42, 28, 188}, colWall)
		for k := 0; k < 5; k++ {
			im.FillR(Rect{side + 4, frame.Y + 54 + float64(k)*34, 20, 22}, colGold)
		}
	}
	// 内框与画心。
	inner := Rect{frame.X + 62, frame.Y + 34, frame.W - 124, frame.H - 52}
	im.FillR(Rect{inner.X - 6, inner.Y - 6, inner.W + 12, inner.H + 12}, colFrameDark)
	im.FillR(inner, colSkyTop)
	paintMuralScene(im, inner)
}

func diamond(cx, cy, r float64) []Point {
	return []Point{{cx, cy - r}, {cx + r, cy}, {cx, cy + r}, {cx - r, cy}}
}

func paintMuralScene(im *Image, inner Rect) {
	x, y, w, h := inner.X, inner.Y, inner.W, inner.H
	// 天空三段色带。
	im.FillR(Rect{x, y, w, h * 0.30}, colSkyTop)
	im.FillR(Rect{x, y + h*0.30, w, h * 0.16}, colSkyMid)
	im.FillR(Rect{x, y + h*0.46, w, h * 0.20}, colSkyLow)
	im.FillR(Rect{x, y + h*0.66, w, h * 0.10}, colWater)
	im.FillR(Rect{x, y + h*0.76, w, h * 0.24}, colGround)
	// 太阳。
	im.FillEllipse(x+w*0.78, y+h*0.26, 26, 26, colSun)
	// 远山、近山两组折线。
	far := []Point{{x, y + h*0.62}}
	for _, p := range [][2]float64{{0.12, 0.42}, {0.27, 0.58}, {0.40, 0.40},
		{0.55, 0.60}, {0.70, 0.44}, {0.86, 0.58}, {1.0, 0.50}} {
		far = append(far, Point{x + w*p[0], y + h*p[1]})
	}
	far = append(far, Point{x + w, y + h*0.72}, Point{x, y + h*0.72})
	im.FillPoly(far, colMtnFar)
	near := []Point{{x, y + h*0.70}}
	for _, p := range [][2]float64{{0.16, 0.54}, {0.33, 0.68}, {0.50, 0.52},
		{0.66, 0.68}, {0.83, 0.55}, {1.0, 0.66}} {
		near = append(near, Point{x + w*p[0], y + h*p[1]})
	}
	near = append(near, Point{x + w, y + h*0.78}, Point{x, y + h*0.78})
	im.FillPoly(near, colMtnNear)
	// 亭台（红塔）。
	paintPagoda(im, x+w*0.24, y+h*0.80)
	// 三棵松树。
	paintPine(im, x+w*0.45, y+h*0.82, 1.0)
	paintPine(im, x+w*0.57, y+h*0.86, 0.72)
	paintPine(im, x+w*0.86, y+h*0.82, 1.05)
}

func paintPagoda(im *Image, baseX, baseY float64) {
	im.Line(baseX, baseY-58, baseX, baseY+2, 3, colTrunk)
	for tier := 0; tier < 3; tier++ {
		ty := baseY - float64(tier)*20
		halfW := 26 - float64(tier)*6
		roof := []Point{
			{baseX - halfW, ty - 8},
			{baseX, ty - 20},
			{baseX + halfW, ty - 8},
		}
		im.FillPoly(roof, colPagoda)
		im.FillR(Rect{baseX - halfW + 6, ty - 8, 2*halfW - 12, 16}, colPagodaDark)
	}
	im.FillR(Rect{baseX - 20, baseY, 40, 10}, colPagodaDark)
}

func paintPine(im *Image, baseX, baseY, scale float64) {
	im.Line(baseX, baseY, baseX, baseY-26*scale, 3, colTrunk)
	for k := 0; k < 3; k++ {
		cy := baseY - float64(k)*14*scale
		half := (22 - float64(k)*5) * scale
		im.FillPoly([]Point{
			{baseX, cy - 22*scale},
			{baseX + half, cy},
			{baseX - half, cy},
		}, colTree)
	}
}
