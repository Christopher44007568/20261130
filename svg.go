package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

// viewDef describes one orthographic camera for the multi-view sheet.
type viewDef struct {
	name     string
	rotation func(Vec3) Vec3 // world -> camera space (x right, y up)
	ox, oy   float64         // panel origin in the SVG canvas
}

func rotY(p Vec3, a float64) Vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return Vec3{c*p.X + s*p.Z, p.Y, -s*p.X + c*p.Z}
}

func rotX(p Vec3, a float64) Vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return Vec3{p.X, c*p.Y - s*p.Z, s*p.Y + c*p.Z}
}

// RenderMultiView writes an SVG sheet with four orthographic views of
// the curved surface mesh and its anchors: front, side, top, oblique.
func RenderMultiView(m *Mesh, anchors []*Anchor, path string) error {
	const panelW, panelH = 620.0, 420.0
	views := []viewDef{
		{"FRONT (unrolled face)", func(p Vec3) Vec3 { return p }, 0, 0},
		{"SIDE", func(p Vec3) Vec3 { return rotY(p, math.Pi/2) }, panelW, 0},
		{"TOP", func(p Vec3) Vec3 { return rotX(p, -math.Pi/2) }, 0, panelH},
		{"OBLIQUE", func(p Vec3) Vec3 {
			return rotX(rotY(p, 0.7), -0.45)
		}, panelW, panelH},
	}
	var b strings.Builder
	w := panelW * 2
	h := panelH * 2
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`, w, h, w, h)
	b.WriteString(`<rect width="100%" height="100%" fill="#f7f4ea"/>`)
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
		pad := 30.0
		sx := (panelW - 2*pad) / (maxX - minX)
		sy := (panelH - 2*pad) / (maxY - minY)
		s := math.Min(sx, sy)
		proj := func(p Vec3) (float64, float64) {
			q := vw.rotation(p)
			x := vw.ox + pad + (q.X-minX)*s
			y := vw.oy + panelH - pad - (q.Y-minY)*s
			return x, y
		}
		fmt.Fprintf(&b, `<g>`)
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="none" stroke="#bbb"/>`, vw.ox, vw.oy, panelW, panelH)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="14" fill="#333">%s</text>`, vw.ox+10, vw.oy+20, vw.name)
		b.WriteString(`<g stroke="#8fae8f" stroke-width="0.6" fill="none">`)
		for i := 0; i <= m.NU; i += 4 {
			b.WriteString(`<polyline points="`)
			for j := 0; j <= m.NV; j++ {
				x, y := proj(m.At(i, j))
				fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
			}
			b.WriteString(`"/>`)
		}
		for j := 0; j <= m.NV; j += 4 {
			b.WriteString(`<polyline points="`)
			for i := 0; i <= m.NU; i++ {
				x, y := proj(m.At(i, j))
				fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
			}
			b.WriteString(`"/>`)
		}
		b.WriteString(`</g>`)
		for _, a := range anchors {
			switch a.Kind {
			case AnchorSeal:
				x, y := proj(m.Surf.Eval(a.U, a.V))
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="7" height="7" fill="none" stroke="#c01e1e" stroke-width="1.5" transform="rotate(45 %.1f %.1f)"/>`, x-3.5, y-3.5, x, y)
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="9" fill="#c01e1e">%s</text>`, x+6, y+3, a.Label)
			case AnchorInscription:
				x, y := proj(m.Surf.Eval(a.U, a.V))
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="2.5" fill="#222"/>`, x, y)
			case AnchorCrease:
				b.WriteString(`<polyline fill="none" stroke="#1e5ac0" stroke-width="1.4" points="`)
				const n = 24
				for k := 0; k <= n; k++ {
					v := 0.06 + 0.88*float64(k)/float64(n)
					wobble := 0.006 * math.Sin(float64(k)*1.7)
					x, y := proj(m.Surf.Eval(a.U+wobble, v))
					fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
				}
				b.WriteString(`"/>`)
			}
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
