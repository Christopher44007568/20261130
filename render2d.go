package main

import (
	"image"
	"image/color"
)

type Window struct {
	Level int
	Width int
}

type Anchor struct {
	X int
	Y int
	Z int
}

func (w Window) gray(hu int16) uint8 {
	width := w.Width
	if width < 1 {
		width = 1
	}
	low := w.Level - width/2
	high := low + width
	if int(hu) <= low {
		return 0
	}
	if int(hu) >= high {
		return 255
	}
	return uint8(255 * (int(hu) - low) / width)
}

func RenderSlice(volume Volume, plane string, anchor Anchor, window Window) image.Image {
	bounds := sliceBounds(volume, plane)
	img := image.NewRGBA(bounds)

	for row := 0; row < bounds.Dy(); row++ {
		for col := 0; col < bounds.Dx(); col++ {
			x, y, z := sliceVoxel(plane, anchor, col, row)
			if !volume.inside(x, y, z) {
				continue
			}
			idx := volume.index(x, y, z)
			hu := volume.HU[idx]
			gray := window.gray(hu)
			pixel := color.RGBA{R: gray, G: gray, B: gray, A: 255}

			if volume.Metal[idx] {
				pixel = color.RGBA{R: 255, G: 64, B: 36, A: 255}
			} else if volume.Streak[idx] {
				pixel = color.RGBA{R: 204, G: 74, B: 255, A: 255}
			} else if isBodyContour(volume, x, y, z) {
				pixel = color.RGBA{R: 80, G: 255, B: 120, A: 255}
			} else if isDensityBoundary(volume, x, y, z) {
				pixel = color.RGBA{R: 0, G: 220, B: 255, A: 255}
			}
			img.Set(col, row, pixel)
		}
	}

	drawCrosshair(img, plane, anchor, bounds)
	return img
}

func sliceBounds(volume Volume, plane string) image.Rectangle {
	switch plane {
	case "axial":
		return image.Rect(0, 0, volume.Width, volume.Height)
	case "coronal":
		return image.Rect(0, 0, volume.Width, volume.Depth)
	default:
		return image.Rect(0, 0, volume.Height, volume.Depth)
	}
}

func sliceVoxel(plane string, anchor Anchor, col, row int) (int, int, int) {
	switch plane {
	case "axial":
		return col, row, anchor.Z
	case "coronal":
		return col, anchor.Y, row
	default:
		return anchor.X, col, row
	}
}

func isBodyContour(volume Volume, x, y, z int) bool {
	idx := volume.index(x, y, z)
	if volume.HU[idx] <= -500 {
		return false
	}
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

func isDensityBoundary(volume Volume, x, y, z int) bool {
	idx := volume.index(x, y, z)
	if volume.HU[idx] <= -500 || isBodyContour(volume, x, y, z) {
		return false
	}
	neighbors := [6][3]int{
		{x + 1, y, z},
		{x - 1, y, z},
		{x, y + 1, z},
		{x, y - 1, z},
		{x, y, z + 1},
		{x, y, z - 1},
	}
	maxDelta := 0
	for _, point := range neighbors {
		nx, ny, nz := point[0], point[1], point[2]
		if !volume.inside(nx, ny, nz) {
			continue
		}
		neighborIndex := volume.index(nx, ny, nz)
		if volume.Metal[neighborIndex] || volume.Streak[neighborIndex] {
			continue
		}
		maxDelta = max(maxDelta, absInt(int(volume.HU[idx])-int(volume.HU[neighborIndex])))
	}
	return maxDelta >= 350
}

func drawCrosshair(img *image.RGBA, plane string, anchor Anchor, bounds image.Rectangle) {
	crossX, crossY := crosshairPoint(plane, anchor)
	if crossX < bounds.Min.X || crossX >= bounds.Max.X || crossY < bounds.Min.Y || crossY >= bounds.Max.Y {
		return
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		img.Set(x, crossY, color.RGBA{R: 255, G: 230, B: 60, A: 255})
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		img.Set(crossX, y, color.RGBA{R: 255, G: 230, B: 60, A: 255})
	}
}

func crosshairPoint(plane string, anchor Anchor) (int, int) {
	switch plane {
	case "axial":
		return anchor.X, anchor.Y
	case "coronal":
		return anchor.X, anchor.Z
	default:
		return anchor.Y, anchor.Z
	}
}
