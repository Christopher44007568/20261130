package render

import "regtool/internal/bim"

// DrawTriangles rasterizes flat-shaded triangles with a depth test using
// barycentric edge functions. All arithmetic runs on the CPU.
func (fb *Framebuffer) DrawTriangles(tris []bim.Triangle, cam Camera) {
	for _, t := range tris {
		// Reject back-facing triangles using the projected signed area.
		x0, y0, _ := cam.Project(t.V[0], fb.W, fb.H)
		x1, y1, _ := cam.Project(t.V[1], fb.W, fb.H)
		x2, y2, _ := cam.Project(t.V[2], fb.W, fb.H)
		area := edge(x0, y0, x1, y1, x2, y2)
		if area == 0 {
			continue
		}

		minX := maxInt(0, minInt(x0, minInt(x1, x2)))
		maxX := minInt(fb.W-1, maxInt(x0, maxInt(x1, x2)))
		minY := maxInt(0, minInt(y0, minInt(y1, y2)))
		maxY := minInt(fb.H-1, maxInt(y0, maxInt(y1, y2)))

		_, _, z0 := cam.Project(t.V[0], fb.W, fb.H)
		_, _, z1 := cam.Project(t.V[1], fb.W, fb.H)
		_, _, z2 := cam.Project(t.V[2], fb.W, fb.H)

		for py := minY; py <= maxY; py++ {
			for px := minX; px <= maxX; px++ {
				w0 := edge(x1, y1, x2, y2, px, py)
				w1 := edge(x2, y2, x0, y0, px, py)
				w2 := edge(x0, y0, x1, y1, px, py)
				if (w0 < 0 || w1 < 0 || w2 < 0) && (w0 > 0 || w1 > 0 || w2 > 0) {
					continue
				}
				b0 := float64(w0) / float64(area)
				b1 := float64(w1) / float64(area)
				b2 := float64(w2) / float64(area)
				depth := b0*z0 + b1*z1 + b2*z2
				fb.DepthPixel(px, py, depth, t.Color)
			}
		}
	}
}

func edge(ax, ay, bx, by, cx, cy int) int {
	return (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
