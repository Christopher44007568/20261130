package museum

import "math"

// Coverage 返回层图中心视口内不透明像素占比（0..1）。
func Coverage(l Layer) float64 {
	opaque, total := 0, FrameW*FrameH
	for y := 0; y < FrameH; y++ {
		for x := 0; x < FrameW; x++ {
			if l.Img.At(x+ParallaxPadX, y).A > 16 {
				opaque++
			}
		}
	}
	return float64(opaque) / float64(total)
}

// VisibleMural 在固定相机下统计最终画面中“属于壁画层且未被更近层遮挡”
// 的像素占比（0..1）。用于证明远景没有被前景贴片遮死。
func VisibleMural(layers []Layer, cam Camera) float64 {
	bg, mid, fg := layers[0], layers[1], layers[2]
	ob := ParallaxOffset(bg.Depth, cam.X)
	om := ParallaxOffset(mid.Depth, cam.X)
	of := ParallaxOffset(fg.Depth, cam.X)
	muralPx, visible := 0, 0
	for y := 0; y < FrameH; y++ {
		for x := 0; x < FrameW; x++ {
			if bg.Img.At(x+ParallaxPadX+ob, y).A <= 16 {
				continue
			}
			muralPx++
			coveredByMid := mid.Img.At(x+ParallaxPadX+om, y).A > 16
			coveredByFg := fg.Img.At(x+ParallaxPadX+of, y).A > 16
			if !coveredByMid && !coveredByFg {
				visible++
			}
		}
	}
	if muralPx == 0 {
		return 0
	}
	return float64(visible) / float64(muralPx)
}

// MeanShift 返回两个相机位置之间某层的像素位移量（同一常数偏移作用于层内所有像素）。
func MeanShift(l Layer, camA, camB Camera) float64 {
	return math.Abs(float64(ParallaxOffset(l.Depth, camB.X) - ParallaxOffset(l.Depth, camA.X)))
}

// EdgeEnergy 在“仅该层、按指定焦点模糊后”的图像上，
// 于该层自身不透明区域内统计平均 Sobel 边缘能量。
// 统计限定在层自身区域，避免稀疏前景被大面积背景稀释。
func EdgeEnergy(l Layer, focusZ float64) float64 {
	radius := blurRadius(l.Depth, focusZ)
	src := l.Img
	if radius > 0 {
		src = Blur(l.Img, radius)
	}
	var sum, count float64
	for y := 1; y < FrameH-1; y++ {
		for x := 1; x < FrameW-1; x++ {
			cx := x + ParallaxPadX
			if src.At(cx, y).A <= 200 {
				continue
			}
			gx := 0.0
			gy := 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					lum := luminance(src.At(cx+dx, y+dy))
					kx, ky := sobelKernel(dx, dy)
					gx += lum * float64(kx)
					gy += lum * float64(ky)
				}
			}
			sum += math.Hypot(gx, gy)
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / count
}

func luminance(c RGBA) float64 {
	return (0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)) / 255
}

// sobelKernel 返回对应偏移的 Sobel 系数。
func sobelKernel(dx, dy int) (kx, ky int) {
	gx := [3][3]int{{-1, 0, 1}, {-2, 0, 2}, {-1, 0, 1}}
	gy := [3][3]int{{-1, -2, -1}, {0, 0, 0}, {1, 2, 1}}
	return gx[dy+1][dx+1], gy[dy+1][dx+1]
}
