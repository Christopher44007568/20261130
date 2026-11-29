package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

type projectedVoxel struct {
	screenX int
	screenY int
	depth   float64
	color   color.RGBA
}

func RenderVolume3D(volume Volume, anchor Anchor, window Window) image.Image {
	const size = 360
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	fillBackground(img)

	scale := math.Min(float64(size-90)/float64(volume.Width+volume.Depth), 2.8)
	centerX := float64(size) / 2
	centerY := float64(size)/2 + 20
	voxels := make([]projectedVoxel, 0, volume.Width*volume.Height/2)

	for z := 0; z < volume.Depth; z++ {
		for y := 0; y < volume.Height; y++ {
			for x := 0; x < volume.Width; x++ {
				if x > anchor.X || y > anchor.Y || z > anchor.Z {
					continue
				}
				idx := volume.index(x, y, z)
				if volume.HU[idx] <= -500 || !isOuterVoxel(volume, x, y, z) {
					continue
				}
				screenX, screenY := projectPoint(x, y, z, centerX, centerY, scale)
				voxels = append(voxels, projectedVoxel{
					screenX: screenX,
					screenY: screenY,
					depth:   float64(x)*0.75 + float64(y)*0.65 + float64(z)*0.85,
					color:   voxelColor3D(volume, idx, window),
				})
			}
		}
	}

	sort.Slice(voxels, func(i, j int) bool {
		return voxels[i].depth < voxels[j].depth
	})
	for _, voxel := range voxels {
		drawSquare(img, voxel.screenX, voxel.screenY, 4, voxel.color)
	}

	drawClipPlanes(img, volume, anchor, centerX, centerY, scale)
	drawSliceLines(img, volume, anchor, centerX, centerY, scale)
	return img
}

func projectPoint(x, y, z int, centerX, centerY, scale float64) (int, int) {
	fx := float64(x)
	fy := float64(y)
	fz := float64(z)
	screenX := centerX + (fx-fz)*scale*0.88
	screenY := centerY + (fx+2*fy+fz)*scale*0.39 - 95
	return int(math.Round(screenX)), int(math.Round(screenY))
}

func isOuterVoxel(volume Volume, x, y, z int) bool {
	neighbors := [6][3]int{
		{x + 1, y, z},
		{x - 1, y, z},
		{x, y + 1, z},
		{x, y - 1, z},
		{x, y, z + 1},
		{x, y, z - 1},
	}
	for _, point := range neighbors {
		nx, ny, nz := point[0], point[1], point[2]
		if !volume.inside(nx, ny, nz) || volume.HU[volume.index(nx, ny, nz)] <= -500 {
			return true
		}
	}
	return false
}

func voxelColor3D(volume Volume, idx int, window Window) color.RGBA {
	if volume.Metal[idx] {
		return color.RGBA{R: 255, G: 64, B: 36, A: 255}
	}
	if volume.Streak[idx] {
		return color.RGBA{R: 204, G: 74, B: 255, A: 255}
	}
	gray := window.gray(volume.HU[idx])
	return color.RGBA{
		R: uint8(int(gray) * 45 / 100),
		G: minUint8(uint8(int(gray)+45), 255),
		B: uint8(int(gray) * 55 / 100),
		A: 255,
	}
}

func minUint8(a, b uint8) uint8 {
	if a < b {
		return a
	}
	return b
}

func drawClipPlanes(img *image.RGBA, volume Volume, anchor Anchor, centerX, centerY, scale float64) {
	xMax, yMax, zMax := volume.Width-1, volume.Height-1, volume.Depth-1
	planeColor := color.RGBA{R: 80, G: 170, B: 255, A: 255}

	drawProjectedRect(img, centerX, centerY, scale, planeColor,
		[4][3]int{{anchor.X, 0, 0}, {anchor.X, yMax, 0}, {anchor.X, yMax, zMax}, {anchor.X, 0, zMax}})
	drawProjectedRect(img, centerX, centerY, scale, planeColor,
		[4][3]int{{0, anchor.Y, 0}, {xMax, anchor.Y, 0}, {xMax, anchor.Y, zMax}, {0, anchor.Y, zMax}})
	drawProjectedRect(img, centerX, centerY, scale, planeColor,
		[4][3]int{{0, 0, anchor.Z}, {xMax, 0, anchor.Z}, {xMax, yMax, anchor.Z}, {0, yMax, anchor.Z}})
}

func drawSliceLines(img *image.RGBA, volume Volume, anchor Anchor, centerX, centerY, scale float64) {
	lineColor := color.RGBA{R: 255, G: 230, B: 60, A: 255}
	drawProjectedLine(img, centerX, centerY, scale, lineColor,
		[3]int{anchor.X, anchor.Y, 0}, [3]int{anchor.X, anchor.Y, volume.Depth - 1})
	drawProjectedLine(img, centerX, centerY, scale, lineColor,
		[3]int{anchor.X, 0, anchor.Z}, [3]int{anchor.X, volume.Height - 1, anchor.Z})
	drawProjectedLine(img, centerX, centerY, scale, lineColor,
		[3]int{0, anchor.Y, anchor.Z}, [3]int{volume.Width - 1, anchor.Y, anchor.Z})
}

func drawProjectedRect(img *image.RGBA, centerX, centerY, scale float64, lineColor color.RGBA, points [4][3]int) {
	for i := range points {
		next := (i + 1) % len(points)
		drawProjectedLine(img, centerX, centerY, scale, lineColor, points[i], points[next])
	}
}

func drawProjectedLine(img *image.RGBA, centerX, centerY, scale float64, lineColor color.RGBA, start, end [3]int) {
	x1, y1 := projectPoint(start[0], start[1], start[2], centerX, centerY, scale)
	x2, y2 := projectPoint(end[0], end[1], end[2], centerX, centerY, scale)
	drawLine(img, x1, y1, x2, y2, lineColor)
}

func fillBackground(img *image.RGBA) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Set(x, y, color.RGBA{R: 12, G: 17, B: 26, A: 255})
		}
	}
}

func drawSquare(img *image.RGBA, x, y, size int, fill color.RGBA) {
	for dy := 0; dy < size; dy++ {
		for dx := 0; dx < size; dx++ {
			setPixel(img, x+dx, y+dy, fill)
		}
	}
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, lineColor color.RGBA) {
	steps := max(absInt(x2-x1), absInt(y2-y1))
	if steps == 0 {
		setPixel(img, x1, y1, lineColor)
		return
	}
	for i := 0; i <= steps; i++ {
		x := x1 + (x2-x1)*i/steps
		y := y1 + (y2-y1)*i/steps
		setPixel(img, x, y, lineColor)
	}
}

func setPixel(img *image.RGBA, x, y int, pixel color.RGBA) {
	bounds := img.Bounds()
	if x >= bounds.Min.X && x < bounds.Max.X && y >= bounds.Min.Y && y < bounds.Max.Y {
		img.Set(x, y, pixel)
	}
}
