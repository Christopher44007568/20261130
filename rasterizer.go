package main

import "image"

// Frame is a color/depth target for the software rasterizer.
type Frame struct {
	Img   *image.RGBA
	Depth []float64
	W, H  int
}

func NewFrame(w, h int) *Frame {
	return &Frame{
		Img:   image.NewRGBA(image.Rect(0, 0, w, h)),
		Depth: make([]float64, w*h),
		W:     w,
		H:     h,
	}
}

func (f *Frame) reset(bg [3]uint8) {
	for i := range f.Depth {
		f.Depth[i] = 1e18
	}
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			o := f.Img.PixOffset(x, y)
			f.Img.Pix[o] = bg[0]
			f.Img.Pix[o+1] = bg[1]
			f.Img.Pix[o+2] = bg[2]
			f.Img.Pix[o+3] = 255
		}
	}
}

// Fragment carries interpolated per-pixel data to a shader.
type Fragment struct {
	X, Y   int
	Depth  float64
	Normal Vec3
	World  Vec3
	Bary   [3]float64
	Tri    *Triangle
	TriIdx int
}

type Shader func(f Fragment) (r, g, b uint8, draw bool)

// Render draws every mesh triangle with a per-pixel z-buffer, using the
// edge-function fill rule and camera-space linear depth.
func (f *Frame) Render(cam Camera, mesh *Mesh, shader Shader) {
	for ti := range mesh.Tris {
		tri := &mesh.Tris[ti]
		type sv struct {
			x, y, depth float64
			p           Vec3
		}
		var s [3]sv
		visible := false
		for i := 0; i < 3; i++ {
			x, y, d, on := cam.Project(tri.V[i])
			s[i] = sv{x: x, y: y, depth: d, p: tri.V[i]}
			visible = visible || on
		}
		if !visible {
			continue
		}
		minX := imax(0, int(min3(s[0].x, s[1].x, s[2].x)))
		maxX := imin(f.W-1, int(max3(s[0].x, s[1].x, s[2].x))+1)
		minY := imax(0, int(min3(s[0].y, s[1].y, s[2].y)))
		maxY := imin(f.H-1, int(max3(s[0].y, s[1].y, s[2].y))+1)

		area := edge(s[0].x, s[0].y, s[1].x, s[1].y, s[2].x, s[2].y)
		if area == 0 {
			continue
		}
		for py := minY; py <= maxY; py++ {
			for px := minX; px <= maxX; px++ {
				cx, cy := float64(px)+0.5, float64(py)+0.5
				w0 := edge(s[1].x, s[1].y, s[2].x, s[2].y, cx, cy) / area
				w1 := edge(s[2].x, s[2].y, s[0].x, s[0].y, cx, cy) / area
				w2 := edge(s[0].x, s[0].y, s[1].x, s[1].y, cx, cy) / area
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				// Perspective-correct interpolation through inverse depth.
				z0, z1, z2 := 1/s[0].depth, 1/s[1].depth, 1/s[2].depth
				inv := w0*z0 + w1*z1 + w2*z2
				depth := 1 / inv
				idx := py*f.W + px
				if depth >= f.Depth[idx] {
					continue
				}
				world := s[0].p.Scale(w0 * z0 / inv).
					Add(s[1].p.Scale(w1 * z1 / inv)).
					Add(s[2].p.Scale(w2 * z2 / inv))
				frag := Fragment{
					X: px, Y: py, Depth: depth, Normal: tri.N, World: world,
					Bary: [3]float64{w0, w1, w2}, Tri: tri, TriIdx: ti,
				}
				r, g, b, draw := shader(frag)
				if !draw {
					continue
				}
				f.Depth[idx] = depth
				o := f.Img.PixOffset(px, py)
				f.Img.Pix[o], f.Img.Pix[o+1], f.Img.Pix[o+2], f.Img.Pix[o+3] = r, g, b, 255
			}
		}
	}
}

func edge(ax, ay, bx, by, cx, cy float64) float64 {
	return (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
}

func min3(a, b, c float64) float64 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func max3(a, b, c float64) float64 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

func imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
