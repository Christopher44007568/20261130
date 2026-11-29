package museum

// BuildLayers 生成三个独立深度平面的离屏层图。
// 离屏宽度含左右视差余量，相机横向扫动时层图平移而不露空边。
func BuildLayers() []Layer {
	w := FrameW + 2*ParallaxPadX
	bg := NewImage(w, FrameH)
	mid := NewImage(w, FrameH)
	fg := NewImage(w, FrameH)

	paintBackground(bg)
	paintMiddle(mid)
	paintForeground(fg)

	return []Layer{
		{Name: "background", Depth: DepthBackground, Img: bg},
		{Name: "middle", Depth: DepthMiddle, Img: mid},
		{Name: "foreground", Depth: DepthForeground, Img: fg},
	}
}

// ParallaxOffset 返回某层在给定相机 x 下的横向像素位移。
// 位移与 1/z 成正比：近层移动大、远层移动小，且任意帧相对顺序不变。
func ParallaxOffset(depth, cameraX float64) int {
	const gain = 64.0
	return int((gain/depth)*cameraX + 0.5)
}

// Composite 按固定 back-to-front 顺序（壁画→建筑→器物）把各层
// source-over 合成到一张 960x600 的取景画面。focusZ 决定景深模糊。
// 输出为不透明图，未被任何层覆盖处填充展厅背景色。
func Composite(layers []Layer, cam Camera, focusZ float64) *Image {
	out := NewImage(FrameW, FrameH)
	// 展厅环境底色，保证输出不透明、远景不会出现“透明空洞”。
	out.FillRect(0, 0, FrameW, FrameH, colWallDark)

	// layers 按 远→近 排列，从最远层向最近层 source-over 合成。
	for i := 0; i < len(layers); i++ {
		l := layers[i]
		offset := ParallaxOffset(l.Depth, cam.X)
		radius := blurRadius(l.Depth, focusZ)
		var src *Image
		if radius > 0 {
			src = Blur(l.Img, radius)
		} else {
			src = l.Img
		}
		drawLayer(out, src, offset)
	}
	return out
}

// blurRadius 按层与焦平面的距离计算盒模糊半径，焦平面为 0（最锐利）。
func blurRadius(depth, focusZ float64) int {
	d := depth - focusZ
	if d < 0 {
		d = -d
	}
	if d < 0.01 {
		return 0
	}
	r := int(0.9*d + 0.5)
	if r < 1 {
		r = 1
	}
	if r > 12 {
		r = 12
	}
	return r
}

// drawLayer 把离屏层按横向 offset 贴到取景框，裁掉视差余量。
func drawLayer(dst, src *Image, offset int) {
	for y := 0; y < FrameH; y++ {
		for x := 0; x < FrameW; x++ {
			sx := x + ParallaxPadX + offset
			if sx < 0 || sx >= src.W {
				continue
			}
			c := src.At(sx, y)
			if c.A > 0 {
				dst.Put(x, y, c)
			}
		}
	}
}
