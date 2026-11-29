// Package dem provides a small, dependency-free digital elevation model.
package dem

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Grid stores elevations row-major. Y increases southward.
type Grid struct {
	W        int
	H        int
	CellSize float64 // metres per sample, used for slope calculations
	Data     []float64
}

// New allocates a grid filled with zero.
func New(w, h int) *Grid {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &Grid{W: w, H: h, CellSize: 30, Data: make([]float64, w*h)}
}

// Validate reports grids that cannot be sampled or rendered.
func (g *Grid) Validate() error {
	if g == nil {
		return errors.New("nil elevation grid")
	}
	if g.W < 2 || g.H < 2 {
		return fmt.Errorf("elevation grid must be at least 2x2, got %dx%d", g.W, g.H)
	}
	if len(g.Data) != g.W*g.H {
		return fmt.Errorf("elevation data has %d values, want %d", len(g.Data), g.W*g.H)
	}
	if g.CellSize <= 0 {
		return fmt.Errorf("cell size must be positive, got %g", g.CellSize)
	}
	return nil
}

// At returns the elevation at integer grid coordinates. Out-of-range reads
// return zero; callers should use Sample for extrapolating sampling.
func (g *Grid) At(x, y int) float64 {
	if g == nil || x < 0 || y < 0 || x >= g.W || y >= g.H {
		return 0
	}
	return g.Data[y*g.W+x]
}

// Sample bilinearly samples the grid. Coordinates outside the grid are clamped
// to its edge. X increases east and Y increases south.
func (g *Grid) Sample(x, y float64) float64 {
	if g == nil || g.W == 0 || g.H == 0 {
		return 0
	}
	x = clamp(x, 0, float64(g.W-1))
	y = clamp(y, 0, float64(g.H-1))
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := minInt(x0+1, g.W-1)
	y1 := minInt(y0+1, g.H-1)
	tx, ty := x-float64(x0), y-float64(y0)
	top := lerp(g.At(x0, y0), g.At(x1, y0), tx)
	bottom := lerp(g.At(x0, y1), g.At(x1, y1), tx)
	return lerp(top, bottom, ty)
}

// Copy returns a deep copy of the grid.
func (g *Grid) Copy() *Grid {
	if g == nil {
		return nil
	}
	out := &Grid{W: g.W, H: g.H, CellSize: g.CellSize, Data: append([]float64(nil), g.Data...)}
	return out
}

// MinMax returns the finite elevation range.
func (g *Grid) MinMax() (float64, float64) {
	if g == nil || len(g.Data) == 0 {
		return 0, 0
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, z := range g.Data {
		if math.IsNaN(z) || math.IsInf(z, 0) {
			continue
		}
		lo = math.Min(lo, z)
		hi = math.Max(hi, z)
	}
	if math.IsInf(lo, 1) {
		return 0, 0
	}
	return lo, hi
}

// LoadGrayPNG decodes an image and converts it to a luminance elevation grid.
// Colour input is accepted and converted with Rec. 601 weights.
func LoadGrayPNG(path string) (*Grid, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode elevation image: %w", err)
	}
	return FromImage(img), nil
}

// FromImage converts image luminance to elevations in the native 16-bit range.
func FromImage(img image.Image) *Grid {
	b := img.Bounds()
	g := New(b.Dx(), b.Dy())
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			r, gg, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			z := 0.299*float64(r) + 0.587*float64(gg) + 0.114*float64(bb)
			g.Data[y*g.W+x] = z
		}
	}
	return g
}

// SaveGray16 writes a lossless, lighting-independent elevation image. The
// source terrain is normalised only for display; its values are not modified.
func (g *Grid) SaveGray16(path string) error {
	if err := g.Validate(); err != nil {
		return err
	}
	lo, hi := g.MinMax()
	span := hi - lo
	img := image.NewGray16(image.Rect(0, 0, g.W, g.H))
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			v := uint16(0)
			if span > 0 {
				v = uint16(math.Round(clamp((g.At(x, y)-lo)/span, 0, 1) * 65535))
			}
			img.SetGray16(x, y, color.Gray16{Y: v})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
