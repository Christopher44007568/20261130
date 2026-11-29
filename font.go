package main

import "image/color"

// Tiny 3x5 bitmap font for Strahler order labels; zero dependencies.
var digitGlyphs = [10][5]string{
	{"###", "#.#", "#.#", "#.#", "###"},
	{".#.", "##.", ".#.", ".#.", "###"},
	{"###", "..#", "###", "#..", "###"},
	{"###", "..#", ".##", "..#", "###"},
	{"#.#", "#.#", "###", "..#", "..#"},
	{"###", "#..", "###", "..#", "###"},
	{"###", "#..", "###", "#.#", "###"},
	{"###", "..#", ".#.", ".#.", ".#."},
	{"###", "#.#", "###", "#.#", "###"},
	{"###", "#.#", "###", "..#", "###"},
}

// drawDigit paints one digit at pixel (px, py) scaled by s.
func (v *View) drawDigit(px, py, s, d int, c color.RGBA) {
	if d < 0 || d > 9 {
		return
	}
	g := digitGlyphs[d]
	for row := 0; row < 5; row++ {
		for col := 0; col < 3; col++ {
			if g[row][col] != '#' {
				continue
			}
			for dy := 0; dy < s; dy++ {
				for dx := 0; dx < s; dx++ {
					v.set(px+col*s+dx, py+row*s+dy, c)
				}
			}
		}
	}
}

// drawNumber paints a non-negative integer right-aligned ending at px.
func (v *View) drawNumber(px, py, s, val int, c color.RGBA) {
	if val == 0 {
		v.drawDigit(px-3*s, py, s, 0, c)
		return
	}
	x := px
	for val > 0 {
		x -= 3 * s
		v.drawDigit(x, py, s, val%10, c)
		val /= 10
		x -= s
	}
}
