package main

import (
	"math"
)

type SensorSample struct {
	Inside      bool
	Ideal       bool
	Blocked     bool
	Quality     float64
	Distance    float64
	RangeNorm   float64
	HAngle      float64
	VAngle      float64
	U           float64
	V           float64
	FirstWall   string
	FirstHitT   float64
	FirstHitPos Vec2
}

// EvaluateSensor measures one floor point. A ray is first tested against the
// rectangular frustum, then against finite-height wall segments.
func EvaluateSensor(s Sensor, point Vec3, walls []Wall) SensorSample {
	var out SensorSample
	delta := point.Sub(s.Pos)
	out.Distance = delta.Length()
	if out.Distance < 1e-6 || s.Range <= 1e-6 {
		return out
	}
	dir := delta.Scale(1 / out.Distance)
	basis := MakeSensorBasis(s.Yaw, s.Pitch)
	forwardDot := dir.Dot(basis.Forward)
	if forwardDot <= 1e-6 {
		return out
	}
	out.HAngle = math.Atan2(dir.Dot(basis.Right), forwardDot)
	out.VAngle = math.Atan2(dir.Dot(basis.Up), forwardDot)
	if math.Abs(out.HAngle) > s.HFOV*0.5*degToRad+1e-9 {
		return out
	}
	if math.Abs(out.VAngle) > s.VFOV*0.5*degToRad+1e-9 {
		return out
	}
	out.RangeNorm = out.Distance / s.Range
	if out.RangeNorm > 1 {
		return out
	}
	out.Inside = true
	out.Ideal = true
	out.U = math.Tan(out.HAngle) / math.Tan(s.HFOV*0.5*degToRad)
	out.V = math.Tan(out.VAngle) / math.Tan(s.VFOV*0.5*degToRad)

	if wall, hit, ok := FirstWallHit(s.Pos, point, walls); ok {
		out.Blocked = true
		out.FirstWall = wall.Label
		out.FirstHitT = hit.T
		out.FirstHitPos = hit.Point
		return out
	}

	rangeFall := 1 - 0.44*math.Pow(out.RangeNorm, 1.65)
	edge := math.Max(math.Abs(out.U), math.Abs(out.V))
	angularFall := 1 - 0.24*edge*edge
	incidence := 0.72 + 0.28*math.Sqrt(math.Max(0, -dir.Z))
	out.Quality = clamp01(s.Power * rangeFall * angularFall * incidence)
	return out
}

// FirstWallHit returns the nearest wall crossed by a 3D segment.
func FirstWallHit(origin, target Vec3, walls []Wall) (Wall, SegmentHit, bool) {
	start := origin.Vec2()
	end := target.Vec2()
	best := SegmentHit{T: math.Inf(1)}
	var bestWall Wall
	found := false
	for _, wall := range walls {
		t, _, ok := SegmentSegment(start, end, wall.A, wall.B)
		if !ok || t <= 1e-6 || t >= 1-1e-6 || t >= best.T {
			continue
		}
		z := origin.Z + (target.Z-origin.Z)*t
		if z < -1e-9 || z > wall.Height+1e-9 {
			continue
		}
		best = SegmentHit{
			T:      t,
			Point:  start.Add(end.Sub(start).Scale(t)),
			Height: z,
		}
		bestWall = wall
		found = true
	}
	return bestWall, best, found
}

func PointSegmentDistance(p, a, b Vec2) float64 {
	ab := b.Sub(a)
	denom := ab.Dot(ab)
	if denom < 1e-12 {
		return p.Distance(a)
	}
	t := clamp01(p.Sub(a).Dot(ab) / denom)
	return p.Distance(a.Add(ab.Scale(t)))
}

func InWallFootprint(p Vec2, walls []Wall) bool {
	for _, wall := range walls {
		if PointSegmentDistance(p, wall.A, wall.B) <= wall.Thickness*0.5 {
			return true
		}
	}
	return false
}

type Cell struct {
	Quality float64
	Best    int
	Ideal   bool
	Blocked bool
}

type CoverageGrid struct {
	Min, Max   Vec2
	NX, NY     int
	Sensors    []Sensor
	Cells      []Cell
	Qualities  []float64 // cells × sensors, row-major by cell then sensor
	TargetMask []bool
	IdealMask  []bool
	BlockMask  []bool
}

func BuildCoverage(scene Scene, sensors []Sensor, nx, ny int) *CoverageGrid {
	if nx < 1 {
		nx = 1
	}
	if ny < 1 {
		ny = 1
	}
	g := &CoverageGrid{
		Min: scene.Min, Max: scene.Max, NX: nx, NY: ny,
		Sensors:    sensors,
		Cells:      make([]Cell, nx*ny),
		Qualities:  make([]float64, nx*ny*len(sensors)),
		TargetMask: make([]bool, nx*ny),
		IdealMask:  make([]bool, nx*ny*len(sensors)),
		BlockMask:  make([]bool, nx*ny*len(sensors)),
	}
	dx := (g.Max.X - g.Min.X) / float64(nx)
	dy := (g.Max.Y - g.Min.Y) / float64(ny)
	for iy := 0; iy < ny; iy++ {
		for ix := 0; ix < nx; ix++ {
			idx := iy*nx + ix
			p := Vec3{
				X: g.Min.X + (float64(ix)+0.5)*dx,
				Y: g.Min.Y + (float64(iy)+0.5)*dy,
				Z: 0,
			}
			if InWallFootprint(p.Vec2(), scene.Walls) {
				continue
			}
			g.TargetMask[idx] = true
			cell := &g.Cells[idx]
			best := -1
			for si := range sensors {
				if !sensors[si].Enabled {
					continue
				}
				sample := EvaluateSensor(sensors[si], p, scene.Walls)
				q := sample.Quality
				g.Qualities[idx*len(sensors)+si] = q
				g.IdealMask[idx*len(sensors)+si] = sample.Ideal
				g.BlockMask[idx*len(sensors)+si] = sample.Blocked
				if sample.Ideal {
					cell.Ideal = true
				}
				if sample.Blocked {
					cell.Blocked = true
				}
				if q > cell.Quality {
					cell.Quality = q
					best = si
				}
			}
			cell.Best = best
		}
	}
	return g
}

func (g *CoverageGrid) CellAt(ix, iy int) *Cell {
	if ix < 0 || iy < 0 || ix >= g.NX || iy >= g.NY {
		return nil
	}
	return &g.Cells[iy*g.NX+ix]
}

func (g *CoverageGrid) Center(ix, iy int) Vec2 {
	dx := (g.Max.X - g.Min.X) / float64(g.NX)
	dy := (g.Max.Y - g.Min.Y) / float64(g.NY)
	return Vec2{g.Min.X + (float64(ix)+0.5)*dx, g.Min.Y + (float64(iy)+0.5)*dy}
}

func (g *CoverageGrid) CellArea() float64 {
	return (g.Max.X - g.Min.X) * (g.Max.Y - g.Min.Y) /
		float64(g.NX*g.NY)
}

// SampledQuality performs bilinear filtering over the solved field. Empty wall
// cells contribute zero, so heat never bleeds through a partition.
func (g *CoverageGrid) SampledQuality(p Vec2) float64 {
	dx := (g.Max.X - g.Min.X) / float64(g.NX)
	dy := (g.Max.Y - g.Min.Y) / float64(g.NY)
	fx := (p.X-g.Min.X)/dx - 0.5
	fy := (p.Y-g.Min.Y)/dy - 0.5
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	value := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= g.NX || y >= g.NY {
			return 0
		}
		i := y*g.NX + x
		if !g.TargetMask[i] {
			return 0
		}
		return g.Cells[i].Quality
	}
	v00 := value(x0, y0)
	v10 := value(x0+1, y0)
	v01 := value(x0, y0+1)
	v11 := value(x0+1, y0+1)
	return lerp(lerp(v00, v10, tx), lerp(v01, v11, tx), ty)
}

func (g *CoverageGrid) CoverageCount(p Vec2, threshold float64) int {
	dx := (g.Max.X - g.Min.X) / float64(g.NX)
	dy := (g.Max.Y - g.Min.Y) / float64(g.NY)
	ix := int((p.X - g.Min.X) / dx)
	iy := int((p.Y - g.Min.Y) / dy)
	if ix < 0 || iy < 0 || ix >= g.NX || iy >= g.NY {
		return 0
	}
	i := iy*g.NX + ix
	if !g.TargetMask[i] {
		return 0
	}
	n := 0
	for si := range g.Sensors {
		if g.Qualities[i*len(g.Sensors)+si] >= threshold {
			n++
		}
	}
	return n
}

func (g *CoverageGrid) CellFlags(ix, iy int) (bool, bool) {
	if ix < 0 || iy < 0 || ix >= g.NX || iy >= g.NY {
		return false, false
	}
	i := iy*g.NX + ix
	if !g.TargetMask[i] {
		return false, false
	}
	ideal, blocked := false, false
	for si := range g.Sensors {
		mi := i*len(g.Sensors) + si
		ideal = ideal || g.IdealMask[mi]
		blocked = blocked || g.BlockMask[mi]
	}
	return ideal, blocked
}

type SensorStats struct {
	Name        string
	IdealArea   float64
	CoveredArea float64
	BlockedArea float64
	MeanQuality float64
}

type CoverageStats struct {
	TargetArea    float64
	CoveredArea   float64
	BlindArea     float64
	BlockedArea   float64
	RedundantArea float64
	CoveredPct    float64
	BlindPct      float64
	MeanQuality   float64
	MeanCovered   float64
	Threshold     float64
	Sensors       []SensorStats
}

func (g *CoverageGrid) Stats(threshold float64) CoverageStats {
	var st CoverageStats
	st.Threshold = threshold
	area := g.CellArea()
	sensorIdeal := make([]float64, len(g.Sensors))
	sensorCovered := make([]float64, len(g.Sensors))
	sensorBlocked := make([]float64, len(g.Sensors))
	sensorQSum := make([]float64, len(g.Sensors))
	sensorQCount := make([]int, len(g.Sensors))
	var qSum float64
	var coveredQSum float64
	var coveredCells int
	var targetCells int

	for i := range g.Cells {
		cell := &g.Cells[i]
		if !g.TargetMask[i] {
			continue
		}
		targetCells++
		st.TargetArea += area
		qSum += cell.Quality
		if cell.Quality >= threshold && cell.Quality > 0 {
			st.CoveredArea += area
			coveredQSum += cell.Quality
			coveredCells++
		} else {
			st.BlindArea += area
			if cell.Blocked && cell.Quality <= 1e-9 {
				st.BlockedArea += area
			}
		}
		active := 0
		for si := range g.Sensors {
			mi := i*len(g.Sensors) + si
			q := g.Qualities[mi]
			if q > 1e-9 {
				sensorQSum[si] += q
				sensorQCount[si]++
			}
			if q >= threshold {
				active++
				sensorCovered[si] += area
			}
			if g.IdealMask[mi] {
				sensorIdeal[si] += area
			}
			if g.BlockMask[mi] {
				sensorBlocked[si] += area
			}
		}
		if active >= 2 {
			st.RedundantArea += area
		}
	}
	if st.TargetArea > 0 {
		st.CoveredPct = st.CoveredArea / st.TargetArea * 100
		st.BlindPct = st.BlindArea / st.TargetArea * 100
		if targetCells > 0 {
			st.MeanQuality = qSum / float64(targetCells)
		}
	}
	if coveredCells > 0 {
		st.MeanCovered = coveredQSum / float64(coveredCells)
	}
	for si, s := range g.Sensors {
		ss := SensorStats{
			Name:        s.Name,
			IdealArea:   sensorIdeal[si],
			CoveredArea: sensorCovered[si],
			BlockedArea: sensorBlocked[si],
		}
		if sensorQCount[si] > 0 {
			ss.MeanQuality = sensorQSum[si] / float64(sensorQCount[si])
		}
		st.Sensors = append(st.Sensors, ss)
	}
	return st
}
