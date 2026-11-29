package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// 底图与装饰颜色
var (
	colOcean  = color.RGBA{0x14, 0x32, 0x50, 0xff}
	colLand   = color.RGBA{0x4a, 0x5d, 0x3a, 0xff}
	colCoast  = color.RGBA{0xe8, 0xe8, 0xe8, 0xff}
	colLegend = color.RGBA{0xf8, 0xf8, 0xf8, 0xff}
	colText   = color.RGBA{0x10, 0x10, 0x10, 0xff}
	colTSBox  = color.RGBA{0x10, 0x20, 0x40, 0xff}
	colTSText = color.RGBA{0xff, 0xff, 0xff, 0xff}
	colBorder = color.RGBA{0x88, 0x88, 0x88, 0xff}
)

// renderTile 渲染单张瓦片：底图 -> 雷达半透明叠加 -> 海岸线描边。
// 海岸线最后绘制，保证海陆边界不被回波遮挡。
func renderTile(z, x, y int, t float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	gx0 := float64(x * tileSize)
	gy0 := float64(y * tileSize)
	for py := 0; py < tileSize; py++ {
		for px := 0; px < tileSize; px++ {
			lon, lat := globalPixelToLonLat(gx0+float64(px)+0.5, gy0+float64(py)+0.5, z)
			base := colOcean
			if isLand(lon, lat) {
				base = colLand
			}
			if c, ok := colorForDBZ(reflectivity(lon, lat, t)); ok {
				base = blend(c, base, overlayAlpha)
			}
			img.SetRGBA(px, py, base)
		}
	}
	drawPolyline(img, mainlandCoast, z, gx0, gy0, false)
	drawPolyline(img, taiwan, z, gx0, gy0, true)
	drawPolyline(img, hainan, z, gx0, gy0, true)
	return img
}

// drawPolyline 将经纬度折线投影到瓦片局部坐标并描边。
// closed=true 时补画末点到首点的闭合边（岛屿多边形）。
func drawPolyline(img *image.RGBA, line []point, z int, gx0, gy0 float64, closed bool) {
	n := len(line)
	if closed {
		n++
	}
	for i := 0; i+1 < n; i++ {
		ax, ay := lonLatToGlobalPixel(line[i].lon, line[i].lat, z)
		next := line[(i+1)%len(line)]
		bx, by := lonLatToGlobalPixel(next.lon, next.lat, z)
		drawThickLine(img, int(ax-gx0), int(ay-gy0), int(bx-gx0), int(by-gy0), 2, colCoast)
	}
}

// drawThickLine Bresenham 直线加方形笔刷。
func drawThickLine(img *image.RGBA, x0, y0, x1, y1, thick int, c color.RGBA) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	half := thick / 2
	for {
		for oy := -half; oy <= half; oy++ {
			for ox := -half; ox <= half; ox++ {
				px, py := x0+ox, y0+oy
				if image.Pt(px, py).In(img.Bounds()) {
					img.SetRGBA(px, py, c)
				}
			}
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// renderTiles 输出某时间片在指定缩放级别下的全部 XYZ 瓦片。
func renderTiles(outDir string, z int, t float64) (int, error) {
	x0, y0, x1, y1 := tileRange(z)
	n := 0
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			img := renderTile(z, x, y, t)
			p := filepath.Join(outDir, "tiles", fmt.Sprint(z), fmt.Sprint(x), fmt.Sprint(y)+".png")
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return n, err
			}
			if err := writePNG(p, img); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
