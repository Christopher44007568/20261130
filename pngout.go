package main

import (
	"image"
	"image/png"
	"math"
	"os"
)

// writePNG 把已做 sRGB 编码的 [0,1] 颜色缓冲写入 PNG 文件。
func writePNG(path string, w, h int, pixels []Vec3) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range pixels {
		s := toSRGB(c)
		off := i * 4
		img.Pix[off+0] = uint8(clamp01(s.X)*255 + 0.5)
		img.Pix[off+1] = uint8(clamp01(s.Y)*255 + 0.5)
		img.Pix[off+2] = uint8(clamp01(s.Z)*255 + 0.5)
		img.Pix[off+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// denoiseFrame 在线性 HDR 上做三遍 5x5 双边滤波：
// 亮度接近的像素参与平均，跨越砖墙/栏杆边缘的高对比像素被抑制，
// 因而能压住路径追踪噪点，同时保住墙面纹理与柔和阴影边界。
func denoiseFrame(f *Frame, sigmaSpace, sigmaColor float64) *Frame {
	cur := f
	for pass := 0; pass < 3; pass++ {
		cur = bilateralPass(cur, sigmaSpace, sigmaColor)
	}
	return cur
}

func bilateralPass(f *Frame, sigmaSpace, sigmaColor float64) *Frame {
	w, h := f.W, f.H
	out := NewFrame(w, h)
	r := 2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			centerD := f.direct[idx]
			centerI := f.indirect[idx]
			accD, accI, wsum := Vec3{}, Vec3{}, 0.0
			for dy := -r; dy <= r; dy++ {
				yy := y + dy
				if yy < 0 || yy >= h {
					continue
				}
				for dx := -r; dx <= r; dx++ {
					xx := x + dx
					if xx < 0 || xx >= w {
						continue
					}
					nidx := yy*w + xx
					ws := math.Exp(-(float64(dx*dx+dy*dy) / (2 * sigmaSpace * sigmaSpace)))
					diff := f.direct[nidx].Add(f.indirect[nidx]).
						Sub(centerD.Add(centerI)).Luminance()
					wc := math.Exp(-(diff * diff) / (2 * sigmaColor * sigmaColor))
					weight := ws * wc
					accD = accD.Add(f.direct[nidx].Scale(weight))
					accI = accI.Add(f.indirect[nidx].Scale(weight))
					wsum += weight
				}
			}
			out.direct[idx] = accD.Scale(1 / wsum)
			out.indirect[idx] = accI.Scale(1 / wsum)
		}
	}
	return out
}
