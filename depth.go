package main

import "math"

// expandDepth dilates the subject depth outward into background pixels by
// radius r, keeping the nearest (minimum) depth. Anti-aliased silhouette
// pixels and the band just outside the matte then sample the subject's depth
// instead of the far background, so fog layering around hair edges stays
// continuous instead of snapping to a hard mask boundary.
//
// Returns the expanded depth and a mask marking pixels inside the band.
func expandDepth(sub *Subject, w, h int, r float64) ([]float64, []bool) {
	out := make([]float64, w*h)
	band := make([]bool, w*h)
	for i := range out {
		out[i] = math.Inf(1)
	}
	ri := int(math.Ceil(r))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if sub.Alpha[i] <= 0 {
				continue
			}
			d := sub.Depth[i]
			y0 := max(0, y-ri)
			y1 := min(h-1, y+ri)
			x0 := max(0, x-ri)
			x1 := min(w-1, x+ri)
			for yy := y0; yy <= y1; yy++ {
				for xx := x0; xx <= x1; xx++ {
					dx := float64(xx - x)
					dy := float64(yy - y)
					if dx*dx+dy*dy > r*r {
						continue
					}
					j := yy*w + xx
					if d < out[j] {
						out[j] = d
					}
					band[j] = true
				}
			}
		}
	}
	return out, band
}

// sceneDepth composes a single depth buffer for visualisation: subject depth
// where the matte covers the pixel, background depth elsewhere.
func sceneDepth(sub *Subject, bg *Frame) []float64 {
	d := make([]float64, imgW*imgH)
	for i := range d {
		if sub.Alpha[i] > 0.5 {
			d[i] = sub.Depth[i]
		} else {
			d[i] = bg.Depth[i]
		}
	}
	return d
}
