package render

import (
	"image"
	"image/color"
	"testing"
)

func TestCircleStaysAtCenter(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	Circle(img, 50, 50, 20, color.RGBA{255, 255, 255, 255}, 1)
	minX, minY, maxX, maxY := 100, 100, 0, 0
	count := 0
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			if img.RGBAAt(x, y).R > 0 {
				count++
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x), max(maxY, y)
			}
		}
	}
	if count == 0 || minX < 28 || minY < 28 || maxX > 72 || maxY > 72 {
		t.Fatalf("circle bbox=(%d,%d)-(%d,%d), pixels=%d", minX, minY, maxX, maxY, count)
	}
}
