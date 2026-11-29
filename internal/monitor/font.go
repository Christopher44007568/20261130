package monitor

import (
	"image"
	"image/color"
	"strings"
)

// The standard library does not ship a raster text renderer. The monitor
// burns compact 5x7 glyphs directly into the PNG so exported frames remain
// identical on every machine and need no font files.
var glyphs = map[rune][7]uint8{
	' ':  {0, 0, 0, 0, 0, 0, 0},
	'.':  {0, 0, 0, 0, 0, 12, 12},
	',':  {0, 0, 0, 0, 4, 4, 8},
	':':  {0, 12, 12, 0, 12, 12, 0},
	'-':  {0, 0, 0, 14, 0, 0, 0},
	'+':  {0, 4, 4, 31, 4, 4, 0},
	'/':  {1, 1, 2, 4, 8, 16, 16},
	'\\': {16, 16, 8, 4, 2, 1, 1},
	'%':  {25, 26, 2, 4, 8, 11, 19},
	'(':  {2, 4, 8, 8, 8, 4, 2},
	')':  {8, 4, 2, 2, 2, 4, 8},
	'[':  {14, 8, 8, 8, 8, 8, 14},
	']':  {14, 2, 2, 2, 2, 2, 14},
	'<':  {2, 4, 8, 16, 8, 4, 2},
	'>':  {8, 4, 2, 1, 2, 4, 8},
	'=':  {0, 31, 0, 31, 0, 0, 0},
	'_':  {0, 0, 0, 0, 0, 0, 31},
	'!':  {4, 4, 4, 4, 4, 0, 4},
	'?':  {14, 17, 1, 2, 4, 0, 4},
	'#':  {10, 31, 10, 10, 31, 10, 0},
	'*':  {0, 21, 14, 31, 14, 21, 0},
	'|':  {4, 4, 4, 4, 4, 4, 4},
	'0':  {14, 17, 19, 21, 25, 17, 14},
	'1':  {4, 12, 4, 4, 4, 4, 14},
	'2':  {14, 17, 1, 6, 8, 16, 31},
	'3':  {31, 2, 4, 2, 1, 17, 14},
	'4':  {2, 6, 10, 18, 31, 2, 2},
	'5':  {31, 16, 30, 1, 1, 17, 14},
	'6':  {14, 16, 16, 30, 17, 17, 14},
	'7':  {31, 1, 2, 4, 8, 8, 8},
	'8':  {14, 17, 17, 14, 17, 17, 14},
	'9':  {14, 17, 17, 15, 1, 1, 14},
	'A':  {14, 17, 17, 31, 17, 17, 17},
	'B':  {30, 17, 17, 30, 17, 17, 30},
	'C':  {14, 17, 16, 16, 16, 17, 14},
	'D':  {30, 17, 17, 17, 17, 17, 30},
	'E':  {31, 16, 16, 30, 16, 16, 31},
	'F':  {31, 16, 16, 30, 16, 16, 16},
	'G':  {14, 17, 16, 23, 17, 17, 15},
	'H':  {17, 17, 17, 31, 17, 17, 17},
	'I':  {14, 4, 4, 4, 4, 4, 14},
	'J':  {7, 2, 2, 2, 2, 18, 12},
	'K':  {17, 18, 20, 24, 20, 18, 17},
	'L':  {16, 16, 16, 16, 16, 16, 31},
	'M':  {17, 27, 21, 21, 17, 17, 17},
	'N':  {17, 25, 25, 21, 19, 19, 17},
	'O':  {14, 17, 17, 17, 17, 17, 14},
	'P':  {30, 17, 17, 30, 16, 16, 16},
	'Q':  {14, 17, 17, 17, 21, 18, 13},
	'R':  {30, 17, 17, 30, 20, 18, 17},
	'S':  {15, 16, 16, 14, 1, 1, 30},
	'T':  {31, 4, 4, 4, 4, 4, 4},
	'U':  {17, 17, 17, 17, 17, 17, 14},
	'V':  {17, 17, 17, 17, 17, 10, 4},
	'W':  {17, 17, 17, 21, 21, 27, 17},
	'X':  {17, 17, 10, 4, 10, 17, 17},
	'Y':  {17, 17, 10, 4, 4, 4, 4},
	'Z':  {31, 1, 2, 4, 8, 16, 31},
	'°':  {12, 18, 18, 12, 0, 0, 0},
	'∞':  {0, 0, 10, 21, 10, 0, 0},
}

// DrawText renders uppercase ASCII text at an integer pixel scale.
func DrawText(dst *image.RGBA, x, y int, text string, scale int, col color.RGBA) {
	if scale < 1 || dst == nil {
		return
	}
	cx := x
	for _, r := range strings.ToUpper(text) {
		glyph, ok := glyphs[r]
		if !ok {
			glyph = glyphs['?']
		}
		for row, bits := range glyph {
			for column := 0; column < 5; column++ {
				if bits&(1<<uint(4-column)) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px := cx + column*scale + dx
						py := y + row*scale + dy
						if image.Pt(px, py).In(dst.Rect) {
							dst.SetRGBA(px, py, col)
						}
					}
				}
			}
		}
		cx += 6 * scale
	}
}

// DrawTextShadow keeps HUD labels legible over bright parts of the plate.
func DrawTextShadow(dst *image.RGBA, x, y int, text string, scale int, col color.RGBA) {
	shadow := color.RGBA{0, 0, 0, 190}
	for oy := 1; oy <= max(1, scale/2); oy++ {
		for ox := 1; ox <= max(1, scale/2); ox++ {
			DrawText(dst, x+ox, y+oy, text, scale, shadow)
		}
	}
	DrawText(dst, x, y, text, scale, col)
}

// TextWidth reports the advance of text at a given pixel scale.
func TextWidth(text string, scale int) int {
	if text == "" || scale < 1 {
		return 0
	}
	return (len([]rune(text))*6 - 1) * scale
}
