// Package chart locates the color checker, measures its patches and flags
// cells that are occluded or washed out by specular glare.
package chart

import (
	"image"

	"colorgrade/internal/color"
)

// darkThreshold separates the near-black card frame from the dark gray
// studio background. Frame pixels run ~16-30 with grain while the background
// sits at 30-62; a 32 cutoff plus the high-coverage border test keeps only
// genuine frame material even when they slightly overlap.
const darkThreshold = 32

// Detect finds the ColorChecker-style target in an 8-bit image.
//
// The frame touches the dark studio background, so connected components merge
// them into one blob. Instead we build an integral image of the dark/neutral
// mask and slide landscape windows, scoring a dense dark border around a
// bright, multicolored interior.
func Detect(img *image.NRGBA) *Detection {
	w := img.Rect.Dx()
	h := img.Rect.Dy()
	dark := make([]uint8, w*h)
	integral := make([]uint32, (w+1)*(h+1))
	lumaIntegral := make([]uint32, (w+1)*(h+1))
	at := func(x, y int) color.RGB {
		i := img.PixOffset(x, y)
		return color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
	}
	for y := 0; y < h; y++ {
		rowSum := uint32(0)
		lumaRow := uint32(0)
		for x := 0; x < w; x++ {
			c := at(x, y)
			// Frame is dark AND nearly neutral; colored dark hair is excluded.
			if max(c.R, c.G, c.B) <= darkThreshold && neutral(c) {
				dark[y*w+x] = 1
				rowSum++
			}
			integral[(y+1)*(w+1)+(x+1)] = integral[y*(w+1)+(x+1)] + rowSum
			lumaRow += uint32(color.Luminance(c) * 255)
			lumaIntegral[(y+1)*(w+1)+(x+1)] = lumaIntegral[y*(w+1)+(x+1)] + lumaRow
		}
	}

	frame, score := searchFrame(integral, lumaIntegral, img, w, h)
	if score < 0.5 {
		return &Detection{Confidence: 0}
	}

	grid := locateGrid(frame, dark, w)
	if grid.Width() < Cols*4 || grid.Height() < Rows*4 {
		return &Detection{Frame: frame, Confidence: 0.2}
	}
	frame = snapFrame(frame, grid)

	d := &Detection{Frame: frame, Grid: grid, Confidence: score}
	d.measure(img)
	return d
}

func neutral(c color.RGB) bool {
	mx := max(c.R, c.G, c.B)
	mn := min(c.R, c.G, c.B)
	return int(mx)-int(mn) <= 14
}

// rectCount sums mask pixels inside r using the integral image.
func rectCount(integral []uint32, w int, r Rect) uint32 {
	return integral[r.Y1*(w+1)+r.X1] -
		integral[r.Y0*(w+1)+r.X1] -
		integral[r.Y1*(w+1)+r.X0] +
		integral[r.Y0*(w+1)+r.X0]
}
