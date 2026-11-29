package garden

import "math"

const (
	WorldW = 34.0
	WorldH = 24.5
)

type Surface uint8

const (
	SurfacePaving Surface = iota
	SurfacePlanting
	SurfaceGravel
	SurfaceDrain
	SurfaceParapet
)

func (s Surface) Roughness() float64 {
	switch s {
	case SurfacePlanting:
		return 0.88
	case SurfaceGravel:
		return 0.80
	case SurfaceDrain:
		return 0.22
	case SurfaceParapet:
		return 0.95
	default:
		return 0.56
	}
}

func (s Surface) Runoff() float64 {
	switch s {
	case SurfacePlanting:
		return 0.24
	case SurfaceGravel:
		return 0.62
	case SurfaceDrain:
		return 1.0
	default:
		return 0.88
	}
}

func (s Surface) Label() string {
	switch s {
	case SurfacePlanting:
		return "PLANTING"
	case SurfaceGravel:
		return "GRAVEL"
	case SurfaceDrain:
		return "DRAIN"
	case SurfaceParapet:
		return "PARAPET"
	default:
		return "PAVING"
	}
}

type Rect struct {
	X, Y, W, H, R float64
}

func (r Rect) Contains(x, y float64) bool {
	return sdfRoundRect(x, y, r) <= 0
}

func (r Rect) SDF(x, y float64) float64 {
	return sdfRoundRect(x, y, r)
}

func sdfRoundRect(x, y float64, r Rect) float64 {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	qx := math.Abs(x-cx) - (r.W/2 - r.R)
	qy := math.Abs(y-cy) - (r.H/2 - r.R)
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	in := math.Min(math.Max(qx, qy), 0)
	return out + in - r.R
}

type Bed struct {
	Rect
	Name string
}

type Tree struct {
	X, Y   float64
	Radius float64
	Hue    float64
	Seed   int64
}

type Outlet struct {
	X, Y   float64
	Radius float64
}

type Layout struct {
	Beds       []Bed
	Trees      []Tree
	Ponds      []Pond
	Outlets    []Outlet
	MainDrain  Rect
	BranchA    Rect
	BranchB    Rect
	Inner      Rect
	Outer      Rect
	Parapet    float64
	DrainWidth float64
	GravelBand float64
}

type Pond struct {
	X, Y   float64
	Depth  float64
	Radius float64
}

func DefaultLayout() Layout {
	l := Layout{
		Inner:      Rect{X: 0.5, Y: 0.5, W: 33.0, H: 23.5},
		Outer:      Rect{X: 0, Y: 0, W: WorldW, H: WorldH},
		Parapet:    0.5,
		DrainWidth: 0.52,
		GravelBand: 0.52,
	}
	l.MainDrain = Rect{X: 0.52, Y: 16.72, W: 32.96, H: l.DrainWidth}
	l.BranchA = Rect{X: 7.58, Y: 16.72, W: l.DrainWidth, H: 7.28}
	l.BranchB = Rect{X: 25.82, Y: 16.72, W: l.DrainWidth, H: 7.28}

	l.Beds = []Bed{
		{Rect: Rect{X: 2.55, Y: 2.35, W: 8.55, H: 4.75, R: 0.9}, Name: "A"},
		{Rect: Rect{X: 18.75, Y: 2.25, W: 11.7, H: 4.55, R: 0.95}, Name: "B"},
		{Rect: Rect{X: 3.05, Y: 9.35, W: 6.05, H: 5.7, R: 0.85}, Name: "C"},
		{Rect: Rect{X: 12.25, Y: 9.55, W: 4.55, H: 5.3, R: 0.8}, Name: "D"},
		{Rect: Rect{X: 20.0, Y: 9.0, W: 9.15, H: 6.3, R: 1.05}, Name: "E"},
	}

	l.Ponds = []Pond{
		{X: 13.45, Y: 7.55, Depth: 30, Radius: 1.65},
		{X: 4.1, Y: 8.15, Depth: 17, Radius: 1.05},
		{X: 16.0, Y: 16.0, Depth: 24, Radius: 1.7},
		{X: 32.1, Y: 8.35, Depth: 21, Radius: 1.1},
		{X: 17.0, Y: 21.15, Depth: 27, Radius: 1.7},
		{X: 11.45, Y: 22.15, Depth: 12, Radius: 0.9},
	}

	l.Trees = []Tree{
		{X: 4.55, Y: 4.3, Radius: 1.55, Hue: 0.02, Seed: 11},
		{X: 7.65, Y: 5.55, Radius: 1.35, Hue: 0.52, Seed: 12},
		{X: 9.55, Y: 3.75, Radius: 1.15, Hue: 0.18, Seed: 13},
		{X: 20.4, Y: 4.75, Radius: 1.55, Hue: 0.12, Seed: 21},
		{X: 23.75, Y: 3.55, Radius: 1.35, Hue: 0.66, Seed: 22},
		{X: 27.0, Y: 4.8, Radius: 1.6, Hue: 0.31, Seed: 23},
		{X: 28.75, Y: 3.4, Radius: 1.0, Hue: 0.77, Seed: 24},
		{X: 4.7, Y: 11.2, Radius: 1.35, Hue: 0.24, Seed: 31},
		{X: 6.85, Y: 13.5, Radius: 1.45, Hue: 0.58, Seed: 32},
		{X: 13.55, Y: 11.55, Radius: 1.1, Hue: 0.08, Seed: 41},
		{X: 15.05, Y: 13.7, Radius: 1.05, Hue: 0.72, Seed: 42},
		{X: 21.65, Y: 11.0, Radius: 1.45, Hue: 0.27, Seed: 51},
		{X: 24.55, Y: 13.55, Radius: 1.55, Hue: 0.61, Seed: 52},
		{X: 27.65, Y: 10.2, Radius: 1.25, Hue: 0.17, Seed: 53},
		{X: 27.35, Y: 14.1, Radius: 0.95, Hue: 0.81, Seed: 54},
	}

	l.Outlets = []Outlet{
		{X: 7.84, Y: 23.48, Radius: 0.42},
		{X: 26.08, Y: 23.48, Radius: 0.42},
	}
	return l
}

func (l Layout) BedAt(x, y float64) (Bed, bool) {
	for _, b := range l.Beds {
		if b.Contains(x, y) {
			return b, true
		}
	}
	return Bed{}, false
}

func (l Layout) DrainAt(x, y float64) bool {
	return l.MainDrain.Contains(x, y) || l.BranchA.Contains(x, y) || l.BranchB.Contains(x, y)
}

func (l Layout) OutletAt(x, y float64) bool {
	for _, o := range l.Outlets {
		if math.Hypot(x-o.X, y-o.Y) <= o.Radius {
			return true
		}
	}
	return false
}

func (l Layout) SurfaceAt(x, y float64) Surface {
	if x < l.Parapet || y < l.Parapet || x > WorldW-l.Parapet || y > WorldH-l.Parapet {
		return SurfaceParapet
	}
	if l.DrainAt(x, y) {
		return SurfaceDrain
	}
	for _, b := range l.Beds {
		if b.Contains(x, y) {
			return SurfacePlanting
		}
		if b.SDF(x, y) <= l.GravelBand {
			return SurfaceGravel
		}
	}
	return SurfacePaving
}

func (l Layout) DrainClearance(x, y, clearance float64) bool {
	if l.DrainAt(x, y) {
		return true
	}
	d := math.Min(rectDistance(x, y, l.MainDrain), math.Min(rectDistance(x, y, l.BranchA), rectDistance(x, y, l.BranchB)))
	return d <= clearance
}

func (l Layout) TreeShadowAt(x, y float64) bool {
	if l.DrainClearance(x, y, 0.28) {
		return false
	}
	for _, t := range l.Trees {
		cx := t.X + 0.52*t.Radius
		cy := t.Y + 0.78*t.Radius
		dx := (x - cx) / (1.18 * t.Radius)
		dy := (y - cy) / (0.88 * t.Radius)
		warp := 0.04 * math.Sin(5.1*x+t.Hue*9) * math.Cos(4.3*y)
		if dx*dx+dy*dy+warp < 1 {
			return true
		}
	}
	return false
}
