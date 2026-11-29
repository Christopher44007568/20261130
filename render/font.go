package render

// A compact 3x5 bitmap font. Only the glyphs used by frame labels, phase
// names and the legend are defined; unknown characters render as spaces.
var glyphs3x5 = map[rune][5]string{
	' ': {"   ", "   ", "   ", "   ", "   "},
	'A': {" # ", "# #", "###", "# #", "# #"},
	'B': {"## ", "# #", "## ", "# #", "## "},
	'C': {" ##", "#  ", "#  ", "#  ", " ##"},
	'D': {"## ", "# #", "# #", "# #", "## "},
	'E': {"###", "#  ", "## ", "#  ", "###"},
	'F': {"###", "#  ", "## ", "#  ", "#  "},
	'G': {" ##", "#  ", "# #", "# #", " ##"},
	'H': {"# #", "# #", "###", "# #", "# #"},
	'I': {"###", " # ", " # ", " # ", "###"},
	'K': {"# #", "# #", "## ", "# #", "# #"},
	'L': {"#  ", "#  ", "#  ", "#  ", "###"},
	'M': {"# #", "###", "###", "# #", "# #"},
	'N': {"# #", "###", "###", "###", "# #"},
	'O': {" # ", "# #", "# #", "# #", " # "},
	'P': {"## ", "# #", "## ", "#  ", "#  "},
	'R': {"## ", "# #", "## ", "# #", "# #"},
	'S': {" ##", "#  ", " # ", "  #", "## "},
	'T': {"###", " # ", " # ", " # ", " # "},
	'U': {"# #", "# #", "# #", "# #", " # "},
	'Y': {"# #", "# #", " # ", " # ", " # "},
	'0': {" # ", "# #", "# #", "# #", " # "},
	'1': {" # ", "## ", " # ", " # ", "###"},
	'2': {"## ", "  #", " # ", "#  ", "###"},
	'3': {"## ", "  #", " # ", "  #", "## "},
	'4': {"# #", "# #", "###", "  #", "  #"},
	'5': {"###", "#  ", "## ", "  #", "## "},
	'6': {" ##", "#  ", "## ", "# #", " # "},
	'7': {"###", "  #", " # ", " # ", " # "},
	'8': {" # ", "# #", " # ", "# #", " # "},
	'9': {" # ", "# #", " ##", "  #", "## "},
	'-': {"   ", "   ", "###", "   ", "   "},
	'/': {"  #", "  #", " # ", "#  ", "#  "},
	':': {"   ", " # ", "   ", " # ", "   "},
}

const (
	glyphW = 3
	glyphH = 5
)

// DrawText renders s at (x, y) with each pixel scaled to scale x scale
// logical pixels.
func (c *Canvas) DrawText(x, y, scale int, s string, col RGBA) {
	cx := x
	for _, r := range s {
		g, ok := glyphs3x5[r]
		if !ok {
			g = glyphs3x5[' ']
		}
		for row := 0; row < glyphH; row++ {
			for gx := 0; gx < glyphW; gx++ {
				if g[row][gx] == '#' {
					c.Rect(cx+gx*scale, y+row*scale, scale, scale, col)
				}
			}
		}
		cx += (glyphW + 1) * scale
	}
}

// TextWidth returns the pixel width of s at the given scale.
func TextWidth(s string, scale int) int {
	return len(s) * (glyphW + 1) * scale
}
