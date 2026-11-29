package museum

// Blur 返回 src 的可分离盒模糊结果，半径 radius >= 1。
// 先把直色 alpha 转成预乘值再做滑动窗口均值，最后转回直色，
// 避免半透明边缘被透明黑“稀释”出脏边。
func Blur(src *Image, radius int) *Image {
	if radius < 1 {
		return src
	}
	w, h := src.W, src.H
	// 预乘缓冲：pr,pg,pb,pa 各一份，用 int 做滑动求和。
	pa := make([]int, w*h)
	pr := make([]int, w*h)
	pg := make([]int, w*h)
	pb := make([]int, w*h)
	for i := 0; i < w*h; i++ {
		a := int(src.Pix[i*4+3])
		pa[i] = a
		pr[i] = int(src.Pix[i*4]) * a / 255
		pg[i] = int(src.Pix[i*4+1]) * a / 255
		pb[i] = int(src.Pix[i*4+2]) * a / 255
	}

	tmp := newBuf(w, h)
	boxPassH(pr, pg, pb, pa, tmp, w, h, radius)
	out := newBuf(w, h)
	boxPassV(tmp[0], tmp[1], tmp[2], tmp[3], out, w, h, radius)

	dst := NewImage(w, h)
	for i := 0; i < w*h; i++ {
		a := out[3][i]
		dst.Pix[i*4+3] = clampU8(a)
		if a > 0 {
			dst.Pix[i*4] = clampU8(out[0][i] * 255 / a)
			dst.Pix[i*4+1] = clampU8(out[1][i] * 255 / a)
			dst.Pix[i*4+2] = clampU8(out[2][i] * 255 / a)
		}
	}
	return dst
}

func newBuf(w, h int) [4][]int {
	n := w * h
	return [4][]int{make([]int, n), make([]int, n), make([]int, n), make([]int, n)}
}

func clampU8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// boxPassH 横向滑动窗口，边缘按边界值延展。
func boxPassH(r, g, b, a []int, out [4][]int, w, h, rad int) {
	for y := 0; y < h; y++ {
		row := y * w
		var sr, sg, sb, sa int
		for x := -rad; x <= rad; x++ {
			idx := row + clampInt(x, 0, w-1)
			sr += r[idx]
			sg += g[idx]
			sb += b[idx]
			sa += a[idx]
		}
		win := 2*rad + 1
		for x := 0; x < w; x++ {
			o := row + x
			out[0][o] = sr / win
			out[1][o] = sg / win
			out[2][o] = sb / win
			out[3][o] = sa / win
			lo := row + clampInt(x-rad, 0, w-1)
			hi := row + clampInt(x+rad+1, 0, w-1)
			sr += r[hi] - r[lo]
			sg += g[hi] - g[lo]
			sb += b[hi] - b[lo]
			sa += a[hi] - a[lo]
		}
	}
}

// boxPassV 纵向滑动窗口。
func boxPassV(r, g, b, a []int, out [4][]int, w, h, rad int) {
	for x := 0; x < w; x++ {
		var sr, sg, sb, sa int
		for y := -rad; y <= rad; y++ {
			idx := clampInt(y, 0, h-1)*w + x
			sr += r[idx]
			sg += g[idx]
			sb += b[idx]
			sa += a[idx]
		}
		win := 2*rad + 1
		for y := 0; y < h; y++ {
			o := y*w + x
			out[0][o] = sr / win
			out[1][o] = sg / win
			out[2][o] = sb / win
			out[3][o] = sa / win
			lo := clampInt(y-rad, 0, h-1)*w + x
			hi := clampInt(y+rad+1, 0, h-1)*w + x
			sr += r[hi] - r[lo]
			sg += g[hi] - g[lo]
			sb += b[hi] - b[lo]
			sa += a[hi] - a[lo]
		}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
