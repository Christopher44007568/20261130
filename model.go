package main

import "sort"

// Opening is a rectangular hole in a wall, in wall-local coordinates:
// U along the wall length, V vertical (both absolute world values).
type Opening struct {
	U0, U1 float64
	V0, V1 float64
}

// floorPalette tints elements per floor so levels stay readable
// from any viewing angle.
var floorPalette = []RGB{
	{0.72, 0.60, 0.52}, // ground floor: warm
	{0.58, 0.64, 0.72}, // first floor: cool blue
	{0.60, 0.70, 0.62}, // second floor: green
}

const (
	wallT   = 0.30 // exterior wall thickness
	slabT   = 0.25 // slab thickness
	floorH  = 3.0  // floor-to-floor height
	nFloors = 3
	bldX0   = 0.0
	bldX1   = 12.0
	bldY0   = 0.0
	bldY1   = 8.0
)

func floorColor(f int, base RGB) RGB {
	if f < 0 {
		f = 0
	}
	if f >= len(floorPalette) {
		f = len(floorPalette) - 1
	}
	return floorPalette[f].Mix(base, 0.35)
}

// sortOpenings orders openings along the wall so jamb segmentation works.
func sortOpenings(ops []Opening) {
	sort.Slice(ops, func(i, j int) bool { return ops[i].U0 < ops[j].U0 })
}

// wallX builds a wall running along X at fixed Y, from x0..x1, z0..z1,
// with rectangular openings preserved (sill / lintel / jamb boxes).
func wallX(x0, x1, y, t, z0, z1 float64, ops []Opening, col RGB) []Solid {
	sortOpenings(ops)
	var out []Solid
	add := func(ax0, ax1, az0, az1 float64) {
		if ax1-ax0 > 1e-6 && az1-az0 > 1e-6 {
			out = append(out, Solid{Min: Vec3{ax0, y - t/2, az0}, Max: Vec3{ax1, y + t/2, az1}, Color: col})
		}
	}
	cursor := x0
	for _, op := range ops {
		add(cursor, op.U0, z0, z1) // jamb before opening
		add(op.U0, op.U1, z0, op.V0)
		add(op.U0, op.U1, op.V1, z1)
		cursor = op.U1
	}
	add(cursor, x1, z0, z1)
	return out
}

// wallY builds a wall running along Y at fixed X.
func wallY(y0, y1, x, t, z0, z1 float64, ops []Opening, col RGB) []Solid {
	sortOpenings(ops)
	var out []Solid
	add := func(ay0, ay1, az0, az1 float64) {
		if ay1-ay0 > 1e-6 && az1-az0 > 1e-6 {
			out = append(out, Solid{Min: Vec3{x - t/2, ay0, az0}, Max: Vec3{x + t/2, ay1, az1}, Color: col})
		}
	}
	cursor := y0
	for _, op := range ops {
		add(cursor, op.U0, z0, z1)
		add(op.U0, op.U1, z0, op.V0)
		add(op.U0, op.U1, op.V1, z1)
		cursor = op.U1
	}
	add(cursor, y1, z0, z1)
	return out
}

// stairFlight returns n steps rising from z0 by rise each, starting at x0
// and running in +X with tread depth; width spans y0..y1.
func stairFlight(x0, z0 float64, n int, rise, tread, y0, y1 float64, col RGB) []Solid {
	out := make([]Solid, 0, n)
	for i := 0; i < n; i++ {
		// alternate tread tint slightly so individual steps stay readable
		scol := col
		if i%2 == 1 {
			scol = col.Scale(0.93)
		}
		// each step is a solid block from the floor of the flight up to its
		// tread level, so the flight reads as a solid staircase in section
		out = append(out, Solid{
			Min:   Vec3{x0 + float64(i)*tread, y0, z0},
			Max:   Vec3{x0 + float64(i+1)*tread, y1, z0 + float64(i+1)*rise},
			Color: scol,
		})
	}
	return out
}

// buildModel assembles the full building as a list of box solids.
func buildModel() []Solid {
	var s []Solid
	white := RGB{0.92, 0.92, 0.90}
	slabCol := RGB{0.80, 0.78, 0.75}

	for f := 0; f < nFloors; f++ {
		z0 := float64(f) * floorH
		z1 := z0 + floorH - slabT // wall top below next slab
		col := floorColor(f, white)
		scol := floorColor(f, slabCol)

		// slab (with stairwell opening above ground floor)
		if f == 0 {
			s = append(s, Solid{Min: Vec3{bldX0, bldY0, z0 - slabT}, Max: Vec3{bldX1, bldY1, z0}, Color: scol})
		} else {
			// slab around stair opening: stairwell X 8.4..12, Y 4.8..8.0
			s = append(s,
				Solid{Min: Vec3{bldX0, bldY0, z0 - slabT}, Max: Vec3{8.4, bldY1, z0}, Color: scol},
				Solid{Min: Vec3{8.4, bldY0, z0 - slabT}, Max: Vec3{bldX1, 4.8, z0}, Color: scol},
			)
		}

		// windows: sill 0.9, head 2.4 above floor
		wops := []Opening{
			{1.5, 3.0, z0 + 0.9, z0 + 2.4},
			{4.5, 6.0, z0 + 0.9, z0 + 2.4},
			{7.5, 9.0, z0 + 0.9, z0 + 2.4},
		}
		// front wall (y = bldY0), door on ground floor
		fops := wops
		if f == 0 {
			fops = append([]Opening{{10.2, 11.2, z0, z0 + 2.1}}, wops...)
		}
		s = append(s, wallX(bldX0, bldX1, bldY0+wallT/2, wallT, z0, z1, fops, col)...)
		// back wall
		s = append(s, wallX(bldX0, bldX1, bldY1-wallT/2, wallT, z0, z1, wops, col)...)
		// side walls
		sideOps := []Opening{{2.0, 3.5, z0 + 0.9, z0 + 2.4}}
		s = append(s, wallY(bldY0, bldY1, bldX0+wallT/2, wallT, z0, z1, sideOps, col)...)
		s = append(s, wallY(bldY0, bldY1, bldX1-wallT/2, wallT, z0, z1, sideOps, col)...)
	}

	// roof slab
	s = append(s, Solid{
		Min:   Vec3{bldX0, bldY0, nFloors*floorH - slabT},
		Max:   Vec3{bldX1, bldY1, nFloors * floorH},
		Color: floorColor(nFloors-1, slabCol),
	})

	// dog-leg stair in the stairwell (X 8.4..12, Y 4.8..8.0)
	stairCol := RGB{0.78, 0.72, 0.66}
	rise := floorH / 18.0
	tread := 0.28
	for f := 0; f < nFloors-1; f++ {
		z0 := float64(f) * floorH
		col := floorColor(f, stairCol)
		// flight 1: 9 rises along +X at Y 4.8..6.2, from z0
		s = append(s, stairFlight(8.4, z0, 9, rise, tread, 4.8, 6.2, col)...)
		// landing at half level
		halfZ := z0 + 9*rise
		s = append(s, Solid{Min: Vec3{8.4 + 9*tread, 4.8, halfZ - 0.2}, Max: Vec3{bldX1, 7.8, halfZ}, Color: col})
		// flight 2: dog-leg return, 9 rises along -X at Y 6.4..7.8,
		// stacked above flight 1, from the half landing up to z0+floorH
		for i := 0; i < 9; i++ {
			xTop := 8.4 + 9*tread - float64(i)*tread
			s = append(s, Solid{
				Min:   Vec3{xTop - tread, 6.4, halfZ},
				Max:   Vec3{xTop, 7.8, halfZ + float64(i+1)*rise},
				Color: col,
			})
		}
	}
	return s
}
