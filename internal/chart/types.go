package chart

import "colorgrade/internal/color"

// PatchStatus explains why a patch may be excluded from statistics.
type PatchStatus string

const (
	StatusOK       PatchStatus = "ok"
	StatusOccluded PatchStatus = "occluded"
	StatusGlare    PatchStatus = "glare"
)

// Patch is one cell of the color checker grid.
type Patch struct {
	Row, Col int
	// Rect is the full cell rectangle in image coordinates.
	Rect Rect
	// Median is the robust center color measured inside the cell.
	Median color.RGB
	// DarkFraction / GlareFraction drive the occlusion and glare tests.
	DarkFraction  float64
	GlareFraction float64
	Status        PatchStatus
	// DeltaE is filled against the reference table when a heatmap renders.
	DeltaE float64
}

// Rect is an integer axis-aligned rectangle.
type Rect struct {
	X0, Y0, X1, Y1 int
}

// Width and Height helpers.
func (r Rect) Width() int  { return r.X1 - r.X0 }
func (r Rect) Height() int { return r.Y1 - r.Y0 }

// Contains reports whether (x, y) is inside the rectangle.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X0 && x < r.X1 && y >= r.Y0 && y < r.Y1
}

// Detection is the located color checker plus its measured patches.
type Detection struct {
	// Frame is the dark outer frame bounding box.
	Frame Rect
	// Grid is the inner colored-patch area.
	Grid    Rect
	Patches [Rows * Cols]Patch
	// Confidence in 0-1; zero means the card was not found.
	Confidence float64
}

// ValidPatches returns patches that participate in statistics.
func (d *Detection) ValidPatches() []*Patch {
	out := make([]*Patch, 0, len(d.Patches))
	for i := range d.Patches {
		if d.Patches[i].Status == StatusOK {
			out = append(out, &d.Patches[i])
		}
	}
	return out
}

// ValidNeutralPatches returns usable bottom-row (neutral ramp) patches.
func (d *Detection) ValidNeutralPatches() []*Patch {
	out := make([]*Patch, 0, Cols)
	for c := 0; c < Cols; c++ {
		p := &d.Patches[(Rows-1)*Cols+c]
		if p.Status == StatusOK {
			out = append(out, p)
		}
	}
	return out
}
