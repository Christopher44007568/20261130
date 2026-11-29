package main

// VoxelField is a coarse solid model of the equipment used for sectioning.
// Only back-projected surface measurements are seeds; an interior cell that
// BFS reaches inherits a damped source temperature and stays flagged as
// extrapolated, so the section view never pretends to measure inside metal.
type VoxelField struct {
	NX, NY, NZ int
	Origin     Vec3
	Cell       float64
	Solid      []bool
	Seeded     []bool
	Measured   []bool
	Comp       []int8
	Temp       []float64
	Distance   []int
}

func buildVolume(mesh *Mesh, sm *SurfaceMap) *VoxelField {
	origin := Vec3{X: -26, Y: -1, Z: -3.5}
	cell := 0.5
	nx, ny, nz := 106, 88, 20
	v := &VoxelField{
		NX: nx, NY: ny, NZ: nz, Origin: origin, Cell: cell,
		Solid:    make([]bool, nx*ny*nz),
		Seeded:   make([]bool, nx*ny*nz),
		Measured: make([]bool, nx*ny*nz),
		Comp:     make([]int8, nx*ny*nz),
		Temp:     make([]float64, nx*ny*nz),
		Distance: make([]int, nx*ny*nz),
	}
	for i := range v.Distance {
		v.Distance[i] = -1
	}

	for id := range v.Comp {
		v.Comp[id] = -1
	}
	for iz := 0; iz < nz; iz++ {
		for iy := 0; iy < ny; iy++ {
			for ix := 0; ix < nx; ix++ {
				p := v.center(ix, iy, iz)
				id := v.idx(ix, iy, iz)
				if c, ok := componentAt(p); ok {
					v.Solid[id] = true
					v.Comp[id] = int8(c)
				}
			}
		}
	}

	// Seed measured temperatures from every camera ray hit, averaging hits
	// that land in the same voxel. Hits are real measurements on the
	// camera-facing skin, so interior cells start unmeasured by construction.
	seedCount := make([]int, len(v.Solid))
	for i, p := range sm.HitPoint {
		ix, iy, iz := v.cellOf(p)
		if ix < 0 || iy < 0 || iz < 0 {
			continue
		}
		// Stamp a 3x3 in-plane neighborhood: grazing camera rays leave some
		// boundary voxels without direct hits, and neighboring skin shares
		// essentially the same surface temperature.
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				nx, ny := ix+dx, iy+dy
				if nx < 0 || ny < 0 || nx >= v.NX || ny >= v.NY {
					continue
				}
				id := v.idx(nx, ny, iz)
				if !v.Solid[id] || v.Comp[id] != int8(sm.HitComp[i]) {
					continue
				}
				if !v.Seeded[id] {
					v.Seeded[id] = true
					v.Measured[id] = true
					v.Distance[id] = 0
				}
				v.Temp[id] += sm.HitTemp[i]
				seedCount[id]++
			}
		}
	}
	for id := range v.Temp {
		if seedCount[id] > 0 {
			v.Temp[id] /= float64(seedCount[id])
		}
	}

	v.propagate()
	return v
}

func insideSolid(p Vec3) bool {
	_, ok := componentAt(p)
	return ok
}

func componentAt(p Vec3) (Component, bool) {
	// Tall cabinet.
	if p.X >= -24 && p.X <= -16 && p.Y >= 0 && p.Y <= 42 && p.Z >= -2 && p.Z <= 4 {
		return CompBoxTall, true
	}
	// Main cabinet.
	if p.X >= -12 && p.X <= 12 && p.Y >= 0 && p.Y <= 30 && p.Z >= -2 && p.Z <= 6 {
		return CompBoxMain, true
	}
	// Cylinder around Y axis.
	dx, dz := p.X-20, p.Z-2
	if dx*dx+dz*dz <= 7*7 && p.Y >= 0 && p.Y <= 16 {
		return CompCylinder, true
	}
	return 0, false
}

func (v *VoxelField) idx(ix, iy, iz int) int {
	return (iz*v.NY+iy)*v.NX + ix
}

func (v *VoxelField) center(ix, iy, iz int) Vec3 {
	return Vec3{
		X: v.Origin.X + (float64(ix)+0.5)*v.Cell,
		Y: v.Origin.Y + (float64(iy)+0.5)*v.Cell,
		Z: v.Origin.Z + (float64(iz)+0.5)*v.Cell,
	}
}

func (v *VoxelField) cellOf(p Vec3) (ix, iy, iz int) {
	ix = int((p.X - v.Origin.X) / v.Cell)
	iy = int((p.Y - v.Origin.Y) / v.Cell)
	iz = int((p.Z - v.Origin.Z) / v.Cell)
	if ix < 0 || ix >= v.NX || iy < 0 || iy >= v.NY || iz < 0 || iz >= v.NZ {
		return -1, -1, -1
	}
	return ix, iy, iz
}

// propagate runs a multi-source BFS through solid cells. Temperature decays
// with interior distance to keep the extrapolation visibly conservative.
func (v *VoxelField) propagate() {
	queue := make([]int, 0, 4096)
	for id, s := range v.Seeded {
		if s {
			queue = append(queue, id)
		}
	}
	dirs := [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	for head := 0; head < len(queue); head++ {
		id := queue[head]
		ix, iy, iz := v.coords(id)
		for _, d := range dirs {
			nx, ny, nz := ix+d[0], iy+d[1], iz+d[2]
			if nx < 0 || ny < 0 || nz < 0 || nx >= v.NX || ny >= v.NY || nz >= v.NZ {
				continue
			}
			nid := v.idx(nx, ny, nz)
			if !v.Solid[nid] || v.Seeded[nid] {
				continue
			}
			v.Seeded[nid] = true
			v.Distance[nid] = v.Distance[id] + 1
			decay := 1.0 - 0.045*float64(v.Distance[nid])
			if decay < 0.55 {
				decay = 0.55
			}
			v.Temp[nid] = AmbientC + (v.Temp[id]-AmbientC)*decay
			queue = append(queue, nid)
		}
	}

	// Some boundary cells can be topologically disconnected by rounding;
	// repeat BFS passes until every solid cell has a measured ancestor.
	for {
		progress := false
		for iz := 0; iz < v.NZ; iz++ {
			for iy := 0; iy < v.NY; iy++ {
				for ix := 0; ix < v.NX; ix++ {
					id := v.idx(ix, iy, iz)
					if !v.Solid[id] || v.Seeded[id] {
						continue
					}
					if t, d, ok := v.nearestSeed(ix, iy, iz); ok {
						v.Seeded[id] = true
						v.Distance[id] = d + 1
						decay := 1.0 - 0.045*float64(v.Distance[id])
						if decay < 0.55 {
							decay = 0.55
						}
						v.Temp[id] = AmbientC + (t-AmbientC)*decay
						progress = true
					}
				}
			}
		}
		if !progress {
			break
		}
	}
}

func (v *VoxelField) nearestSeed(ix, iy, iz int) (temp float64, dist int, ok bool) {
	dirs := [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	for _, d := range dirs {
		nx, ny, nz := ix+d[0], iy+d[1], iz+d[2]
		if nx < 0 || ny < 0 || nz < 0 || nx >= v.NX || ny >= v.NY || nz >= v.NZ {
			continue
		}
		nid := v.idx(nx, ny, nz)
		if v.Solid[nid] && v.Seeded[nid] {
			return v.Temp[nid], v.Distance[nid], true
		}
	}
	return 0, 0, false
}

func (v *VoxelField) coords(id int) (ix, iy, iz int) {
	ix = id % v.NX
	rest := id / v.NX
	iy = rest % v.NY
	iz = rest / v.NY
	return ix, iy, iz
}

// planeStats counts solid and measured-skin cells on a horizontal (X-Z) cut.
func (v *VoxelField) planeStats(skinThickness, planeY float64) (solid, measured int) {
	iy := int((planeY - v.Origin.Y) / v.Cell)
	for iz := 0; iz < v.NZ; iz++ {
		for ix := 0; ix < v.NX; ix++ {
			id := v.idx(ix, iy, iz)
			if !v.Solid[id] || !v.Seeded[id] {
				continue
			}
			solid++
			depth, ok := frontSkinDepth(Component(v.Comp[id]), v.center(ix, iy, iz))
			if ok && depth <= skinThickness {
				measured++
			}
		}
	}
	return solid, measured
}

// frontSkinDepth returns how far a cell sits behind the camera-facing
// surface of its component. The measured skin covers the full front wall;
// cells deeper than the wall can only be extrapolated, never measured.
func frontSkinDepth(comp Component, p Vec3) (float64, bool) {
	switch comp {
	case CompBoxTall:
		if p.X < -24 || p.X > -16 || p.Y < 0 || p.Y > 42 || p.Z < -2 || p.Z > 4 {
			return 0, false
		}
		return 4 - p.Z, true
	case CompBoxMain:
		if p.X < -12 || p.X > 12 || p.Y < 0 || p.Y > 30 || p.Z < -2 || p.Z > 6 {
			return 0, false
		}
		return 6 - p.Z, true
	case CompCylinder:
		if p.Y < 0 || p.Y > 16 {
			return 0, false
		}
		dx, dz := p.X-20, p.Z-2
		if dx*dx+dz*dz > 49 {
			return 0, false
		}
		// Front-most cylinder point is Z = 9 (center Z 2 plus radius 7).
		return 9 - p.Z, true
	}
	return 0, false
}
