package main

import (
	"image/color"
	"math"
	"sort"
)

// seg is a projected streamline segment queued for painter's-algorithm
// rendering.
type seg struct {
	x0, y0, x1, y1 float64
	depth          float64
	col            color.RGBA
	width          float64
	minShade       float64
}

// render3D draws all streamlines in perspective, back to front, coloured
// by local speed with depth cueing.
func render3D(lines []Streamline, path string, w, h int) error {
	cam := camera{
		az: 0.65, el: 0.45,
		dist: 14, focal: 1100,
		cx: float64(w) / 2, cy: float64(h) / 2,
		centre: Vec3{math.Pi, math.Pi, math.Pi},
	}
	segs := make([]seg, 0, 1<<16)
	for _, sl := range lines {
		width := 0.8
		minShade := 0.3
		if sl.Highlight {
			width = 1.8
			minShade = 0.75
		}
		for i := 1; i < len(sl.Points); i++ {
			x0, y0, d0 := cam.project(sl.Points[i-1])
			x1, y1, d1 := cam.project(sl.Points[i])
			segs = append(segs, seg{
				x0, y0, x1, y1, (d0 + d1) / 2,
				speedColor(sl.Speeds[i]), width, minShade,
			})
		}
	}
	sort.Slice(segs, func(i, j int) bool { return segs[i].depth > segs[j].depth })
	cv := newCanvas(w, h, color.RGBA{18, 20, 28, 255})
	for _, s := range segs {
		factor := 1.25 - s.depth/(cam.dist*1.8)
		if factor < s.minShade {
			factor = s.minShade
		}
		cv.line(s.x0, s.y0, s.x1, s.y1, s.width, shade(s.col, factor))
	}
	return cv.savePNG(path)
}

// sliceMapper maps a world (x, y) window onto pixel coordinates.
type sliceMapper struct {
	x0, y0, span float64
	w, h         int
}

func (m sliceMapper) px(x, y float64) (float64, float64) {
	px := (x - m.x0) / m.span * float64(m.w)
	py := float64(m.h) - (y-m.y0)/m.span*float64(m.h)
	return px, py
}

// renderSlice draws the speed field on the plane z = zPlane over the
// window [cx0,cx0+span] x [cy0,cy0+span], plus the points where the 3D
// streamlines pierce the plane. Returns the location of the slice
// velocity maximum (the main vortex core in this plane).
func renderSlice(lines []Streamline, path string, zPlane, cx0, cy0, span float64, res int) (Vec3, error) {
	cv := newCanvas(res, res, color.RGBA{0, 0, 0, 255})
	best, core := -1.0, Vec3{}
	smin := math.Inf(1)
	grid := make([]float64, res*res)
	for j := 0; j < res; j++ {
		y := cy0 + (float64(j)+0.5)/float64(res)*span
		for i := 0; i < res; i++ {
			x := cx0 + (float64(i)+0.5)/float64(res)*span
			s := speed(Vec3{x, y, zPlane})
			grid[j*res+i] = s
			if s < smin {
				smin = s
			}
			if s > best {
				best, core = s, Vec3{x, y, zPlane}
			}
		}
	}
	// Stretch colours over the window's own speed range so the zoomed
	// view keeps contrast even where the global range is barely spanned.
	local := func(s float64) color.RGBA {
		return colormap((s - smin) / (best - smin))
	}
	for j := 0; j < res; j++ {
		for i := 0; i < res; i++ {
			cv.img.SetRGBA(i, res-1-j, local(grid[j*res+i]))
		}
	}
	m := sliceMapper{cx0, cy0, span, res, res}
	// Overlay streamline piercing points within a thin slab around zPlane.
	const slab = 0.06
	for _, sl := range lines {
		for i := 1; i < len(sl.Points); i++ {
			a, b := sl.Points[i-1], sl.Points[i]
			if (a.Z-zPlane)*(b.Z-zPlane) > 0 {
				continue
			}
			dz := b.Z - a.Z
			if dz == 0 {
				continue
			}
			t := (zPlane - a.Z) / dz
			if t < 0 || t > 1 {
				continue
			}
			px := a.X + (b.X-a.X)*t
			py := a.Y + (b.Y-a.Y)*t
			if px < cx0 || px > cx0+span || py < cy0 || py > cy0+span {
				continue
			}
			sx, sy := m.px(px, py)
			cv.disc(sx, sy, 1.6, color.RGBA{255, 255, 255, 255})
			cv.disc(sx, sy, 1.0, local(sl.Speeds[i]))
		}
	}
	// Mark the vortex core.
	kx, ky := m.px(core.X, core.Y)
	cv.disc(kx, ky, 5, color.RGBA{255, 255, 255, 255})
	cv.disc(kx, ky, 3.4, color.RGBA{20, 20, 20, 255})
	drawColorbar(cv, res)
	return core, cv.savePNG(path)
}

// drawColorbar adds a vertical speed legend on the right edge.
func drawColorbar(cv *canvas, res int) {
	barW, margin := res/40, res/50
	x0 := res - margin - barW
	for y := margin; y < res-margin; y++ {
		t := 1 - float64(y-margin)/float64(res-2*margin)
		col := colormap(t)
		for x := x0; x < x0+barW; x++ {
			cv.set(x, y, col)
		}
	}
}
