package main

import "math"

func fillImage(im *Image, c Color) {
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			im.Set(x, y, c)
		}
	}
}

func fillRect(im *Image, x, y, w, h int, c Color) {
	x0, y0 := maxInt(0, x), maxInt(0, y)
	x1, y1 := minInt(im.W, x+w), minInt(im.H, y+h)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			im.Set(px, py, c)
		}
	}
}

func fillRectAlpha(im *Image, x, y, w, h int, c Color, alpha float64) {
	for py := maxInt(0, y); py < minInt(im.H, y+h); py++ {
		for px := maxInt(0, x); px < minInt(im.W, x+w); px++ {
			im.Blend(px, py, c, alpha)
		}
	}
}

func fillRounded(im *Image, x, y, w, h, radius int, c Color) {
	for py := maxInt(0, y); py < minInt(im.H, y+h); py++ {
		for px := maxInt(0, x); px < minInt(im.W, x+w); px++ {
			if insideRounded(px-x, py-y, w, h, radius) {
				im.Set(px, py, c)
			}
		}
	}
}

func drawLine(im *Image, x0, y0, x1, y1 int, c Color, alpha float64) {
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
	for {
		im.Blend(x0, y0, c, alpha)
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

func drawDashedLine(im *Image, x0, y0, x1, y1, dash, gap int, c Color, alpha float64) {
	dx, dy := x1-x0, y1-y0
	length := int(math.Hypot(float64(dx), float64(dy)))
	if length == 0 {
		return
	}
	for d := 0; d <= length; d += dash + gap {
		t0 := float64(d) / float64(length)
		t1 := float64(minInt(d+dash, length)) / float64(length)
		drawLine(im,
			x0+int(float64(dx)*t0), y0+int(float64(dy)*t0),
			x0+int(float64(dx)*t1), y0+int(float64(dy)*t1),
			c, alpha)
	}
}

func drawCircle(im *Image, cx, cy, radius int, c Color, alpha float64) {
	r2 := radius * radius
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				im.Blend(x, y, c, alpha)
			}
		}
	}
}

func drawRing(im *Image, cx, cy, radius int, c Color, alpha float64) {
	outer := radius * radius
	inner := (radius - 2) * (radius - 2)
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= outer && d2 >= inner {
				im.Blend(x, y, c, alpha)
			}
		}
	}
}

func pasteRounded(dst *Image, x, y int, src *Image, radius int) {
	for sy := 0; sy < src.H; sy++ {
		for sx := 0; sx < src.W; sx++ {
			if !insideRounded(sx, sy, src.W, src.H, radius) {
				continue
			}
			dst.Set(x+sx, y+sy, src.Get(sx, sy))
		}
	}
}

func strokeRounded(im *Image, x, y, w, h, radius int, c Color, alpha float64) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			edgeX := px == x || px == x+w-1
			edgeY := py == y || py == y+h-1
			if !edgeX && !edgeY {
				continue
			}
			if insideRounded(px-x, py-y, w, h, radius) {
				im.Blend(px, py, c, alpha)
			}
		}
	}
}

func insideRounded(x, y, w, h, r int) bool {
	if x < 0 || y < 0 || x >= w || y >= h {
		return false
	}
	if r <= 0 {
		return true
	}
	cx := x
	if x >= w-r {
		cx = w - 1 - x
	}
	cy := y
	if y >= h-r {
		cy = h - 1 - y
	}
	if cx >= r || cy >= r {
		return true
	}
	dx, dy := r-cx-1, r-cy-1
	return dx*dx+dy*dy <= r*r
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
