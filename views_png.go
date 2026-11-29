package main

import (
	"image/color"
	"math"
)

// RenderMultiViewPNG draws the same four orthographic views as the SVG
// sheet, rasterized with the built-in canvas: front, side, top and
// oblique projections of the curved surface with all anchors.
func RenderMultiViewPNG(m *Mesh, anchors []*Anchor, path string) error {
	const panelW, panelH = 640, 440
	views := []viewDef{
		{"FRONT (UNROLLED FACE)", func(p Vec3) Vec3 { return p }, 0, 0},
		{"SIDE", func(p Vec3) Vec3 { return rotY(p, math.Pi/2) }, panelW, 0},
		{"TOP", func(p Vec3) Vec3 { return rotX(p, -math.Pi/2) }, 0, panelH},
		{"OBLIQUE", func(p Vec3) Vec3 {
			return rotX(rotY(p, 0.7), -0.45)
		}, panelW, panelH},
	}
	cv := newCanvas(panelW*2, panelH*2, color.RGBA{0xf7, 0xf4, 0xea, 0xff})
	colMesh := color.RGBA{0x8f, 0xae, 0x8f, 0xff}

	for _, vw := range views {
		minX, maxX := math.Inf(1), math.Inf(-1)
		minY, maxY := math.Inf(1), math.Inf(-1)
		for _, p := range m.Points {
			q := vw.rotation(p)
			minX = math.Min(minX, q.X)
			maxX = math.Max(maxX, q.X)
			minY = math.Min(minY, q.Y)
			maxY = math.Max(maxY, q.Y)
		}
		pad := 34.0
		sx := (panelW - 2*pad) / (maxX - minX)
		sy := (panelH - 2*pad) / (maxY - minY)
		s := math.Min(sx, sy)
		proj := func(p Vec3) (float64, float64) {
			q := vw.rotation(p)
			x := vw.ox + pad + (q.X-minX)*s
			y := vw.oy + panelH - pad - (q.Y-minY)*s
			return x, y
		}
		// panel frame and title
		x0 := int(vw.ox)
		y0 := int(vw.oy)
		frame := color.RGBA{0xbb, 0xbb, 0xbb, 0xff}
		cv.line(vw.ox, vw.oy, vw.ox+panelW, vw.oy, frame)
		cv.line(vw.ox, vw.oy+panelH, vw.ox+panelW, vw.oy+panelH, frame)
		cv.line(vw.ox, vw.oy, vw.ox, vw.oy+panelH, frame)
		cv.line(vw.ox+panelW, vw.oy, vw.ox+panelW, vw.oy+panelH, frame)
		drawLabel(cv, x0+10, y0+8, vw.name, colLabel)

		// wireframe
		for i := 0; i <= m.NU; i += 4 {
			for j := 0; j < m.NV; j++ {
				xa, ya := proj(m.At(i, j))
				xb, yb := proj(m.At(i, j+1))
				cv.line(xa, ya, xb, yb, colMesh)
			}
		}
		for j := 0; j <= m.NV; j += 4 {
			for i := 0; i < m.NU; i++ {
				xa, ya := proj(m.At(i, j))
				xb, yb := proj(m.At(i+1, j))
				cv.line(xa, ya, xb, yb, colMesh)
			}
		}
		// anchors
		for _, a := range anchors {
			switch a.Kind {
			case AnchorSeal:
				x, y := proj(m.Surf.Eval(a.U, a.V))
				cv.strokeRect(x, y, 5, math.Pi/4, colSeal)
				drawLabel(cv, int(x)+8, int(y)-3, a.Label, colSeal)
			case AnchorInscription:
				x, y := proj(m.Surf.Eval(a.U, a.V))
				cv.fillRect(int(x)-2, int(y)-2, int(x)+2, int(y)+2, colInk)
			case AnchorCrease:
				const n = 24
				for k := 0; k < n; k++ {
					v0 := 0.06 + 0.88*float64(k)/float64(n)
					v1 := 0.06 + 0.88*float64(k+1)/float64(n)
					w0 := 0.006 * math.Sin(float64(k)*1.7)
					w1 := 0.006 * math.Sin(float64(k+1)*1.7)
					xa, ya := proj(m.Surf.Eval(a.U+w0, v0))
					xb, yb := proj(m.Surf.Eval(a.U+w1, v1))
					cv.thickLine(xa, ya, xb, yb, 1.5, colCrease)
				}
			}
		}
	}
	return cv.save(path)
}
