package chart

import (
	"image"
	"sort"

	"colorgrade/internal/color"
)

const (
	darkLumCutoff   = 0.12 // below this luma a cell pixel counts as occlusion
	glareChanCutoff = 248  // every channel at/above this is a clipped highlight
	darkFracLimit   = 0.18 // cell rejected for statistics above this occlusion
	glareFracLimit  = 0.08 // cell rejected for white-point use above this glare
)

// locateGrid walks inward from the frame edges while the dark-pixel fraction
// stays high. The first light column/row on each side is the patch area.
func locateGrid(frame Rect, dark []uint8, stride int) Rect {
	colFrac := func(x int) float64 {
		n := 0
		for y := frame.Y0; y < frame.Y1; y++ {
			if dark[y*stride+x] == 1 {
				n++
			}
		}
		return float64(n) / float64(frame.Height())
	}
	rowFrac := func(y int) float64 {
		n := 0
		for x := frame.X0; x < frame.X1; x++ {
			if dark[y*stride+x] == 1 {
				n++
			}
		}
		return float64(n) / float64(frame.Width())
	}

	g := frame
	for g.X0 < g.X1 && colFrac(g.X0) >= 0.35 {
		g.X0++
	}
	for g.X1 > g.X0 && colFrac(g.X1-1) >= 0.35 {
		g.X1--
	}
	for g.Y0 < g.Y1 && rowFrac(g.Y0) >= 0.35 {
		g.Y0++
	}
	for g.Y1 > g.Y0 && rowFrac(g.Y1-1) >= 0.35 {
		g.Y1--
	}
	return g
}

// snapFrame pulls an over-extended frame back around the located grid.
// Projection pairing can stretch the bottom or right edge into dark
// background when an occluder breaks that frame edge; the measured patch
// grid is reliable, so the frame is rebuilt one border thickness around it.
func snapFrame(frame, grid Rect) Rect {
	if grid.Width() < Cols*4 || grid.Height() < Rows*4 {
		return frame
	}
	// Estimate border thickness from the two edges that are usually intact
	// (top and left), then apply the same thickness on every side.
	top := grid.Y0 - frame.Y0
	left := grid.X0 - frame.X0
	thick := (top + left) / 2
	if thick < 4 || thick > grid.Height()/Rows {
		thick = max(4, grid.Width()/Cols/8)
	}
	return Rect{
		X0: grid.X0 - thick,
		Y0: grid.Y0 - thick,
		X1: grid.X1 + thick,
		Y1: grid.Y1 + thick,
	}
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (d *Detection) measure(img *image.NRGBA) {
	gw := d.Grid.Width()
	gh := d.Grid.Height()
	cellW := gw / Cols
	cellH := gh / Rows

	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			cell := Rect{
				X0: d.Grid.X0 + c*cellW,
				Y0: d.Grid.Y0 + r*cellH,
				X1: d.Grid.X0 + (c+1)*cellW,
				Y1: d.Grid.Y0 + (r+1)*cellH,
			}
			// Inset keeps dark grid gutters out of the measurement.
			mx := cell.Width() * 15 / 100
			my := cell.Height() * 15 / 100
			inner := Rect{X0: cell.X0 + mx, Y0: cell.Y0 + my,
				X1: cell.X1 - mx, Y1: cell.Y1 - my}

			var rs, gs, bs []uint16
			darkN, glareN, total := 0, 0, 0
			for y := inner.Y0; y < inner.Y1; y++ {
				for x := inner.X0; x < inner.X1; x++ {
					i := img.PixOffset(x, y)
					px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
					total++
					if color.Luminance(px) < darkLumCutoff {
						darkN++
						continue
					}
					if px.R >= glareChanCutoff && px.G >= glareChanCutoff && px.B >= glareChanCutoff {
						glareN++
						continue
					}
					rs = append(rs, uint16(px.R))
					gs = append(gs, uint16(px.G))
					bs = append(bs, uint16(px.B))
				}
			}

			p := Patch{Row: r, Col: c, Rect: cell}
			p.DarkFraction = float64(darkN) / float64(total)
			p.GlareFraction = float64(glareN) / float64(total)
			switch {
			case p.GlareFraction >= glareFracLimit:
				p.Status = StatusGlare
			case p.DarkFraction >= darkFracLimit || len(rs) < total/3:
				p.Status = StatusOccluded
			default:
				p.Status = StatusOK
			}
			if len(rs) > 0 {
				p.Median = color.RGB{
					R: uint8(medianU16(rs)),
					G: uint8(medianU16(gs)),
					B: uint8(medianU16(bs)),
				}
			}
			d.Patches[r*Cols+c] = p
		}
	}
}

func medianU16(xs []uint16) uint16 {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	n := len(xs)
	if n%2 == 1 {
		return xs[n/2]
	}
	return (xs[n/2-1] + xs[n/2]) / 2
}
