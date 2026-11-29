package museum

import (
	"image"
	"image/color"
	"image/gif"
	"math"
)

// CameraSweep 返回相机沿 x 轴往返扫动的采样位置。
// 相机只在 x 方向移动，因此各层相对前后顺序在任何帧都保持稳定。
func CameraSweep(frames int, amplitude float64) []float64 {
	xs := make([]float64, frames)
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		xs[i] = amplitude * sinPi(t)
	}
	return xs
}

func sinPi(t float64) float64 {
	// 0..1 的平滑往返：sin(2*pi*t)，起点与终点都在 0。
	return math.Sin(2 * math.Pi * t)
}

// RenderFrames 渲染扫动序列，统一缩放到 gifW×gifH，并量化为共享调色板。
func RenderFrames(layers []Layer, focusZ float64, positions []float64, gifW, gifH int) *gif.GIF {
	var pal color.Palette
	palImages := make([]*image.Paletted, len(positions))
	for i, x := range positions {
		full := Composite(layers, Camera{X: x}, focusZ)
		small := downscale(full, gifW, gifH)
		if i == 0 {
			pal = MedianCutPalette(small, 255)
		}
		pm := image.NewPaletted(image.Rect(0, 0, gifW, gifH), pal)
		for y := 0; y < gifH; y++ {
			for xx := 0; xx < gifW; xx++ {
				c := small.At(xx, y)
				pm.SetColorIndex(xx, y, uint8(pal.Index(color.RGBA{
					R: c.R, G: c.G, B: c.B, A: 255,
				})))
			}
		}
		palImages[i] = pm
	}
	g := &gif.GIF{Image: palImages}
	for range palImages {
		g.Delay = append(g.Delay, 7) // 约 14fps
	}
	return g
}

func downscale(src *Image, w, h int) *Image {
	dst := NewImage(w, h)
	for y := 0; y < h; y++ {
		sy := y * FrameH / h
		for x := 0; x < w; x++ {
			sx := x * FrameW / w
			dst.Put(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// BuildParallaxStrip 把若干关键帧横向排成静态联系表 PNG（GIF 的静态补充）。
func BuildParallaxStrip(layers []Layer, focusZ float64, positions []float64, thumbW, thumbH int) *Image {
	n := len(positions)
	gap := 12
	canvas := NewImage(n*thumbW+(n+1)*gap, thumbH+2*gap)
	canvas.FillRect(0, 0, canvas.W, canvas.H, RGBA{28, 24, 20, 255})
	for i, x := range positions {
		full := Composite(layers, Camera{X: x}, focusZ)
		thumb := downscale(full, thumbW, thumbH)
		ox := gap + i*(thumbW+gap)
		for y := 0; y < thumbH; y++ {
			for xx := 0; xx < thumbW; xx++ {
				canvas.Put(ox+xx, gap+y, thumb.At(xx, y))
			}
		}
	}
	return canvas
}
