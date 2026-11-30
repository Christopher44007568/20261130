package main

import "math"

type segment struct {
	ax, ay, bx, by float64
}

type glyph struct {
	x0, x1, y0, y1 float64
	segments       []segment
}

func addStroke(g *glyph, pts ...float64) {
	for i := 0; i+3 < len(pts); i += 2 {
		g.segments = append(g.segments, segment{
			ax: pts[i], ay: pts[i+1], bx: pts[i+2], by: pts[i+3],
		})
	}
}

func makeGlyph(kind int, cx, cy, sx, sy float64) glyph {
	g := glyph{x0: cx - sx*0.58, x1: cx + sx*0.58, y0: cy - sy*0.58, y1: cy + sy*0.58}
	p := func(v ...float64) []float64 {
		out := make([]float64, len(v))
		for i := 0; i < len(v); i += 2 {
			out[i] = cx + v[i]*sx
			out[i+1] = cy + v[i+1]*sy
		}
		return out
	}
	switch kind % 7 {
	case 0:
		addStroke(&g, p(-0.34, -0.42, 0.34, -0.42, 0.26, -0.28, -0.25, -0.28)...)
		addStroke(&g, p(0, -0.46, 0, 0.43, 0.27, 0.31, 0.27, 0.10)...)
		addStroke(&g, p(-0.34, 0.02, -0.12, 0.02, -0.12, 0.38, 0.08, 0.38)...)
		addStroke(&g, p(-0.38, 0.23, -0.22, 0.06, -0.02, 0.23)...)
		addStroke(&g, p(0.10, -0.05, 0.37, 0.08, 0.18, 0.28)...)
	case 1:
		addStroke(&g, p(-0.38, -0.35, 0.35, -0.35, 0.35, 0.36, -0.30, 0.36)...)
		addStroke(&g, p(-0.26, -0.45, -0.26, 0.18, -0.05, 0.18)...)
		addStroke(&g, p(0.12, -0.46, 0.12, 0.44)...)
		addStroke(&g, p(-0.03, -0.05, 0.30, -0.05, 0.30, 0.20)...)
		addStroke(&g, p(0.09, 0.28, 0.24, 0.10, 0.39, 0.28)...)
	case 2:
		addStroke(&g, p(-0.42, -0.30, -0.08, -0.30, -0.08, 0.06, 0.20, 0.06)...)
		addStroke(&g, p(-0.24, -0.44, -0.24, -0.12, 0.03, -0.12)...)
		addStroke(&g, p(0.24, -0.46, 0.24, 0.43, -0.06, 0.43)...)
		addStroke(&g, p(-0.39, 0.22, -0.17, 0.38, 0.04, 0.22, 0.18, 0.38)...)
		addStroke(&g, p(0.31, -0.04, 0.10, 0.13, 0.31, 0.29)...)
	case 3:
		addStroke(&g, p(-0.35, -0.44, 0.36, -0.44, 0.17, -0.27, -0.20, -0.27)...)
		addStroke(&g, p(-0.28, -0.18, -0.28, 0.22, -0.46, 0.22)...)
		addStroke(&g, p(0.30, -0.19, 0.30, 0.25, 0.10, 0.25)...)
		addStroke(&g, p(-0.08, -0.08, -0.08, 0.44, 0.30, 0.44)...)
		addStroke(&g, p(-0.42, 0.36, -0.19, 0.36, -0.19, 0.11)...)
		addStroke(&g, p(0.02, 0.12, 0.22, 0.12, 0.22, 0.31)...)
	case 4:
		addStroke(&g, p(-0.44, -0.38, -0.14, -0.38, -0.14, -0.12, 0.15, -0.12)...)
		addStroke(&g, p(0.42, -0.40, 0.15, -0.40, 0.15, 0.02, 0.40, 0.02)...)
		addStroke(&g, p(-0.34, 0.12, -0.05, 0.12, -0.05, 0.43, 0.25, 0.43)...)
		addStroke(&g, p(0.27, 0.16, 0.27, 0.34, 0.05, 0.34)...)
		addStroke(&g, p(-0.05, -0.46, -0.05, -0.20, 0.18, -0.20)...)
	case 5:
		addStroke(&g, p(-0.40, -0.43, -0.40, 0.40, 0.34, 0.40)...)
		addStroke(&g, p(-0.30, -0.28, 0.23, -0.28, 0.23, 0.10, -0.04, 0.10)...)
		addStroke(&g, p(0.38, -0.45, 0.38, -0.02, 0.10, -0.02)...)
		addStroke(&g, p(-0.29, 0.26, -0.02, 0.26, -0.02, 0.44)...)
		addStroke(&g, p(0.11, 0.27, 0.38, 0.27)...)
	case 6:
		addStroke(&g, p(-0.43, -0.32, -0.03, -0.32, -0.03, -0.05, 0.40, -0.05)...)
		addStroke(&g, p(0.18, -0.45, 0.18, -0.15, -0.29, -0.15)...)
		addStroke(&g, p(-0.34, 0.11, -0.34, 0.42, 0.05, 0.42)...)
		addStroke(&g, p(0.08, 0.13, 0.08, 0.33, 0.31, 0.33)...)
		addStroke(&g, p(-0.24, 0.05, -0.02, 0.20, 0.24, 0.06)...)
	}
	return g
}

func buildInscriptions() []glyph {
	var out []glyph
	const cy = 0.505
	for i := 0; i < 11; i++ {
		cx := 0.067 + float64(i)*0.086
		g := makeGlyph(i*5+3, cx, cy+0.006*math.Sin(float64(i)*1.7), 0.050, 0.188)
		out = append(out, g)
	}
	// Raised border rules frame the inscription panel. The two thin rules are
	// carved as grooves too, which keeps verdigris out of the panel edges.
	for _, y := range []float64{0.382, 0.626} {
		out = append(out, glyph{
			x0: 0.025, x1: 0.975, y0: y - 0.012, y1: y + 0.012,
			segments: []segment{{ax: 0.035, ay: y, bx: 0.965, by: y}},
		})
	}
	return out
}

func pointSegmentDistance(px, py float64, s segment) float64 {
	dx, dy := s.bx-s.ax, s.by-s.ay
	den := dx*dx + dy*dy
	t := 0.0
	if den > 1e-12 {
		t = ((px-s.ax)*dx + (py-s.ay)*dy) / den
		t = clamp01(t)
	}
	qx, qy := s.ax+t*dx, s.ay+t*dy
	return math.Hypot(px-qx, py-qy)
}

func inscriptionDistance(u, v float64, glyphs []glyph) float64 {
	best := 1e9
	for _, g := range glyphs {
		if u < g.x0 || u > g.x1 || v < g.y0 || v > g.y1 {
			continue
		}
		for _, s := range g.segments {
			d := pointSegmentDistance(u, v, s)
			if d < best {
				best = d
			}
		}
	}
	return best
}
