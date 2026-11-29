package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strings"
)

type renderMode int

const (
	modeOriginal renderMode = iota
	modeRepaired
	modeHeatmap
)

type canvas struct {
	img    *image.RGBA
	w, h   int
	depth  []float64
	camDir Vec3
	right  Vec3
	up     Vec3
	scale  float64
	ox, oy float64
}

type faceDraw struct {
	face   Face
	screen [3]Vec3
	depth  [3]float64
	color  Vec3
	heat   float64
	lines  bool
}

func RenderImages(outDir string, m *Mesh, state *RepairState, width, height int) error {
	if width < 320 {
		width = 960
	}
	if height < 240 {
		height = 720
	}
	patchesByGroup := make(map[string]*Patch)
	for _, p := range state.Patches {
		patchesByGroup[p.SourceGroup] = p
	}
	original := renderScene(m, state.SourceFaces, width, height, modeOriginal, patchesByGroup)
	repaired := renderScene(m, state.FinalFaces, width, height, modeRepaired, patchesByGroup)
	heatmap := renderScene(m, state.FinalFaces, width, height, modeHeatmap, patchesByGroup)
	if err := writePNG(outDir+"/original_scan.png", original); err != nil {
		return err
	}
	if err := writePNG(outDir+"/repaired.png", repaired); err != nil {
		return err
	}
	if err := writePNG(outDir+"/repair_heatmap.png", heatmap); err != nil {
		return err
	}
	overview := composeOverview(original, repaired, heatmap)
	return writePNG(outDir+"/overview.png", overview)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func renderScene(m *Mesh, faces []Face, width, height int, mode renderMode, patches map[string]*Patch) *image.RGBA {
	const ss = 2
	w, h := width*ss, height*ss
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	drawBackground(img)
	c := newCanvas(img, m.Bounds(), w, h)
	c.depth = make([]float64, w*h)
	for i := range c.depth {
		c.depth[i] = math.Inf(-1)
	}
	normals := vertexNormals(m, faces)
	draws := make([]faceDraw, 0, len(faces))
	for _, f := range faces {
		d, ok := c.projectFace(m.Vertices, f)
		if !ok {
			continue
		}
		p := patches[f.Group]
		d.color, d.heat, d.lines = facePalette(f, p, mode)
		draws = append(draws, d)
	}
	for _, d := range draws {
		c.rasterize(m.Vertices, normals, d, mode)
	}
	if mode == modeHeatmap {
		c.drawPatchOutlines(draws, color.RGBA{83, 209, 198, 220}, 1.5*ss)
	}
	return downsample(img, width, height)
}

func newCanvas(img *image.RGBA, b Bounds, width, height int) *canvas {
	camDir := Vec3{0.20, -0.965, 0.17}.Normalized()
	forward := camDir.Mul(-1)
	right := forward.Cross(Vec3{0, 0, 1}).Normalized()
	up := right.Cross(forward).Normalized()

	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	corner := func(p Vec3) {
		x, y := p.Dot(right), p.Dot(up)
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	for _, x := range []float64{b.Min.X, b.Max.X} {
		for _, y := range []float64{b.Min.Y, b.Max.Y} {
			for _, z := range []float64{b.Min.Z, b.Max.Z} {
				corner(Vec3{x, y, z})
			}
		}
	}
	modelW := math.Max(maxX-minX, 1e-9)
	modelH := math.Max(maxY-minY, 1e-9)
	scale := math.Min(float64(width)*0.68/modelW, float64(height)*0.82/modelH)
	return &canvas{
		img: img, w: width, h: height, camDir: camDir, right: right, up: up,
		scale: scale,
		ox:    float64(width)*0.5 - (minX+maxX)*0.5*scale,
		oy:    float64(height)*0.54 + (minY+maxY)*0.5*scale,
	}
}

func (c *canvas) projectFace(vertices []Vec3, f Face) (faceDraw, bool) {
	d := faceDraw{face: f}
	area := 0.0
	for i, vi := range f.V {
		p := vertices[vi]
		x, y, z := p.Dot(c.right), p.Dot(c.up), p.Dot(c.camDir)
		d.screen[i] = Vec3{c.ox + x*c.scale, c.oy - y*c.scale, 0}
		d.depth[i] = z
		if i == 2 {
			area = triangleArea(d.screen[0], d.screen[1], d.screen[2])
		}
	}
	return d, area > 0.15
}

func (c *canvas) rasterize(vertices, normals []Vec3, d faceDraw, mode renderMode) {
	p0, p1, p2 := d.screen[0], d.screen[1], d.screen[2]
	minX := int(math.Floor(math.Min(p0.X, math.Min(p1.X, p2.X))))
	maxX := int(math.Ceil(math.Max(p0.X, math.Max(p1.X, p2.X))))
	minY := int(math.Floor(math.Min(p0.Y, math.Min(p1.Y, p2.Y))))
	maxY := int(math.Ceil(math.Max(p0.Y, math.Max(p1.Y, p2.Y))))
	minX, maxX = maxInt(minX, 0), minInt(maxX, c.w-1)
	minY, maxY = maxInt(minY, 0), minInt(maxY, c.h-1)
	area := edge2(p0, p1, p2)
	if math.Abs(area) < 1e-9 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge2(Vec3{px, py, 0}, p1, p2) / area
			w1 := edge2(Vec3{px, py, 0}, p2, p0) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
				continue
			}
			depth := w0*d.depth[0] + w1*d.depth[1] + w2*d.depth[2]
			idx := y*c.w + x
			if depth <= c.depth[idx] {
				continue
			}
			c.depth[idx] = depth
			col := d.color
			if mode != modeHeatmap {
				n := normals[d.face.V[0]].Mul(w0).
					Add(normals[d.face.V[1]].Mul(w1)).
					Add(normals[d.face.V[2]].Mul(w2))
				if n.Length() > 1e-12 {
					n = n.Normalized()
				}
				col = shade(col, n, c.camDir)
			} else if d.lines {
				n := faceNormal(vertices[d.face.V[0]], vertices[d.face.V[1]], vertices[d.face.V[2]])
				l := math.Abs(n.Dot(Vec3{-0.35, -0.85, 0.62}.Normalized()))
				span := 1 - max3(w0, w1, w2)
				col = heatColor(0.10 + 0.90*span).Mul(0.78 + 0.30*l)
			}
			c.img.SetRGBA(x, y, vecColor(col))
		}
	}
}

func shade(base, normal, camDir Vec3) Vec3 {
	key := Vec3{-0.38, -0.86, 0.62}.Normalized()
	fill := Vec3{0.66, -0.30, -0.28}.Normalized()
	d1 := math.Max(0, normal.Dot(key))
	d2 := math.Max(0, normal.Dot(fill))
	facing := math.Abs(normal.Dot(camDir))
	rim := math.Pow(1-facing, 3) * 0.08
	intensity := 0.20 + 0.72*d1 + 0.16*d2
	col := base.Mul(intensity)
	col = col.Add(Vec3{0.09, 0.075, 0.055}.Mul(rim))
	return Vec3{
		X: math.Pow(clamp01(col.X), 1/1.18),
		Y: math.Pow(clamp01(col.Y), 1/1.18),
		Z: math.Pow(clamp01(col.Z), 1/1.18),
	}
}

func vecColor(v Vec3) color.RGBA {
	return color.RGBA{
		R: uint8(clamp01(v.X)*255 + 0.5),
		G: uint8(clamp01(v.Y)*255 + 0.5),
		B: uint8(clamp01(v.Z)*255 + 0.5),
		A: 255,
	}
}

func edge2(a, b, c Vec3) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func (c *canvas) drawPatchOutlines(draws []faceDraw, lineColor color.RGBA, width float64) {
	edgeCount := make(map[edgeKey]int)
	type patchEdge struct {
		a, b   Vec3
		da, db float64
	}
	edges := make(map[edgeKey]patchEdge)
	for _, d := range draws {
		if !d.lines {
			continue
		}
		for i := 0; i < 3; i++ {
			j := (i + 1) % 3
			va, vb := d.face.V[i], d.face.V[j]
			k := makeEdge(va, vb)
			edgeCount[k]++
			edges[k] = patchEdge{a: d.screen[i], b: d.screen[j], da: d.depth[i], db: d.depth[j]}
		}
	}
	for k, n := range edgeCount {
		if n == 1 {
			e := edges[k]
			c.drawDepthLine(e.a, e.b, e.da, e.db, lineColor, width)
		}
	}
}

func (c *canvas) drawDepthLine(a, b Vec3, da, db float64, lineColor color.RGBA, width float64) {
	dx, dy := b.X-a.X, b.Y-a.Y
	steps := int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))))
	if steps < 1 {
		steps = 1
	}
	radius := int(math.Ceil(width / 2))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(a.X + dx*t))
		y := int(math.Round(a.Y + dy*t))
		z := da + (db-da)*t
		for yy := y - radius; yy <= y+radius; yy++ {
			for xx := x - radius; xx <= x+radius; xx++ {
				if xx < 0 || yy < 0 || xx >= c.w || yy >= c.h {
					continue
				}
				idx := yy*c.w + xx
				if z+1e-5 < c.depth[idx] {
					continue
				}
				old := c.img.RGBAAt(xx, yy)
				c.img.SetRGBA(xx, yy, blend(old, lineColor, 0.72))
			}
		}
	}
}

func blend(a, b color.RGBA, alpha float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R)*(1-alpha) + float64(b.R)*alpha),
		G: uint8(float64(a.G)*(1-alpha) + float64(b.G)*alpha),
		B: uint8(float64(a.B)*(1-alpha) + float64(b.B)*alpha),
		A: 255,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func max3(a, b, c float64) float64 {
	return math.Max(a, math.Max(b, c))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func vertexNormals(m *Mesh, faces []Face) []Vec3 {
	normals := make([]Vec3, len(m.Vertices))
	for _, f := range faces {
		n := faceNormal(m.Vertices[f.V[0]], m.Vertices[f.V[1]], m.Vertices[f.V[2]])
		area := triangleArea(m.Vertices[f.V[0]], m.Vertices[f.V[1]], m.Vertices[f.V[2]])
		for _, vi := range f.V {
			normals[vi] = normals[vi].Add(n.Mul(area))
		}
	}
	for i := range normals {
		if normals[i].Length() > 1e-12 {
			normals[i] = normals[i].Normalized()
		}
	}
	return normals
}

func facePalette(f Face, p *Patch, mode renderMode) (Vec3, float64, bool) {
	heat := 0.0
	switch mode {
	case modeOriginal:
		if strings.Contains(f.Group, "misplaced") || strings.Contains(f.Group, "fragment") {
			return Vec3{0.86, 0.28, 0.16}, 0, false
		}
		return Vec3{0.63, 0.59, 0.50}, 0, false
	case modeRepaired:
		return Vec3{0.69, 0.64, 0.53}, 0, false
	default:
		if p == nil || p.Kind != "surface_fill" {
			return Vec3{0.055, 0.075, 0.095}, 0, false
		}
		heat = p.Confidence
		return heatColor(0.3), heat, true
	}
}

func drawBackground(img *image.RGBA) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	cx, cy := float64(w)*0.5, float64(h)*0.46
	maxD := math.Hypot(cx, cy)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			r := math.Hypot(dx, dy) / maxD
			glow := math.Max(0, 1-r*1.15)
			ri := 9 + 9*glow
			gi := 14 + 13*glow
			bi := 21 + 17*glow
			if y > h/2 {
				t := float64(y-h/2) / float64(h/2)
				ri *= 1 - 0.18*t
				gi *= 1 - 0.14*t
				bi *= 1 - 0.08*t
			}
			img.SetRGBA(x, y, color.RGBA{uint8(ri), uint8(gi), uint8(bi), 255})
		}
	}
}

func heatColor(t float64) Vec3 {
	t = clamp01(t)
	stops := []struct {
		t float64
		c Vec3
	}{
		{0.00, Vec3{0.06, 0.20, 0.44}},
		{0.28, Vec3{0.04, 0.52, 0.56}},
		{0.55, Vec3{0.27, 0.72, 0.40}},
		{0.78, Vec3{0.94, 0.72, 0.18}},
		{1.00, Vec3{0.76, 0.12, 0.14}},
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			u := (t - stops[i-1].t) / (stops[i].t - stops[i-1].t)
			return stops[i-1].c.Mul(1 - u).Add(stops[i].c.Mul(u))
		}
	}
	return stops[len(stops)-1].c
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

func downsample(src *image.RGBA, width, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var r, g, b, a uint32
			for yy := 0; yy < 2; yy++ {
				for xx := 0; xx < 2; xx++ {
					p := src.RGBAAt(x*2+xx, y*2+yy)
					r += uint32(p.R)
					g += uint32(p.G)
					b += uint32(p.B)
					a += uint32(p.A)
				}
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(r / 4), uint8(g / 4), uint8(b / 4), uint8(a / 4)})
		}
	}
	return dst
}

func composeOverview(images ...*image.RGBA) *image.RGBA {
	const gap = 24
	const margin = 24
	if len(images) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	iw, ih := images[0].Bounds().Dx(), images[0].Bounds().Dy()
	w := margin*2 + iw*len(images) + gap*(len(images)-1)
	h := margin*2 + ih
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), &image.Uniform{color.RGBA{8, 12, 18, 255}}, image.Point{}, draw.Src)
	for i, src := range images {
		x := margin + i*(iw+gap)
		draw.Draw(out, image.Rect(x, margin, x+iw, margin+ih), src, image.Point{}, draw.Src)
	}
	return out
}
