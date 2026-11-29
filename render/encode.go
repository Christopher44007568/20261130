package render

import (
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
)

// WritePNG encodes a single canvas as PNG.
func WritePNG(w io.Writer, c *Canvas) error {
	return png.Encode(w, c.Img)
}

// WriteGIF encodes a frame sequence as an animated, looping GIF.
//
// The standard library's Plan 9 256-color palette acts as the quantizer
// target; Floyd-Steinberg dithering keeps the phase color blocks legible.
func WriteGIF(w io.Writer, frames []*Canvas, delayCS int) error {
	if delayCS <= 0 {
		delayCS = 8
	}

	// One shared palette derived from every frame keeps phase colors stable
	// across the animation instead of being re-quantized per frame.
	var samples [][3]uint8
	for _, f := range frames {
		// Sample every fourth pixel: solid face colors dominate these
		// renders, so dense sampling is unnecessary.
		for i := 0; i < len(f.Img.Pix); i += 16 {
			samples = append(samples, [3]uint8{
				f.Img.Pix[i], f.Img.Pix[i+1], f.Img.Pix[i+2],
			})
		}
	}
	pal := QuantizeImage(samples)

	g := &gif.GIF{
		Image:    make([]*image.Paletted, len(frames)),
		Delay:    make([]int, len(frames)),
		Disposal: make([]byte, len(frames)),
	}
	for i, f := range frames {
		dst := image.NewPaletted(f.Img.Rect, pal)
		ditherToPaletted(f.Img, dst, pal)
		g.Image[i] = dst
		g.Delay[i] = delayCS
		g.Disposal[i] = gif.DisposalBackground
	}
	return gif.EncodeAll(w, g)
}

// ditherToPaletted converts an RGBA image to a paletted image with
// Floyd-Steinberg error diffusion, implemented directly against the
// standard-library image types.
func ditherToPaletted(src *image.RGBA, dst *image.Paletted, pal color.Palette) {
	b := src.Bounds()
	// Working buffer of non-premultiplied RGB values plus diffusion error.
	type px struct{ r, g, b float64 }
	buf := make([]px, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := src.PixOffset(x, y)
			buf[(y-b.Min.Y)*b.Dx()+(x-b.Min.X)] = px{
				r: float64(src.Pix[i]),
				g: float64(src.Pix[i+1]),
				b: float64(src.Pix[i+2]),
			}
		}
	}

	addErr := func(x, y int, err px, factor float64) {
		if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
			return
		}
		p := &buf[(y-b.Min.Y)*b.Dx()+(x-b.Min.X)]
		p.r += err.r * factor
		p.g += err.g * factor
		p.b += err.b * factor
	}

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			cur := buf[(y-b.Min.Y)*b.Dx()+(x-b.Min.X)]
			idx := nearestPalette(pal, cur.r, cur.g, cur.b)
			dst.SetColorIndex(x, y, uint8(idx))

			chosen := pal[idx].(color.RGBA)
			err := px{
				r: cur.r - float64(chosen.R),
				g: cur.g - float64(chosen.G),
				b: cur.b - float64(chosen.B),
			}
			addErr(x+1, y, err, 7.0/16)
			addErr(x-1, y+1, err, 3.0/16)
			addErr(x, y+1, err, 5.0/16)
			addErr(x+1, y+1, err, 1.0/16)
		}
	}
}

func nearestPalette(pal color.Palette, r, g, b float64) int {
	best, bestDist := 0, -1.0
	for i, c := range pal {
		rgb := c.(color.RGBA)
		dr := float64(rgb.R) - r
		dg := float64(rgb.G) - g
		db := float64(rgb.B) - b
		d := dr*dr + dg*dg + db*db
		if bestDist < 0 || d < bestDist {
			bestDist, best = d, i
		}
	}
	return best
}
