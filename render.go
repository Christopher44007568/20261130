package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// canvas wraps an RGBA image with small drawing helpers.
type canvas struct {
	img *image.RGBA
}

func newCanvas(w, h int, bg color.RGBA) *canvas {
	c := &canvas{img: image.NewRGBA(image.Rect(0, 0, w, h))}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c.img.SetRGBA(x, y, bg)
		}
	}
	return c
}

func (c *canvas) set(x, y int, col color.RGBA) {
	if image.Pt(x, y).In(c.img.Rect) {
		c.img.SetRGBA(x, y, col)
	}
}

func (c *canvas) line(x0, y0, x1, y1 float64, col color.RGBA) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for k := 0; k <= steps; k++ {
		t := float64(k) / float64(steps)
		c.set(int(math.Round(x0+(x1-x0)*t)), int(math.Round(y0+(y1-y0)*t)), col)
	}
}

func (c *canvas) thickLine(x0, y0, x1, y1, w float64, col color.RGBA) {
	for dx := -w / 2; dx <= w/2; dx++ {
		for dy := -w / 2; dy <= w/2; dy++ {
			if dx*dx+dy*dy <= w*w/4 {
				c.line(x0+dx, y0+dy, x1+dx, y1+dy, col)
			}
		}
	}
}

func (c *canvas) fillRect(x0, y0, x1, y1 int, col color.RGBA) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.set(x, y, col)
		}
	}
}

func (c *canvas) strokeRect(cx, cy, half, angle float64, col color.RGBA) {
	ca, sa := math.Cos(angle), math.Sin(angle)
	pt := func(px, py float64) (float64, float64) {
		return cx + px*ca - py*sa, cy + px*sa + py*ca
	}
	x0, y0 := pt(-half, -half)
	x1, y1 := pt(half, -half)
	x2, y2 := pt(half, half)
	x3, y3 := pt(-half, half)
	c.thickLine(x0, y0, x1, y1, 2, col)
	c.thickLine(x1, y1, x2, y2, 2, col)
	c.thickLine(x2, y2, x3, y3, 2, col)
	c.thickLine(x3, y3, x0, y0, 2, col)
}

func (c *canvas) save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.img)
}

// viewTransform maps UV/world coordinates to pixels.
type viewTransform struct {
	minX, minY, scale, pad float64
	height                 int
}

func fitView(min, max Vec2, width, height int, pad float64) viewTransform {
	sx := (float64(width) - 2*pad) / (max.X - min.X)
	sy := (float64(height) - 2*pad) / (max.Y - min.Y)
	s := math.Min(sx, sy)
	return viewTransform{minX: min.X, minY: min.Y, scale: s, pad: pad, height: height}
}

func (t viewTransform) px(p Vec2) (float64, float64) {
	x := t.pad + (p.X-t.minX)*t.scale
	y := float64(t.height) - t.pad - (p.Y-t.minY)*t.scale // y up
	return x, y
}

var (
	colPaper  = color.RGBA{0xf5, 0xef, 0xdd, 0xff}
	colChart2 = color.RGBA{0xec, 0xe3, 0xcc, 0xff}
	colGrid   = color.RGBA{0xc9, 0xbd, 0x9e, 0xff}
	colSeam   = color.RGBA{0x8a, 0x2b, 0x2b, 0xff}
	colInk    = color.RGBA{0x2b, 0x2b, 0x2b, 0xff}
	colSeal   = color.RGBA{0xc0, 0x1e, 0x1e, 0xff}
	colCrease = color.RGBA{0x1e, 0x5a, 0xc0, 0xff}
	colLabel  = color.RGBA{0x44, 0x44, 0x44, 0xff}
)

// RenderOverview draws the full flattened scroll: both UV charts, the
// seam, creases, inscription columns and undistorted seals.
func RenderOverview(fm *FlatMap, anchors []*Anchor, path string) error {
	const W, H = 2000, 560
	min, max := fm.Bounds()
	vt := fitView(min, max, W, H, 40)
	cv := newCanvas(W, H, color.RGBA{0xdf, 0xd8, 0xc4, 0xff})

	drawChart := func(chart int, fill color.RGBA) {
		m := fm.Mesh
		i0, i1 := 0, fm.SeamCol
		if chart == 1 {
			i0, i1 = fm.SeamCol, m.NU
		}
		// fill quads
		for i := i0; i < i1; i++ {
			for j := 0; j < m.NV; j++ {
				x0, y0 := vt.px(fm.UV[chart][m.idx(i, j)])
				x1, y1 := vt.px(fm.UV[chart][m.idx(i+1, j+1)])
				ix0, ix1 := int(math.Min(x0, x1)), int(math.Max(x0, x1))
				iy0, iy1 := int(math.Min(y0, y1)), int(math.Max(y0, y1))
				cv.fillRect(ix0, iy0, ix1, iy1, fill)
			}
		}
		// grid lines
		for i := i0; i <= i1; i += 8 {
			for j := 0; j < m.NV; j++ {
				x0, y0 := vt.px(fm.UV[chart][m.idx(i, j)])
				x1, y1 := vt.px(fm.UV[chart][m.idx(i, j+1)])
				cv.line(x0, y0, x1, y1, colGrid)
			}
		}
		for j := 0; j <= m.NV; j += 8 {
			for i := i0; i < i1; i++ {
				x0, y0 := vt.px(fm.UV[chart][m.idx(i, j)])
				x1, y1 := vt.px(fm.UV[chart][m.idx(i+1, j)])
				cv.line(x0, y0, x1, y1, colGrid)
			}
		}
	}
	drawChart(0, colPaper)
	drawChart(1, colChart2)

	// Seam highlight: both sides of the cut column.
	m := fm.Mesh
	for chart := 0; chart < 2; chart++ {
		for j := 0; j < m.NV; j++ {
			x0, y0 := vt.px(fm.UV[chart][m.idx(fm.SeamCol, j)])
			x1, y1 := vt.px(fm.UV[chart][m.idx(fm.SeamCol, j+1)])
			cv.thickLine(x0, y0, x1, y1, 3, colSeam)
		}
	}

	drawAnchors(cv, vt, anchors, false)
	drawLabel(cv, 20, 20, "UNWRAPPED SCROLL - UV CHARTS (SEAM IN RED)", colLabel)
	return cv.save(path)
}

// drawAnchors renders creases, inscriptions and seals onto a canvas.
func drawAnchors(cv *canvas, vt viewTransform, anchors []*Anchor, detail bool) {
	for _, a := range anchors {
		switch a.Kind {
		case AnchorCrease:
			for k := 0; k+1 < len(a.Points); k++ {
				x0, y0 := vt.px(a.Points[k])
				x1, y1 := vt.px(a.Points[k+1])
				cv.thickLine(x0, y0, x1, y1, 2, colCrease)
			}
		case AnchorInscription:
			// Vertical column of glyph boxes, read top-to-bottom.
			cx, cy := vt.px(a.Pos)
			g := a.Size * a.Scale * vt.scale * 0.42
			for row := 0; row < 8; row++ {
				y := cy + float64(row)*(g*1.35)
				cv.fillRect(int(cx-g/2), int(y), int(cx+g/2), int(y+g), colInk)
			}
			if detail {
				drawLabel(cv, int(cx)+6, int(cy)-10, a.Label, colLabel)
			}
		case AnchorSeal:
			// Uniform scale only: the seal stays a square, never an
			// ellipse/rectangle, regardless of local surface curvature.
			cx, cy := vt.px(a.Pos)
			half := a.Size * a.Scale * vt.scale / 2
			cv.strokeRect(cx, cy, half, -a.Angle, colSeal)
			// inner cross to mimic seal-script structure
			ca, sa := math.Cos(-a.Angle), math.Sin(-a.Angle)
			cv.thickLine(cx-half*ca, cy-half*sa, cx+half*ca, cy+half*sa, 1, colSeal)
			cv.thickLine(cx-half*sa, cy+half*ca, cx+half*sa, cy-half*ca, 1, colSeal)
			drawLabel(cv, int(cx+half)+4, int(cy), a.Label, colLabel)
		}
	}
}

// RenderCreaseDetail renders a zoomed crop around the first crease,
// showing local grid deformation and nearby anchors.
func RenderCreaseDetail(fm *FlatMap, anchors []*Anchor, path string) error {
	var crease *Anchor
	for _, a := range anchors {
		if a.Kind == AnchorCrease {
			crease = a
			break
		}
	}
	if crease == nil {
		return fmt.Errorf("no crease anchor found")
	}
	center := crease.Pos
	half := Vec2{14, 18}
	min := Vec2{center.X - half.X, center.Y - half.Y}
	max := Vec2{center.X + half.X, center.Y + half.Y}

	const W, H = 900, 700
	vt := fitView(min, max, W, H, 30)
	cv := newCanvas(W, H, color.RGBA{0xe8, 0xe1, 0xcc, 0xff})

	// Local mesh grid clipped to the window.
	m := fm.Mesh
	for chart := 0; chart < 2; chart++ {
		for i := 0; i <= m.NU; i += 2 {
			for j := 0; j < m.NV; j++ {
				v0 := m.idx(i, j)
				v1 := m.idx(i, j+1)
				if !fm.Placed[chart][v0] || !fm.Placed[chart][v1] {
					continue
				}
				p0 := fm.UV[chart][v0]
				p1 := fm.UV[chart][v1]
				if !inWindow(p0, min, max) && !inWindow(p1, min, max) {
					continue
				}
				x0, y0 := vt.px(p0)
				x1, y1 := vt.px(p1)
				cv.line(x0, y0, x1, y1, colGrid)
			}
		}
		for j := 0; j <= m.NV; j += 2 {
			for i := 0; i < m.NU; i++ {
				v0 := m.idx(i, j)
				v1 := m.idx(i+1, j)
				if !fm.Placed[chart][v0] || !fm.Placed[chart][v1] {
					continue
				}
				p0 := fm.UV[chart][v0]
				p1 := fm.UV[chart][v1]
				if !inWindow(p0, min, max) && !inWindow(p1, min, max) {
					continue
				}
				x0, y0 := vt.px(p0)
				x1, y1 := vt.px(p1)
				cv.line(x0, y0, x1, y1, colGrid)
			}
		}
	}
	drawAnchors(cv, vt, anchors, true)
	drawLabel(cv, 20, 20, "CREASE DETAIL: "+crease.Label, colLabel)
	return cv.save(path)
}

func inWindow(p, min, max Vec2) bool {
	return p.X >= min.X-2 && p.X <= max.X+2 && p.Y >= min.Y-2 && p.Y <= max.Y+2
}
