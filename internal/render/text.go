package render

// DrawText renders an ASCII string at the given top-left position. Unknown
// glyphs render as spaces. scale enlarges each font pixel (1 = native 5x7).
func (fb *Framebuffer) DrawText(x, y, scale int, s string, col [3]float64) {
	cx := x
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		glyph, ok := font5x7[r]
		if !ok {
			glyph = font5x7[' ']
		}
		for colIdx := 0; colIdx < 5; colIdx++ {
			bits := glyph[colIdx]
			for row := 0; row < 7; row++ {
				// Font bytes are packed LSB=top row; reverse the bit order
				// so the on-screen row scan matches the stored glyph.
				if bits&(1<<row) != 0 {
					fb.fillRect(cx+colIdx*scale, y+row*scale, scale, scale, col)
				}
			}
		}
		cx += 6 * scale
	}
}

// TextWidth returns the pixel width of a string at the given scale.
func TextWidth(s string, scale int) int { return len(s) * 6 * scale }

func (fb *Framebuffer) fillRect(x, y, w, h int, col [3]float64) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			fb.SetPixel(x+dx, y+dy, col)
		}
	}
}

// DrawRect strokes a one-pixel rectangle outline.
func (fb *Framebuffer) DrawRect(x, y, w, h int, col [3]float64) {
	for dx := 0; dx < w; dx++ {
		fb.SetPixel(x+dx, y, col)
		fb.SetPixel(x+dx, y+h-1, col)
	}
	for dy := 0; dy < h; dy++ {
		fb.SetPixel(x, y+dy, col)
		fb.SetPixel(x+w-1, y+dy, col)
	}
}

// DrawLegend paints a vertical color bar with tick labels.
func (fb *Framebuffer) DrawLegend(x, y, w, h int, colorAt func(t float64) [3]float64, labels []string) {
	for row := 0; row < h; row++ {
		t := 1 - float64(row)/float64(h-1)
		col := colorAt(t)
		for dx := 0; dx < w; dx++ {
			fb.SetPixel(x+dx, y+row, col)
		}
	}
	fb.DrawRect(x, y, w, h, [3]float64{0.1, 0.1, 0.1})
	for i, label := range labels {
		ly := y + h - 1 - i*h/(len(labels)-1) - 4
		fb.DrawText(x+w+8, ly, 1, label, [3]float64{0.05, 0.05, 0.05})
	}
}
