package main

import (
	"image"
	"image/color"
	"image/gif"
	"os"
)

// buildPalette 构造精确调色板：底图色、装饰色、离散色阶原色，
// 以及各色阶与海洋/陆地底色按 overlayAlpha 混合后的结果。
// 渲染管线中的所有颜色都来自该集合，因此 GIF 量化零失真，
// 强回波各档之间不会被合并。
func buildPalette() (color.Palette, map[color.RGBA]uint8) {
	pal := color.Palette{colOcean, colLand, colCoast, colLegend, colText, colTSBox, colTSText, colBorder}
	for _, b := range bins {
		pal = append(pal, b.rgba)
		pal = append(pal, blend(b.rgba, colOcean, overlayAlpha))
		pal = append(pal, blend(b.rgba, colLand, overlayAlpha))
	}
	idx := make(map[color.RGBA]uint8, len(pal))
	for i, c := range pal {
		r, g, b, a := c.RGBA()
		idx[color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}] = uint8(i)
	}
	return pal, idx
}

// toPaletted 将 RGBA 帧按精确查表转换为调色板图像。
func toPaletted(src *image.RGBA, pal color.Palette, idx map[color.RGBA]uint8) *image.Paletted {
	dst := image.NewPaletted(src.Bounds(), pal)
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.RGBAAt(x, y)
			i, ok := idx[c]
			if !ok {
				i = nearestColor(pal, c)
			}
			dst.SetColorIndex(x, y, i)
		}
	}
	return dst
}

// nearestColor 兜底：欧氏距离最近色（正常路径不会触发）。
func nearestColor(pal color.Palette, c color.RGBA) uint8 {
	best, bestD := 0, 1<<62
	for i, p := range pal {
		pr, pg, pb, _ := p.RGBA()
		dr := int(pr>>8) - int(c.R)
		dg := int(pg>>8) - int(c.G)
		db := int(pb>>8) - int(c.B)
		d := dr*dr + dg*dg + db*db
		if d < bestD {
			best, bestD = i, d
		}
	}
	return uint8(best)
}

// writeGIF 将帧序列编码为循环播放的 GIF。
func writeGIF(path string, frames []*image.RGBA, delayCS int) error {
	pal, idx := buildPalette()
	g := &gif.GIF{LoopCount: 0}
	for _, f := range frames {
		g.Image = append(g.Image, toPaletted(f, pal, idx))
		g.Delay = append(g.Delay, delayCS)
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	return gif.EncodeAll(out, g)
}
