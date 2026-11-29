package main

import (
	"image"
	"image/color"
)

// renderZoom builds the 1536x1536 local magnification. Each source pixel
// becomes a constant 4x4 block (nearest-neighbour geometry), so the weave
// density and the ragged hole edges are preserved exactly rather than
// interpolated away. A gentle chroma boost makes the two yarn systems easier
// to inspect without inventing new threads.
func renderZoom(faded *image.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, zoomSize, zoomSize))
	for sy := 0; sy < fragmentSize; sy++ {
		for sx := 0; sx < fragmentSize; sx++ {
			c := faded.RGBAAt(sx, sy)
			boosted := enhanceChroma(rgb{
				float64(c.R), float64(c.G), float64(c.B),
			})
			block := color.RGBA{
				clamp8(boosted.R), clamp8(boosted.G), clamp8(boosted.B), 255,
			}
			for dy := 0; dy < zoomScale; dy++ {
				for dx := 0; dx < zoomScale; dx++ {
					out.SetRGBA(sx*zoomScale+dx, sy*zoomScale+dy, block)
				}
			}
		}
	}
	return out
}

// enhanceChroma pushes warm pixels toward red and cool pixels toward blue
// around their own luminance, never touching brightness or geometry.
func enhanceChroma(c rgb) rgb {
	lum := 0.299*c.R + 0.587*c.G + 0.114*c.B
	if lum < 26 {
		// Deep voids and contact shadows are darkened slightly only.
		return rgb{c.R * 0.85, c.G * 0.85, c.B * 0.85}
	}
	k := 1.22
	var r, g, b float64
	if c.R >= c.B {
		r = lum + (c.R-lum)*k
		g = lum + (c.G-lum)*0.8
		b = lum + (c.B-lum)*0.7
	} else {
		r = lum + (c.R-lum)*0.7
		g = lum + (c.G-lum)*0.85
		b = lum + (c.B-lum)*k
	}
	return rgb{r, g, b}
}
