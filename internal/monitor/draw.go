package monitor

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

var (
	colFrame   = color.RGBA{224, 255, 90, 255}
	colAction  = color.RGBA{70, 235, 160, 255}
	colTitle   = color.RGBA{239, 159, 255, 255}
	colText    = color.RGBA{242, 244, 232, 255}
	colMuted   = color.RGBA{151, 168, 181, 255}
	colAccent  = color.RGBA{255, 184, 76, 255}
	colMagenta = color.RGBA{255, 126, 203, 255}
	colCyan    = color.RGBA{98, 224, 255, 255}
	colShadow  = color.RGBA{0, 0, 0, 165}
)

func fillRect(dst *image.RGBA, rect image.Rectangle, col color.RGBA) {
	if dst == nil || rect.Empty() {
		return
	}
	// image.RGBA values are alpha-premultiplied. RGBA literals with an alpha
	// below 255 are not, so convert before compositing to avoid additive color
	// fringes around HUD lines and soft scene glows.
	nonPremultiplied := color.NRGBA{R: col.R, G: col.G, B: col.B, A: col.A}
	draw.Draw(dst, rect.Intersect(dst.Rect), &image.Uniform{C: nonPremultiplied}, image.Point{}, draw.Over)
}

func fillOpaque(dst *image.RGBA, rect image.Rectangle, col color.RGBA) {
	if dst == nil || rect.Empty() {
		return
	}
	nonPremultiplied := color.NRGBA{R: col.R, G: col.G, B: col.B, A: col.A}
	draw.Draw(dst, rect.Intersect(dst.Rect), &image.Uniform{C: nonPremultiplied}, image.Point{}, draw.Src)
}

func strokeRect(dst *image.RGBA, rect image.Rectangle, col color.RGBA, width int) {
	if rect.Empty() || width < 1 {
		return
	}
	fillRect(dst, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+width), col)
	fillRect(dst, image.Rect(rect.Min.X, rect.Max.Y-width, rect.Max.X, rect.Max.Y), col)
	fillRect(dst, image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+width, rect.Max.Y), col)
	fillRect(dst, image.Rect(rect.Max.X-width, rect.Min.Y, rect.Max.X, rect.Max.Y), col)
}

func line(dst *image.RGBA, x0, y0, x1, y1 int, col color.RGBA, width int) {
	if width < 1 {
		width = 1
	}
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	half := width / 2
	for {
		fillRect(dst, image.Rect(x0-half, y0-half, x0-half+width, y0-half+width), col)
		if x0 == x1 && y0 == y1 {
			break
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

func dashedLine(dst *image.RGBA, x0, y0, x1, y1 int, col color.RGBA, dash, gap int) {
	if dash < 1 {
		dash = 1
	}
	if gap < 1 {
		gap = 1
	}
	length := int(math.Hypot(float64(x1-x0), float64(y1-y0)))
	if length == 0 {
		return
	}
	for pos := 0; pos < length; pos += dash + gap {
		end := min(pos+dash, length)
		ax := x0 + (x1-x0)*pos/length
		ay := y0 + (y1-y0)*pos/length
		bx := x0 + (x1-x0)*end/length
		by := y0 + (y1-y0)*end/length
		line(dst, ax, ay, bx, by, col, 1)
	}
}

func fillCircle(dst *image.RGBA, cx, cy, radius int, col color.RGBA) {
	if radius < 1 {
		return
	}
	for y := -radius; y <= radius; y++ {
		half := int(math.Sqrt(float64(radius*radius - y*y)))
		fillRect(dst, image.Rect(cx-half, cy+y, cx+half+1, cy+y+1), col)
	}
}

func strokeCircle(dst *image.RGBA, cx, cy, radius int, col color.RGBA) {
	if radius < 1 {
		return
	}
	steps := max(48, radius*8)
	lastX := cx + radius
	lastY := cy
	for step := 1; step <= steps; step++ {
		angle := 2 * math.Pi * float64(step) / float64(steps)
		x := cx + int(math.Round(float64(radius)*math.Cos(angle)))
		y := cy + int(math.Round(float64(radius)*math.Sin(angle)))
		line(dst, lastX, lastY, x, y, col, 1)
		lastX, lastY = x, y
	}
}

func fillTriangle(dst *image.RGBA, ax, ay, bx, by, cx, cy int, col color.RGBA) {
	minY := min(ay, by, cy)
	maxY := max(ay, by, cy)
	for y := minY; y <= maxY; y++ {
		left := math.MaxFloat64
		right := -math.MaxFloat64
		edges := [3][4]int{{ax, ay, bx, by}, {bx, by, cx, cy}, {cx, cy, ax, ay}}
		for _, edge := range edges {
			x0, y0, x1, y1 := edge[0], edge[1], edge[2], edge[3]
			if y0 == y1 || y < min(y0, y1) || y > max(y0, y1) {
				continue
			}
			t := float64(y-y0) / float64(y1-y0)
			x := float64(x0) + float64(x1-x0)*t
			left = math.Min(left, x)
			right = math.Max(right, x)
		}
		if left <= right {
			fillRect(dst, image.Rect(int(left), y, int(right)+1, y+1), col)
		}
	}
}

func gradientRect(dst *image.RGBA, rect image.Rectangle, top, bottom color.RGBA) {
	if rect.Empty() || rect.Dy() <= 0 {
		return
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		t := float64(y-rect.Min.Y) / float64(max(1, rect.Dy()-1))
		col := lerpColor(top, bottom, t)
		fillOpaque(dst, image.Rect(rect.Min.X, y, rect.Max.X, y+1), col)
	}
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	t = clamp01(t)
	return color.RGBA{
		R: uint8(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		G: uint8(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		B: uint8(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
		A: uint8(math.Round(float64(a.A) + (float64(b.A)-float64(a.A))*t)),
	}
}

func withAlpha(col color.RGBA, alpha uint8) color.RGBA {
	col.A = alpha
	return col
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
