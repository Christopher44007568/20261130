package render

import (
	"math"

	"siteanim/schedule"
)

// Camera maps world coordinates (grid units) to 2D isometric pixels.
//
//	screenX = (worldX - worldY) * cos(30°) * scale
//	screenY = (worldX + worldY) * sin(30°) * scale - worldZ * scale
type Camera struct {
	Scale    float64
	OriginX  float64
	OriginY  float64
	GridStep float64
}

const cos30 = 0.8660254037844386
const sin30 = 0.5

// Project converts a world point into screen space.
func (cam Camera) Project(x, y, z float64) Point {
	return Point{
		X: cam.OriginX + (x-y)*cos30*cam.Scale,
		Y: cam.OriginY + (x+y)*sin30*cam.Scale - z*cam.Scale,
	}
}

// FitCamera computes a camera whose projection of bounds fits a canvas of
// size w x h while reserving margin on every side.
func FitCamera(minX, minY, minZ, maxX, maxY, maxZ float64, w, h int, margin int) Camera {
	// Extrema of screen coordinates for any point in the box are reached at
	// corners; enumerate them.
	var minSX, maxSX, minSY, maxSY float64
	first := true
	for _, x := range []float64{minX, maxX} {
		for _, y := range []float64{minY, maxY} {
			for _, z := range []float64{minZ, maxZ} {
				sx := (x - y) * cos30
				sy := (x+y)*sin30 - z
				if first {
					minSX, maxSX, minSY, maxSY = sx, sx, sy, sy
					first = false
				}
				minSX = min(minSX, sx)
				maxSX = max(maxSX, sx)
				minSY = min(minSY, sy)
				maxSY = max(maxSY, sy)
			}
		}
	}
	availW := float64(w - 2*margin)
	availH := float64(h - 2*margin)
	scale := min(availW/(maxSX-minSX), availH/(maxSY-minSY))
	centerSX := (minSX + maxSX) / 2
	centerSY := (minSY + maxSY) / 2
	return Camera{
		Scale:   scale,
		OriginX: float64(w)/2 - centerSX*scale,
		OriginY: float64(h)/2 - centerSY*scale,
	}
}

// WorldBounds is the axis-aligned extent of every component in s.
func WorldBounds(s *schedule.Schedule) (minX, minY, minZ, maxX, maxY, maxZ float64) {
	minX, minY, minZ = math.Inf(1), math.Inf(1), math.Inf(1)
	maxX, maxY, maxZ = math.Inf(-1), math.Inf(-1), math.Inf(-1)
	for _, c := range s.Components {
		minX = min(minX, c.X)
		minY = min(minY, c.Y)
		minZ = min(minZ, c.Z)
		maxX = max(maxX, c.X+c.DX)
		maxY = max(maxY, c.Y+c.DY)
		maxZ = max(maxZ, c.Z+c.DZ)
	}
	return
}

// Palette holds the phase color blocks and drawing colors.
type Palette struct {
	Phase      map[schedule.Phase]RGBA
	FaceShade  [3]float64 // top, left, right multipliers
	Edge       RGBA
	Background RGBA
	Grid       RGBA
	Shadow     RGBA
	Text       RGBA
	Panel      RGBA
}

// DefaultPalette uses four distinct, color-blind friendly phase tints.
func DefaultPalette() Palette {
	return Palette{
		Phase: map[schedule.Phase]RGBA{
			schedule.PhaseFoundation:     {R: 214, G: 96, B: 42, A: 255},  // burnt orange
			schedule.PhaseSubstructure:   {R: 230, G: 180, B: 46, A: 255}, // ochre
			schedule.PhaseSuperstructure: {R: 64, G: 145, B: 208, A: 255}, // steel blue
			schedule.PhaseTopping:        {R: 88, G: 168, B: 110, A: 255}, // leaf green
		},
		FaceShade:  [3]float64{1.0, 0.78, 0.6},
		Edge:       RGBA{R: 38, G: 38, B: 38, A: 255},
		Background: RGBA{R: 245, G: 243, B: 236, A: 255},
		Grid:       RGBA{R: 214, G: 210, B: 200, A: 255},
		Shadow:     RGBA{R: 40, G: 36, B: 32, A: 60},
		Text:       RGBA{R: 38, G: 38, B: 38, A: 255},
		Panel:      RGBA{R: 255, G: 255, B: 255, A: 235},
	}
}

func shade(c RGBA, factor float64) RGBA {
	return RGBA{
		R: clamp8(float64(c.R) * factor),
		G: clamp8(float64(c.G) * factor),
		B: clamp8(float64(c.B) * factor),
		A: c.A,
	}
}

func clamp8(v float64) uint8 {
	switch {
	case v < 0:
		return 0
	case v > 255:
		return 255
	default:
		return uint8(math.Round(v))
	}
}
