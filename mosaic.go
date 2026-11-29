package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

const legendW = 96

// renderMosaic 将某缩放级别覆盖区域的瓦片拼成整图，
// 右侧附加离散色阶图例，左上角叠加时间戳。
// 图例绘制在拼接完成后的独立边栏中，不改变任何像素的投影位置。
func renderMosaic(z int, t float64, frame int) *image.RGBA {
	x0, y0, x1, y1 := tileRange(z)
	w := (x1-x0+1)*tileSize + legendW
	h := (y1 - y0 + 1) * tileSize
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			tile := renderTile(z, x, y, t)
			dst := image.Pt((x-x0)*tileSize, (y-y0)*tileSize)
			draw.Draw(img, tile.Bounds().Add(dst), tile, image.Point{}, draw.Src)
		}
	}
	drawLegend(img, w-legendW, h)
	drawTimestamp(img, frame)
	return img
}

// drawLegend 绘制离散色阶图例（高值在上）。
func drawLegend(img *image.RGBA, x0, h int) {
	for y := 0; y < h; y++ {
		for x := x0; x < x0+legendW; x++ {
			img.SetRGBA(x, y, colLegend)
		}
	}
	drawText(img, x0+8, 10, 2, "dBZ", colText)
	top := 34
	rowH := 18
	n := len(bins)
	for i := n - 1; i >= 0; i-- {
		y := top + (n-1-i)*rowH
		if y+rowH > h-4 {
			break
		}
		for sy := y + 1; sy < y+rowH-3; sy++ {
			for sx := x0 + 6; sx < x0+32; sx++ {
				img.SetRGBA(sx, sy, bins[i].rgba)
			}
		}
		drawRect(img, x0+6, y+1, 26, rowH-4, colBorder)
		drawText(img, x0+38, y+3, 1, fmt.Sprint(int(bins[i].minDBZ)), colText)
	}
}

// drawTimestamp 在左上角绘制实心底时间戳（不透明，避免引入调色板外颜色）。
func drawTimestamp(img *image.RGBA, frame int) {
	minutes := 8*60 + frame*10
	label := fmt.Sprintf("%02d%02d UTC", minutes/60, minutes%60)
	scale := 2
	w := textWidth(label, scale) + 12
	hh := glyphH*scale + 10
	for y := 6; y < 6+hh; y++ {
		for x := 6; x < 6+w; x++ {
			img.SetRGBA(x, y, colTSBox)
		}
	}
	drawText(img, 12, 11, scale, label, colTSText)
}

// drawRect 绘制矩形边框。
func drawRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for i := 0; i < w; i++ {
		img.SetRGBA(x+i, y, c)
		img.SetRGBA(x+i, y+h-1, c)
	}
	for j := 0; j < h; j++ {
		img.SetRGBA(x, y+j, c)
		img.SetRGBA(x+w-1, y+j, c)
	}
}
