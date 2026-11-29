package main

import (
	"image"
	"image/color"
	"math"
)

// Camera is an orthographic camera. View direction is Up x Right, so
// screen-right is Right and screen-up is Up.
type Camera struct {
	Origin    Vec3
	Right, Up Vec3
	Scale     float64 // pixels per meter
	W, H      int
}

func (c Camera) view() Vec3 { return c.Up.Cross(c.Right).Norm() }

func (c Camera) project(p Vec3) (x, y, depth float64) {
	r := p.Sub(c.Origin)
	return float64(c.W)/2 + r.Dot(c.Right)*c.Scale,
		float64(c.H)/2 - r.Dot(c.Up)*c.Scale,
		r.Dot(c.view())
}

// lightDir points from the sun toward the scene (downward).
var lightDir = Vec3{-0.45, -0.55, -0.75}.Norm()

const ambient = 0.55

func shade(t Tri) RGB {
	if t.Flat {
		return t.Color
	}
	n := t.B.Sub(t.A).Cross(t.C.Sub(t.A)).Norm()
	diff := math.Max(0, n.Dot(lightDir.Scale(-1)))
	return t.Color.Scale(ambient + (1-ambient)*diff).clamp()
}

// hatchColor renders the architectural section fill: solid poche with a
// diagonal hatch, evaluated in cut-plane coordinates.
func hatchColor(t Tri, u, v float64) RGB {
	base := t.Color.Scale(0.9 + 0.2*ambient)
	d := (u + v) / 0.45 // 0.45 m hatch spacing
	if d-math.Floor(d) < 0.22 {
		return RGB{0.23, 0.20, 0.18}
	}
	return base.clamp()
}

// Render draws triangles into an image with a z-buffer.
func Render(cam Camera, tris []Tri, bg RGB) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, cam.W, cam.H))
	zbuf := make([]float64, cam.W*cam.H)
	for i := range zbuf {
		zbuf[i] = math.Inf(1)
	}
	set := func(x, y int, c RGB) {
		img.SetRGBA(x, y, color.RGBA{
			uint8(math.Round(c.clamp().R * 255)),
			uint8(math.Round(c.clamp().G * 255)),
			uint8(math.Round(c.clamp().B * 255)), 255,
		})
	}
	for y := 0; y < cam.H; y++ {
		for x := 0; x < cam.W; x++ {
			set(x, y, bg)
		}
	}
	for _, t := range tris {
		rasterTri(cam, t, zbuf, set)
	}
	return img
}

func rasterTri(cam Camera, t Tri, zbuf []float64, set func(x, y int, c RGB)) {
	x0, y0, d0 := cam.project(t.A)
	x1, y1, d1 := cam.project(t.B)
	x2, y2, d2 := cam.project(t.C)
	minX := int(math.Floor(math.Min(x0, math.Min(x1, x2))))
	maxX := int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY := int(math.Floor(math.Min(y0, math.Min(y1, y2))))
	maxY := int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= cam.W {
		maxX = cam.W - 1
	}
	if maxY >= cam.H {
		maxY = cam.H - 1
	}
	den := (y1-y2)*(x0-x2) + (x2-x1)*(y0-y2)
	if math.Abs(den) < 1e-12 {
		return
	}
	fill := shade(t)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := ((y1-y2)*(px-x2) + (x2-x1)*(py-y2)) / den
			w1 := ((y2-y0)*(px-x2) + (x0-x2)*(py-y2)) / den
			w2 := 1 - w0 - w1
			if w0 < -1e-9 || w1 < -1e-9 || w2 < -1e-9 {
				continue
			}
			depth := w0*d0 + w1*d1 + w2*d2
			idx := y*cam.W + x
			if depth >= zbuf[idx] {
				continue
			}
			zbuf[idx] = depth
			if t.Cut {
				u := w0*t.CutU[0] + w1*t.CutU[1] + w2*t.CutU[2]
				v := w0*t.CutV[0] + w1*t.CutV[1] + w2*t.CutV[2]
				set(x, y, hatchColor(t, u, v))
			} else {
				set(x, y, fill)
			}
		}
	}
}

// groundQuad returns a large ground plane just below z=0 so it never
// z-fights with the ground-floor slab.
func groundQuad(col RGB, size float64) []Tri {
	s := size
	c := []Vec3{{-s, -s, -0.05}, {s, -s, -0.05}, {s, s, -0.05}, {-s, s, -0.05}}
	return []Tri{
		{A: c[0], B: c[1], C: c[2], Color: col},
		{A: c[0], B: c[2], C: c[3], Color: col},
	}
}

// projectShadow flattens triangles onto the ground plane along the light
// direction. Only kept geometry is passed in, so removed (cut-away) parts
// never cast shadows.
func projectShadow(tris []Tri, col RGB) []Tri {
	out := make([]Tri, 0, len(tris))
	proj := func(p Vec3) Vec3 {
		tt := -(p.Z - 0.02) / lightDir.Z
		return p.Add(lightDir.Scale(tt))
	}
	for _, t := range tris {
		out = append(out, Tri{A: proj(t.A), B: proj(t.B), C: proj(t.C), Color: col, Flat: true})
	}
	return out
}
