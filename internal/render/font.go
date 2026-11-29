package render

var glyph5x7 = map[rune][7]string{
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "10000", "11110", "00001", "00001", "11110"},
	'6': {"01110", "10000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00001", "01110"},
	'-': {"00000", "00000", "00000", "11111", "00000", "00000", "00000"},
	'.': {"00000", "00000", "00000", "00000", "00000", "00110", "00110"},
}

func textWidth(text string, scale int) int {
	if len(text) == 0 {
		return 0
	}
	return (len(text)*6 - 1) * scale
}

func drawText(c *canvas, x, y int, text string, scale int, col rgb, alpha float64) {
	if scale < 1 {
		scale = 1
	}
	cursor := x
	for _, ch := range text {
		glyph, ok := glyph5x7[ch]
		if !ok {
			cursor += 6 * scale
			continue
		}
		for row, bits := range glyph {
			for colIndex, bit := range bits {
				if bit != '1' {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						c.blend(cursor+colIndex*scale+dx, y+row*scale+dy, col, alpha)
					}
				}
			}
		}
		cursor += 6 * scale
	}
}

func fillRect(c *canvas, x0, y0, x1, y1 int, col rgb, alpha float64) {
	for y := maxInt(y0, 0); y <= minInt(y1, c.h-1); y++ {
		for x := maxInt(x0, 0); x <= minInt(x1, c.w-1); x++ {
			c.blend(x, y, col, alpha)
		}
	}
}
