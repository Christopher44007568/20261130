package main

import (
	"image"
	"image/color"
	"math"
)

// vegAlpha is the opacity of vegetation when it stands in front of another
// surface. Keeping it below 1 is deliberate: ground lines and road markings
// stay visible through canopies instead of being erased.
const vegAlpha = 0.45

const loneVegAlpha = 0.85

var backgroundColor = RGB{16, 18, 24}

func isVegetation(c Class) bool {
	return c == ClassVegLow || c == ClassVegMed || c == ClassVegHigh
}

// fragmentBuffer stores, per pixel, the nearest solid and nearest vegetation
// fragment. Projection and rasterization happen once and are shared by every
// color mode, so switching colors cannot move any point on screen.
type fragmentBuffer struct {
	width      int
	height     int
	radius     int
	solidDepth []float64
	solidIdx   []int
	vegDepth   []float64
	vegIdx     []int
}

func newFragmentBuffer(width, height, radius int) *fragmentBuffer {
	n := width * height
	fb := &fragmentBuffer{
		width:      width,
		height:     height,
		radius:     radius,
		solidDepth: make([]float64, n),
		solidIdx:   make([]int, n),
		vegDepth:   make([]float64, n),
		vegIdx:     make([]int, n),
	}
	for i := range fb.solidDepth {
		fb.solidDepth[i] = math.Inf(1)
		fb.solidIdx[i] = -1
		fb.vegDepth[i] = math.Inf(1)
		fb.vegIdx[i] = -1
	}
	return fb
}

// buildFragmentBuffer projects every point once and rasterizes each as a
// small square block, resolving overlaps by nearest depth.
func buildFragmentBuffer(points []Point, cam Camera, radius int) *fragmentBuffer {
	fb := newFragmentBuffer(cam.Width, cam.Height, radius)
	for idx, p := range points {
		proj, ok := cam.Project(p)
		if !ok {
			continue
		}
		cx, cy := int(proj.X), int(proj.Y)
		for dy := -radius; dy <= radius; dy++ {
			py := cy + dy
			if py < 0 || py >= fb.height {
				continue
			}
			for dx := -radius; dx <= radius; dx++ {
				px := cx + dx
				if px < 0 || px >= fb.width {
					continue
				}
				offset := py*fb.width + px
				if isVegetation(p.Class) {
					if proj.Depth < fb.vegDepth[offset] {
						fb.vegDepth[offset] = proj.Depth
						fb.vegIdx[offset] = idx
					}
				} else if proj.Depth < fb.solidDepth[offset] {
					fb.solidDepth[offset] = proj.Depth
					fb.solidIdx[offset] = idx
				}
			}
		}
	}
	return fb
}

func blendOver(top RGB, bottom RGB, alpha float64) RGB {
	return RGB{
		R: uint8(float64(top.R)*alpha + float64(bottom.R)*(1-alpha)),
		G: uint8(float64(top.G)*alpha + float64(bottom.G)*(1-alpha)),
		B: uint8(float64(top.B)*alpha + float64(bottom.B)*(1-alpha)),
	}
}

// Composite shades a fragment buffer with the given colorer. The same buffer
// can be composited repeatedly with different colorers without reprojecting.
func (fb *fragmentBuffer) Composite(points []Point, colorer Colorer) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fb.width, fb.height))
	bg := color.RGBA{backgroundColor.R, backgroundColor.G, backgroundColor.B, 255}
	for i := range fb.solidIdx {
		img.SetRGBA(i%fb.width, i/fb.width, bg)
	}
	for offset, sIdx := range fb.solidIdx {
		vIdx := fb.vegIdx[offset]
		px, py := offset%fb.width, offset/fb.width
		switch {
		case sIdx >= 0 && vIdx >= 0:
			solid := colorer(points[sIdx])
			veg := colorer(points[vIdx])
			if fb.solidDepth[offset] <= fb.vegDepth[offset] {
				img.SetRGBA(px, py, color.RGBA{solid.R, solid.G, solid.B, 255})
			} else {
				mixed := blendOver(veg, solid, vegAlpha)
				img.SetRGBA(px, py, color.RGBA{mixed.R, mixed.G, mixed.B, 255})
			}
		case sIdx >= 0:
			c := colorer(points[sIdx])
			img.SetRGBA(px, py, color.RGBA{c.R, c.G, c.B, 255})
		case vIdx >= 0:
			c := blendOver(colorer(points[vIdx]), backgroundColor, loneVegAlpha)
			img.SetRGBA(px, py, color.RGBA{c.R, c.G, c.B, 255})
		}
	}
	return img
}

// Render projects and shades a point cloud in one call.
func Render(points []Point, cam Camera, mode ColorMode, radius int) *image.RGBA {
	fb := buildFragmentBuffer(points, cam, radius)
	return fb.Composite(points, NewColorer(mode, points))
}
