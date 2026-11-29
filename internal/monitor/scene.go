package monitor

import (
	"image"
	"image/color"
	"math"
)

// RenderScene generates the built-in camera plate. It deliberately has clean
// geometry and a test-target object so focus, framing and masking changes are
// easy to judge without requiring an external video file.
func RenderScene(width, height int) *image.RGBA {
	if width < 32 {
		width = DefaultWidth
	}
	if height < 32 {
		height = DefaultHeight
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	horizon := int(math.Round(float64(height) * 0.475))

	gradientRect(img, image.Rect(0, 0, width, horizon+1),
		color.RGBA{5, 13, 33, 255}, color.RGBA{47, 63, 143, 255})
	gradientRect(img, image.Rect(0, horizon, width, height),
		color.RGBA{62, 65, 68, 255}, color.RGBA{12, 13, 15, 255})

	// Soft atmospheric break at the cyc wall / floor join.
	fillRect(img, image.Rect(0, horizon-1, width, horizon+2), color.RGBA{132, 142, 151, 45})
	fillRect(img, image.Rect(0, horizon+2, width, horizon+7), color.RGBA{4, 7, 13, 55})

	drawFloorGrid(img, horizon)
	drawPracticalLights(img, horizon)
	drawMoon(img, width, height)
	drawStand(img, int(float64(width)*0.205), horizon, int(float64(height)*0.22), 5)
	drawStand(img, int(float64(width)*0.505), horizon, int(float64(height)*0.36), 6)
	drawStand(img, int(float64(width)*0.795), horizon, int(float64(height)*0.18), 4)
	drawFloorBox(img, width, height, horizon)
	applyVignetteAndGrain(img)
	return img
}

func drawFloorGrid(img *image.RGBA, horizon int) {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	vx := w / 2
	grid := color.RGBA{170, 181, 187, 48}
	gridDim := color.RGBA{170, 181, 187, 30}

	for i := -18; i <= 18; i++ {
		x := vx + i*(w/14)
		line(img, vx, horizon, x, h, gridDim, 1)
	}
	for i := 0; i < 22; i++ {
		t := float64(i) / 21
		y := horizon + int(math.Pow(t, 2.35)*float64(h-horizon))
		alpha := uint8(22 + int(32*t))
		fillRect(img, image.Rect(0, y, w, y+1), withAlpha(grid, alpha))
	}
	line(img, 0, h-1, w-1, h-1, color.RGBA{170, 181, 187, 18}, 1)
}

func drawPracticalLights(img *image.RGBA, horizon int) {
	w := img.Bounds().Dx()
	lights := []struct {
		x, y, r int
		col     color.RGBA
	}{
		{int(float64(w) * 0.11), horizon - 34, 4, color.RGBA{255, 184, 97, 255}},
		{int(float64(w) * 0.88), horizon - 22, 3, color.RGBA{89, 213, 255, 255}},
	}
	for _, light := range lights {
		for radius := light.r * 8; radius > light.r; radius -= 3 {
			alpha := uint8(max(1, 16-radius/5))
			fillCircle(img, light.x, light.y, radius, withAlpha(light.col, alpha))
		}
		fillCircle(img, light.x, light.y, light.r, light.col)
		fillCircle(img, light.x-light.r/3, light.y-light.r/3, max(1, light.r/3), color.RGBA{255, 255, 240, 255})
	}
}

func drawMoon(img *image.RGBA, width, height int) {
	cx := int(float64(width) * 0.755)
	cy := int(float64(height) * 0.205)
	radius := max(18, int(float64(height)*0.062))

	for step := 9; step >= 1; step-- {
		r := radius + step*7
		alpha := uint8(max(1, 20-step*2))
		fillCircle(img, cx, cy, r, color.RGBA{244, 224, 168, alpha})
	}
	fillCircle(img, cx, cy, radius, color.RGBA{242, 225, 181, 255})
	fillCircle(img, cx-radius/5, cy-radius/5, radius-radius/4, color.RGBA{249, 238, 203, 255})
	fillCircle(img, cx+radius/3, cy+radius/6, max(2, radius/9), color.RGBA{219, 199, 156, 90})
	fillCircle(img, cx-radius/2, cy+radius/4, max(2, radius/12), color.RGBA{216, 194, 150, 100})
	fillCircle(img, cx+radius/5, cy-radius/2, max(1, radius/14), color.RGBA{223, 202, 158, 95})
	strokeCircle(img, cx, cy, radius, color.RGBA{255, 244, 209, 110})
}

func drawStand(img *image.RGBA, x, floorY, topY, width int) {
	if topY >= floorY {
		return
	}
	shadowW := max(18, width*9)
	fillCircle(img, x, floorY+3, shadowW, color.RGBA{0, 0, 0, 38})
	line(img, x, topY, x, floorY, color.RGBA{224, 110, 93, 255}, width)
	line(img, x-width/3, topY, x-width/3, floorY, color.RGBA{255, 145, 121, 150}, max(1, width/3))
	line(img, x-width*2, floorY, x+width*2, floorY, color.RGBA{212, 98, 84, 255}, max(2, width/2))
	knob := max(5, width+2)
	fillCircle(img, x, topY, knob, color.RGBA{247, 205, 169, 255})
	fillCircle(img, x-knob/3, topY-knob/3, max(2, knob/3), color.RGBA{255, 238, 213, 255})
	strokeCircle(img, x, topY, knob, color.RGBA{76, 44, 39, 80})
}

func drawFloorBox(img *image.RGBA, width, height, horizon int) {
	x0 := int(float64(width) * 0.118)
	y0 := int(float64(height) * 0.655)
	boxW := int(float64(width) * 0.102)
	boxH := int(float64(height) * 0.135)
	fillRect(img, image.Rect(x0, y0+boxH, x0+boxW+12, y0+boxH+5), color.RGBA{0, 0, 0, 42})
	fillRect(img, image.Rect(x0, y0, x0+boxW, y0+boxH), color.RGBA{73, 142, 157, 255})
	fillRect(img, image.Rect(x0, y0, x0+boxW, y0+4), color.RGBA{150, 214, 221, 255})
	fillRect(img, image.Rect(x0, y0, x0+4, y0+boxH), color.RGBA{57, 112, 127, 255})
	for y := y0 + 12; y < y0+boxH; y += 12 {
		fillRect(img, image.Rect(x0+8, y, x0+boxW-8, y+1), color.RGBA{34, 87, 101, 90})
	}
	_ = horizon
}

func applyVignetteAndGrain(img *image.RGBA) {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	cx := float64(w) / 2
	cy := float64(h) / 2
	maxDistance := math.Hypot(cx, cy)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			distance := math.Hypot(float64(x)-cx, float64(y)-cy) / maxDistance
			shade := 1 - 0.36*smoothstep(0.38, 1.0, distance)
			noise := int((uint32(x*374761393)^uint32(y*668265263))&7) - 3
			index := y*img.Stride + x*4
			for channel := 0; channel < 3; channel++ {
				value := int(float64(img.Pix[index+channel])*shade) + noise
				if value < 0 {
					value = 0
				}
				if value > 255 {
					value = 255
				}
				img.Pix[index+channel] = uint8(value)
			}
		}
	}
}

func smoothstep(edge0, edge1, value float64) float64 {
	t := clamp01((value - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}
