package main

import (
	"image"
	"image/color"
)

const (
	sheetW = 1968
	sheetH = 864
	panel  = fragmentSize
	margin = 16
	gap    = 16
	labelH = 24
)

type sheet struct {
	img *image.RGBA
}

func newSheet() *sheet {
	s := &sheet{img: image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))}
	bg := color.RGBA{31, 31, 36, 255}
	for i := range s.img.Pix {
		s.img.Pix[i] = 0
	}
	for y := 0; y < sheetH; y++ {
		for x := 0; x < sheetW; x++ {
			s.img.SetRGBA(x, y, bg)
		}
	}
	return s
}

func (s *sheet) set(x, y int, c [3]uint8) {
	if x < 0 || y < 0 || x >= sheetW || y >= sheetH {
		return
	}
	s.img.SetRGBA(x, y, color.RGBA{c[0], c[1], c[2], 255})
}

func (s *sheet) paste(x, y int, src *image.RGBA) {
	b := src.Bounds()
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			s.img.SetRGBA(x+px-b.Min.X, y+py-b.Min.Y, src.RGBAAt(px, py))
		}
	}
}

func (s *sheet) hline(y int) {
	for x := 0; x < sheetW; x++ {
		s.set(x, y, [3]uint8{58, 58, 66})
	}
}

// buildContactSheet arranges the four required views. The zoom view is a
// centre crop of the 4x magnification, shown at native pixel-block scale.
func buildContactSheet(orig, mask, rec *image.RGBA, zoom *image.RGBA) *image.RGBA {
	s := newSheet()
	white := [3]uint8{228, 228, 232}

	col1 := margin
	col2 := margin + panel + gap
	topY := labelH + 16
	botY := topY + panel + labelH

	place := func(x, y int, title string, src *image.RGBA) {
		drawText(s, x, y-labelH+6, 2, title, white)
		s.paste(x, y, src)
	}

	place(col1, topY, "ORIGINAL", orig)
	place(col2, topY, "DAMAGE MASK", mask)
	place(col1, botY, "RESTORED", rec)

	// Zoom panel: crop of the magnified image centred on an intact weave
	// region (between the two holes), fitted to a 384-pixel box.
	drawText(s, col2, botY-labelH+6, 2, "ZOOM X 4", white)
	crop := cropAt(zoom, panel, 110*zoomScale, 70*zoomScale)
	s.paste(col2, botY, crop)

	s.hline(topY - 12)
	s.hline(botY - 12)
	return s.img
}

// cropAt extracts a size x size region centred at (cx,cy) in src, clamped to
// the image bounds.
func cropAt(src *image.RGBA, size, cx, cy int) *image.RGBA {
	b := src.Bounds()
	startX := cx - size/2
	startY := cy - size/2
	if startX < b.Min.X {
		startX = b.Min.X
	}
	if startY < b.Min.Y {
		startY = b.Min.Y
	}
	if startX+size > b.Max.X {
		startX = b.Max.X - size
	}
	if startY+size > b.Max.Y {
		startY = b.Max.Y - size
	}
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			out.SetRGBA(x, y, src.RGBAAt(startX+x, startY+y))
		}
	}
	return out
}
