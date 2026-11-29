package main

import (
	"image"
	"image/color"
)

// sectionY is the horizontal cutting height through the equipment.
const sectionY = 14.0

// renderSection draws the true horizontal cross-section at sectionY: world X
// maps horizontally and world Z maps vertically (front of the device faces
// the top of the image). The measured front wall renders with real
// temperature colors; everything deeper is unknown interior in teal hatch,
// so the shared colorbar only ever encodes measured temperatures.
func renderSection(v *VoxelField, sc Scale) *image.RGBA {
	canvas := newCanvas()
	white := [3]uint8{228, 232, 236}
	drawText(canvas, 40, 30, 2, "SECTION VIEW - HORIZONTAL CUT AT Y=14", white)

	frame := NewFrame(panelW-barW, panelH)
	frame.reset(bgColor)

	const pixScale = 12.0
	const originX, originY = 360.0, 620.0
	toScreen := func(p Vec3) (float64, float64) {
		// Larger Z (closer to camera) renders higher on screen.
		return originX + p.X*pixScale, originY - p.Z*pixScale
	}

	teal := color.RGBA{R: 42, G: 104, B: 110, A: 255}
	tealLine := color.RGBA{R: 96, G: 168, B: 168, A: 255}
	// Wall thickness legitimately represented by measured skin temperatures.
	const skinThickness = 3.0
	iy := int((sectionY - v.Origin.Y) / v.Cell)

	for iz := 0; iz < v.NZ; iz++ {
		for ix := 0; ix < v.NX; ix++ {
			id := v.idx(ix, iy, iz)
			if !v.Solid[id] || !v.Seeded[id] {
				continue
			}
			c := v.center(ix, iy, iz)
			sx, sy := toScreen(c)
			size := pixScale * v.Cell
			// One-pixel overlap prevents rounding cracks between voxels.
			x0, y0 := int(sx-size/2)-1, int(sy-size/2)-1
			x1, y1 := int(sx+size/2)+1, int(sy+size/2)+1
			depth, hasDepth := frontSkinDepth(Component(v.Comp[id]), c)
			measured := hasDepth && depth <= skinThickness

			if measured {
				k := 1.0 - 0.05*depth
				fillRect(frame.Img, x0, y0, x1, y1, shade(sc.Color(v.Temp[id]), k))
			} else {
				fillRect(frame.Img, x0, y0, x1, y1, teal)
				drawHatch(frame.Img, x0, y0, x1, y1, tealLine)
			}
		}
	}

	blit(canvas, frame.Img, 0, 0)

	ly := panelH - 70
	fillRect(canvas, 42, ly, 42+46, ly+26, teal)
	drawHatch(canvas, 42, ly, 42+46, ly+26, tealLine)
	drawText(canvas, 100, ly+5, 2, "HATCH: UNKNOWN INTERIOR", white)
	fillRect(canvas, 380, ly, 380+46, ly+26, sc.Color((sc.MinC+sc.MaxC)/2))
	drawText(canvas, 438, ly+5, 2, "COLOR: MEASURED SURFACE SKIN", white)
	drawText(canvas, 42, 70, 2, "TOP OF VIEW = CAMERA-FACING FRONT", white)
	return canvas
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = c.R, c.G, c.B, 255
		}
	}
}

// drawHatch paints global-space 45-degree lines so every voxel-sized cell
// receives a visible stripe regardless of its screen footprint.
func drawHatch(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	const gap = 5
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if (x+y)%gap < 2 {
				o := img.PixOffset(x, y)
				img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = c.R, c.G, c.B, 255
			}
		}
	}
}
