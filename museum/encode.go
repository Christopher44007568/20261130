package museum

import "image"

// ToNRGBA 把内部 Image 转为标准库 image.RGBA（直色 alpha）。
func ToNRGBA(im *Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	copy(out.Pix, im.Pix)
	return out
}

// ToOpaqueNRGBA 强制不透明（透明区填底色），用于 RGB 输出。
func ToOpaqueNRGBA(im *Image, bg RGBA) *image.RGBA {
	flat := NewImage(im.W, im.H)
	flat.FillRect(0, 0, im.W, im.H, bg)
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			c := im.At(x, y)
			if c.A > 0 {
				flat.Put(x, y, c)
			}
		}
	}
	return ToNRGBA(flat)
}
