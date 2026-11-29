package museum

// BuildBreakdown 生成 2x2 分层拆解图：
// 左上完整构图（中焦），其余三格分别展示带透明棋盘底的各层。
func BuildBreakdown(layers []Layer) *Image {
	const (
		gap    = 24
		margin = 24
		head   = 34
		pw     = FrameW / 2
		ph     = FrameH / 2
	)
	W := margin*2 + pw*2 + gap
	H := margin*2 + (ph+head)*2 + gap
	canvas := NewImage(W, H)
	canvas.FillRect(0, 0, W, H, RGBA{28, 24, 20, 255})

	full := Composite(layers, Camera{X: 0}, DepthMiddle)
	panels := []struct {
		title string
		img   *Image
		alpha bool
	}{
		{"FULL COMPOSITION - FOCUS MIDDLE (Z 5.5)", full, false},
		{"LAYER 1: BACKGROUND MURAL Z 10", layers[0].Img, true},
		{"LAYER 2: MIDDLE ARCHITECTURE Z 5.5", layers[1].Img, true},
		{"LAYER 3: FOREGROUND ARTIFACTS Z 2", layers[2].Img, true},
	}

	for i, p := range panels {
		col := i % 2
		row := i / 2
		px := margin + col*(pw+gap)
		py := margin + row*(ph+head+gap)
		canvas.DrawText(px, py, 2, p.title, RGBA{228, 216, 190, 255})
		cy := py + head
		if p.alpha {
			drawChecker(canvas, px, cy, pw, ph, 16)
			// 离屏层含视差余量，取中心视口；完整构图本身即视口，pad 为 0。
			drawScaled(canvas, p.img, px, cy, pw, ph, ParallaxPadX, true)
		} else {
			drawScaled(canvas, p.img, px, cy, pw, ph, 0, false)
		}
	}
	return canvas
}

// drawChecker 在目标区域画灰白棋盘表示透明。
func drawChecker(im *Image, x, y, w, h, cell int) {
	light := RGBA{222, 218, 210, 255}
	dark := RGBA{196, 190, 180, 255}
	for ry := 0; ry*cell < h; ry++ {
		for rx := 0; rx*cell < w; rx++ {
			c := light
			if (rx+ry)%2 == 0 {
				c = dark
			}
			im.FillRect(x+rx*cell, y+ry*cell, cell, cell, c)
		}
	}
}

// drawScaled 把层图中心视口（去掉视差余量）近邻缩放贴到目标面板。
func drawScaled(dst *Image, src *Image, ox, oy, dw, dh, padX int, keepAlpha bool) {
	for y := 0; y < dh; y++ {
		sy := y * FrameH / dh
		for x := 0; x < dw; x++ {
			sx := padX + x*FrameW/dw
			c := src.At(sx, sy)
			if keepAlpha {
				if c.A > 0 {
					dst.Put(ox+x, oy+y, c)
				}
				continue
			}
			c.A = 255
			{
				dst.Put(ox+x, oy+y, c)
			}
		}
	}
}
