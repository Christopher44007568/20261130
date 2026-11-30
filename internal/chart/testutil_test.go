package chart

import (
	"image"

	"colorgrade/internal/color"
)

// synthFrame builds a dark scene containing a color card at a fixed spot.
// glareCell / occludeCell are row-major indices (-1 to disable), and a
// blown-out lamp circle is painted in the top-right corner.
func synthFrame(glareCell, occludeCell int) *image.NRGBA {
	w, h := 640, 400
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	bg := color.RGB{R: 30, G: 32, B: 34}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, 255
	}

	frame := Rect{X0: 120, Y0: 180, X1: 520, Y1: 360}
	frameColor := color.RGB{R: 12, G: 12, B: 12}
	paint(img, frame, frameColor)
	grid := Rect{X0: frame.X0 + 12, Y0: frame.Y0 + 12,
		X1: frame.X1 - 12, Y1: frame.Y1 - 12}
	cellW := grid.Width() / Cols
	cellH := grid.Height() / Rows
	for idx, ref := range Reference {
		r, c := idx/Cols, idx%Cols
		cell := Rect{
			X0: grid.X0 + c*cellW + 2,
			Y0: grid.Y0 + r*cellH + 2,
			X1: grid.X0 + (c+1)*cellW - 2,
			Y1: grid.Y0 + (r+1)*cellH - 2,
		}
		paint(img, cell, ref)
		if idx == glareCell {
			paint(img, cell, color.RGB{R: 255, G: 255, B: 255})
		}
		if idx == occludeCell {
			// Pen-like dark stripe covering most of the cell.
			stripe := Rect{cell.X0, cell.Y0, cell.X1 - 4, cell.Y1}
			paint(img, stripe, color.RGB{R: 18, G: 14, B: 10})
		}
	}

	// Blown-out studio lamp: bright, near-neutral circle far from the card.
	cx, cy, rad := 560, 60, 34
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= rad*rad {
				put(img, x, y, color.RGB{R: 255, G: 255, B: 255})
			}
		}
	}
	return img
}

func paint(img *image.NRGBA, r Rect, c color.RGB) {
	for y := r.Y0; y < r.Y1; y++ {
		for x := r.X0; x < r.X1; x++ {
			put(img, x, y, c)
		}
	}
}

func put(img *image.NRGBA, x, y int, c color.RGB) {
	if x < 0 || y < 0 || x >= img.Rect.Dx() || y >= img.Rect.Dy() {
		return
	}
	i := img.PixOffset(x, y)
	img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
}
