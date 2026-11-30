package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"

	"tracker/internal/camera"
	"tracker/internal/geom"
	"tracker/internal/tracking"
)

var (
	ColorGreen  = RGBA(60, 242, 122)
	ColorAmber  = RGBA(255, 188, 55)
	ColorRed    = RGBA(255, 82, 82)
	ColorYellow = RGBA(248, 228, 56)
	ColorInk    = RGBA(10, 15, 22)
	ColorWhite  = RGBA(238, 244, 245)
)

// PlateCopy returns an independent RGBA copy of the source plate.
func PlateCopy(src image.Image) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	return dst
}

// Wireframe renders detected markers and the virtual camera's cube as lines.
func Wireframe(src image.Image, snap tracking.Snapshot) *image.RGBA {
	out := PlateCopy(src)
	DrawMarkers(out, snap, true)
	if snap.Initialized {
		DrawCubeEdges(out, snap.Pose, nil)
	}
	DrawHUD(out, snap, "TRACK")
	return out
}

// Composite renders the solid virtual foreground over the live-action plate.
func Composite(src image.Image, snap tracking.Snapshot) *image.RGBA {
	out := PlateCopy(src)
	if snap.Initialized {
		DrawCubeSolid(out, snap.Pose)
	}
	DrawMarkers(out, snap, false)
	DrawHUD(out, snap, "COMP")
	return out
}

// DrawMarkers visualises observations. Green means a fitted inlier; amber is
// a detection held out by the fit; a small red diamond is a predicted marker
// whose pattern is occluded in the plate.
func DrawMarkers(img *image.RGBA, snap tracking.Snapshot, sparse bool) {
	for _, m := range snap.Markers {
		if math.IsInf(m.Center.X, 0) || math.IsInf(m.Center.Y, 0) {
			continue
		}
		x, y := m.Center.X, m.Center.Y
		r := math.Max(8, m.Radius+2)
		switch {
		case m.Inlier:
			Circle(img, x, y, r, ColorGreen, 0.86)
			Cross(img, x, y, 3, ColorGreen, 0.75)
			if !sparse {
				Text(img, int(x+r+3), int(y-4), 1, m.Label, ColorGreen, 0.92)
			}
		case m.Visible:
			Circle(img, x, y, r, ColorAmber, 0.9)
			Cross(img, x, y, 3, ColorAmber, 0.8)
		default:
			// The pattern is hidden by the actor. The pose prediction keeps
			// this diagnostic at its extrapolated image position.
			Line(img, x-5, y, x, y-5, ColorRed, 0.75)
			Line(img, x, y-5, x+5, y, ColorRed, 0.75)
			Line(img, x+5, y, x, y+5, ColorRed, 0.75)
			Line(img, x, y+5, x-5, y, ColorRed, 0.75)
		}
	}
}

// DrawHUD writes a compact diagnostic header.
func DrawHUD(img *image.RGBA, snap tracking.Snapshot, mode string) {
	b := img.Bounds()
	FillRect(img, image.Rect(b.Min.X+8, b.Min.Y+8, b.Min.X+250, b.Min.Y+33), ColorInk, 0.62)
	c := ColorWhite
	if snap.Cut {
		c = ColorAmber
	}
	text := fmt.Sprintf("F%03d S%d %s M%d/%d E%.1f", snap.Frame, snap.Shot, mode, snap.Visible, len(snap.Markers), snap.RMSE)
	Text(img, b.Min.X+15, b.Min.Y+15, 1, text, c, 0.96)
	if snap.Cut {
		FillRect(img, image.Rect(b.Min.X+8, b.Min.Y+37, b.Min.X+180, b.Min.Y+58), ColorInk, 0.58)
		Text(img, b.Min.X+15, b.Min.Y+43, 1, "SHOT CUT / STATE RESET", ColorAmber, 0.96)
	}
}

// FillRect blends a solid rectangle.
func FillRect(img *image.RGBA, r image.Rectangle, c color.RGBA, alpha float64) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			Set(img, x, y, c, alpha)
		}
	}
}

var cubeVertices = []geom.Vec3{
	{X: -0.38, Y: -0.35, Z: 0.0}, {X: 0.38, Y: -0.35, Z: 0.0},
	{X: 0.38, Y: 0.31, Z: 0.0}, {X: -0.38, Y: 0.31, Z: 0.0},
	{X: -0.38, Y: -0.35, Z: -0.42}, {X: 0.38, Y: -0.35, Z: -0.42},
	{X: 0.38, Y: 0.31, Z: -0.42}, {X: -0.38, Y: 0.31, Z: -0.42},
}

var cubeEdges = [][2]int{
	{0, 1}, {1, 2}, {2, 3}, {3, 0},
	{4, 5}, {5, 6}, {6, 7}, {7, 4},
	{0, 4}, {1, 5}, {2, 6}, {3, 7},
}

type screenVertex struct {
	p     geom.Vec2
	depth float64
	ok    bool
}

func projectCube(pose camera.Pose) []screenVertex {
	out := make([]screenVertex, len(cubeVertices))
	for i, v := range cubeVertices {
		p, z := pose.Project(v)
		out[i] = screenVertex{p: p, depth: z, ok: z > 0 && !math.IsInf(p.X, 0)}
	}
	return out
}

// DrawCubeEdges renders all twelve edges, with the rear plane softened.
func DrawCubeEdges(img *image.RGBA, pose camera.Pose, _ []float64) {
	sv := projectCube(pose)
	for _, e := range cubeEdges {
		a, b := sv[e[0]], sv[e[1]]
		if !a.ok || !b.ok {
			continue
		}
		front := cubeVertices[e[0]].Z < -0.01 || cubeVertices[e[1]].Z < -0.01
		c, alpha := ColorYellow, 0.95
		if !front {
			c, alpha = ColorAmber, 0.55
		}
		Line(img, a.p.X, a.p.Y, b.p.X, b.p.Y, c, alpha)
	}
	// Subdivision on the face nearest the camera gives an at-a-glance scale
	// reference for the virtual camera without using any font/vector package.
	for _, face := range [][4]int{{4, 5, 6, 7}} {
		for t := 1; t <= 2; t++ {
			frac := float64(t) / 3
			p0 := lerp3(cubeVertices[face[0]], cubeVertices[face[3]], frac)
			p1 := lerp3(cubeVertices[face[1]], cubeVertices[face[2]], frac)
			a, az := pose.Project(p0)
			b, bz := pose.Project(p1)
			if az > 0 && bz > 0 {
				Line(img, a.X, a.Y, b.X, b.Y, ColorYellow, 0.55)
			}
			p0 = lerp3(cubeVertices[face[0]], cubeVertices[face[1]], frac)
			p1 = lerp3(cubeVertices[face[3]], cubeVertices[face[2]], frac)
			a, az = pose.Project(p0)
			b, bz = pose.Project(p1)
			if az > 0 && bz > 0 {
				Line(img, a.X, a.Y, b.X, b.Y, ColorYellow, 0.55)
			}
		}
	}
}

func lerp3(a, b geom.Vec3, t float64) geom.Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

type cubeFace struct {
	indices [4]int
	color   color.RGBA
}

var cubeFaces = []cubeFace{
	{[4]int{4, 5, 6, 7}, RGBA(151, 55, 177)},
	{[4]int{1, 0, 3, 2}, RGBA(76, 31, 99)},
	{[4]int{0, 1, 5, 4}, RGBA(196, 91, 69)},
	{[4]int{1, 2, 6, 5}, RGBA(213, 112, 72)},
	{[4]int{2, 3, 7, 6}, RGBA(111, 43, 130)},
	{[4]int{3, 0, 4, 7}, RGBA(129, 49, 145)},
}

// DrawCubeSolid paints shaded faces with a per-frame z buffer.
func DrawCubeSolid(img *image.RGBA, pose camera.Pose) {
	b := img.Bounds()
	sv := projectCube(pose)
	zbuf := make([]float64, b.Dx()*b.Dy())
	type tri struct {
		v     [3]screenVertex
		color color.RGBA
	}
	var tris []tri
	light := geom.Vec3{X: 0.35, Y: -0.55, Z: -0.75}
	for _, f := range cubeFaces {
		var normal geom.Vec3
		a := cubeVertices[f.indices[0]]
		e1 := cubeVertices[f.indices[1]].Sub(a)
		e2 := cubeVertices[f.indices[3]].Sub(a)
		normal = geom.Cross(e1, e2)
		if normal.Norm() > 1e-12 {
			normal = normal.Scale(1 / normal.Norm())
		}
		shade := 0.58 + 0.42*math.Abs(geom.Dot(normal, light))
		col := color.RGBA{
			R: uint8(math.Min(255, float64(f.color.R)*shade)),
			G: uint8(math.Min(255, float64(f.color.G)*shade)),
			B: uint8(math.Min(255, float64(f.color.B)*shade)),
			A: 255,
		}
		for _, idx := range [][3]int{{0, 1, 2}, {0, 2, 3}} {
			t := tri{color: col}
			for j := 0; j < 3; j++ {
				t.v[j] = sv[f.indices[idx[j]]]
			}
			tris = append(tris, t)
		}
	}
	// Far triangles first is not required for correctness with the z buffer,
	// but makes alpha blending stable at shared edges.
	sort.SliceStable(tris, func(i, j int) bool {
		return avgDepth(tris[i].v) > avgDepth(tris[j].v)
	})
	for _, t := range tris {
		rasterTriangle(img, zbuf, t.v, t.color)
	}
	drawDepthTestedCubeEdges(img, zbuf, pose)
}

func avgDepth(v [3]screenVertex) float64 { return (v[0].depth + v[1].depth + v[2].depth) / 3 }

func rasterTriangle(img *image.RGBA, zbuf []float64, v [3]screenVertex, c color.RGBA) {
	if !v[0].ok || !v[1].ok || !v[2].ok {
		return
	}
	x0 := int(math.Floor(math.Min(v[0].p.X, math.Min(v[1].p.X, v[2].p.X))))
	x1 := int(math.Ceil(math.Max(v[0].p.X, math.Max(v[1].p.X, v[2].p.X))))
	y0 := int(math.Floor(math.Min(v[0].p.Y, math.Min(v[1].p.Y, v[2].p.Y))))
	y1 := int(math.Ceil(math.Max(v[0].p.Y, math.Max(v[1].p.Y, v[2].p.Y))))
	b := img.Bounds()
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X-1), min(y1, b.Max.Y-1)
	area := edge(v[0].p, v[1].p, v[2].p)
	if math.Abs(area) < 1e-9 {
		return
	}
	iz0, iz1, iz2 := 1/v[0].depth, 1/v[1].depth, 1/v[2].depth
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			p := geom.Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			w0 := edge(v[1].p, v[2].p, p) / area
			w1 := edge(v[2].p, v[0].p, p) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
				continue
			}
			iz := w0*iz0 + w1*iz1 + w2*iz2
			zi := (y-b.Min.Y)*b.Dx() + (x - b.Min.X)
			if iz <= zbuf[zi] {
				continue
			}
			zbuf[zi] = iz
			Set(img, x, y, c, 0.95)
		}
	}
}

func edge(a, b, p geom.Vec2) float64 {
	return (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
}

func drawDepthTestedCubeEdges(img *image.RGBA, zbuf []float64, pose camera.Pose) {
	b := img.Bounds()
	sv := projectCube(pose)
	for _, e := range cubeEdges {
		a, c := sv[e[0]], sv[e[1]]
		if !a.ok || !c.ok {
			continue
		}
		steps := int(math.Ceil(math.Hypot(c.p.X-a.p.X, c.p.Y-a.p.Y)))
		if steps < 1 {
			continue
		}
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			wp := lerp3(cubeVertices[e[0]], cubeVertices[e[1]], t)
			p, depth := pose.Project(wp)
			x, y := int(math.Round(p.X)), int(math.Round(p.Y))
			if !image.Pt(x, y).In(b) {
				continue
			}
			zi := (y-b.Min.Y)*b.Dx() + (x - b.Min.X)
			if 1/depth+0.02 >= zbuf[zi] {
				Set(img, x, y, RGBA(255, 196, 72), 0.94)
			}
		}
	}
}
