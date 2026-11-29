package museum

import "math"

// Image 是一块 8bit RGBA 直色 alpha 画布。
type Image struct {
	W, H int
	Pix  []uint8
}

// NewImage 创建全透明画布。
func NewImage(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]uint8, w*h*4)}
}

func (im *Image) idx(x, y int) int { return (y*im.W + x) * 4 }

// At 读取像素。
func (im *Image) At(x, y int) RGBA {
	if x < 0 || y < 0 || x >= im.W || y >= im.H {
		return RGBA{}
	}
	i := im.idx(x, y)
	return RGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]}
}

// Put 以 source-over 方式写入一个像素。
func (im *Image) Put(x, y int, c RGBA) {
	if x < 0 || y < 0 || x >= im.W || y >= im.H || c.A == 0 {
		return
	}
	i := im.idx(x, y)
	if c.A == 255 || im.Pix[i+3] == 0 {
		im.Pix[i] = c.R
		im.Pix[i+1] = c.G
		im.Pix[i+2] = c.B
		im.Pix[i+3] = c.A
		return
	}
	sa := float64(c.A) / 255.0
	da := float64(im.Pix[i+3]) / 255.0
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return
	}
	blend := func(s, d uint8) uint8 {
		sv := float64(s) / 255.0
		dv := float64(d) / 255.0
		return uint8(math.Round((sv*sa + dv*da*(1-sa)) / outA * 255))
	}
	im.Pix[i] = blend(c.R, im.Pix[i])
	im.Pix[i+1] = blend(c.G, im.Pix[i+1])
	im.Pix[i+2] = blend(c.B, im.Pix[i+2])
	im.Pix[i+3] = uint8(math.Round(outA * 255))
}

// FillRect 填充轴对齐矩形。
func (im *Image) FillRect(x, y, w, h int, c RGBA) {
	x0 := maxInt(0, x)
	y0 := maxInt(0, y)
	x1 := minInt(im.W, x+w)
	y1 := minInt(im.H, y+h)
	for yy := y0; yy < y1; yy++ {
		for xx := x0; xx < x1; xx++ {
			im.Put(xx, yy, c)
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
