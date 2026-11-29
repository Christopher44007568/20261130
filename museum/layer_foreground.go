package museum

// paintForeground 绘制前景器物层 z=2：
// 中央瓷瓶 + 石质展座 + 软阴影，以及横贯画面的隔离绳栏。
// 器物只占画面中央一小块，整层覆盖率刻意受控（远低于画面 20%）。
func paintForeground(im *Image) {
	pad := float64(ParallaxPadX)
	cx := pad + FrameW/2

	// 隔离绳栏（两端立柱 + 微下垂绳索 + 金色柱头）。
	leftX := pad + 60
	rightX := pad + FrameW - 60
	ropeY := 470.0
	for _, sx := range []float64{leftX, rightX} {
		im.FillR(Rect{sx - 5, ropeY, 10, 96}, colTrunk)
		im.FillEllipse(sx, ropeY, 8, 8, colGold)
	}
	var rope []Point
	for i := 0; i <= 40; i++ {
		t := float64(i) / 40
		xx := leftX + t*(rightX-leftX)
		yy := ropeY + 6*4*t*(1-t)
		rope = append(rope, Point{xx, yy})
	}
	for i := 40; i >= 0; i-- {
		t := float64(i) / 40
		xx := leftX + t*(rightX-leftX)
		yy := ropeY + 6*4*t*(1-t) + 3
		rope = append(rope, Point{xx, yy})
	}
	im.FillPoly(rope, colGoldDim)

	// 展座与软阴影。
	im.FillEllipse(cx, 560, 58, 12, colShadow)
	im.FillR(Rect{cx - 42, 516, 84, 40}, colPedestal)
	im.FillR(Rect{cx - 48, 508, 96, 10}, colStone)

	// 瓷瓶（多段椭圆拼出瓶腹、瓶颈、瓶口与高光）。
	paintVase(im, cx, 506)
}

func paintVase(im *Image, cx, baseY float64) {
	// 瓶腹。
	im.FillEllipse(cx, baseY-42, 30, 38, colVase)
	// 瓶颈与瓶口。
	im.FillR(Rect{cx - 9, baseY - 96, 18, 40}, colVase)
	im.FillEllipse(cx, baseY-96, 15, 7, colVaseLite)
	im.FillEllipse(cx, baseY-78, 10, 6, colVase)
	// 底足。
	im.FillEllipse(cx, baseY-6, 20, 8, colVase)
	// 瓶身环带与高光。
	im.FillEllipse(cx, baseY-30, 30, 6, colVaseLite)
	im.FillEllipse(cx-12, baseY-46, 5, 14, colVaseLite)
}
