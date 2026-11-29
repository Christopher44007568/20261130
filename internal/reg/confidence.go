package reg

import (
	"math"
	"sort"

	"regtool/internal/cloud"
	"regtool/internal/geom"
)

// ConfidenceParams controls the three evidence factors.
type ConfidenceParams struct {
	NeighborRadius float64 // local statistics radius (scene units)
	DensityRef     float64 // neighbor count mapped to full density confidence
	RoughnessScale float64 // roughness (scene units) mapped to the midpoint
	ResidualScale  float64 // |deviation| mapped to the midpoint
}

// DefaultConfidenceParams derives the radius from the median nearest
// neighbor spacing if zero values are left.
func DefaultConfidenceParams() ConfidenceParams {
	return ConfidenceParams{
		NeighborRadius: 0, // auto
		DensityRef:     8,
		RoughnessScale: 0.05,
		ResidualScale:  0.05,
	}
}

// ComputeConfidence writes a 0..1 confidence score to every point.
//
// The score is the product of three independent factors:
//   - density:   well-sampled surfaces score higher than sparse edges;
//   - roughness: locally planar regions (walls, slabs, pipes) score higher;
//   - residual:  points that agree with the BIM surface score higher.
//
// Factors are combined with a geometric mean so one weak factor cannot
// zero out an otherwise well-supported point.
func ComputeConfidence(c *cloud.PointCloud, params ConfidenceParams) {
	if params.NeighborRadius <= 0 {
		// A radius of ~3.5 median spacings gives each local plane fit
		// enough neighbors while staying local to one surface.
		params.NeighborRadius = 3.5 * medianSpacing(c, autoCellHint(c))
	}
	grid := cloud.NewHashGrid(c, params.NeighborRadius)

	for _, p := range c.Points {
		idx := grid.Neighbors(p.Pos, params.NeighborRadius)
		densityFactor := smoothStep(float64(len(idx)) / params.DensityRef)

		rough := localRoughness(c, idx, p.Pos)
		roughnessFactor := 1 - smoothStep(rough/params.RoughnessScale)

		residualFactor := 1 - smoothStep(math.Abs(p.Deviation)/params.ResidualScale)

		product := geom.Clamp(densityFactor*roughnessFactor*residualFactor, 1e-4, 1)
		p.Confidence = math.Cbrt(product)
	}
}

// medianSpacing returns the median distance from each point to its nearest
// neighbor, a scale estimate that adapts to any scan resolution.
func medianSpacing(c *cloud.PointCloud, cell float64) float64 {
	grid := cloud.NewHashGrid(c, cell)
	dists := make([]float64, 0, len(c.Points))
	for _, p := range c.Points {
		best := math.Inf(1)
		// Widen the search until at least one other point is found.
		for _, r := range []float64{cell, cell * 3, cell * 9} {
			for _, j := range grid.Neighbors(p.Pos, r) {
				if c.Points[j] == p {
					continue
				}
				if d := geom.Dist(p.Pos, c.Points[j].Pos); d < best {
					best = d
				}
			}
			if !math.IsInf(best, 1) {
				break
			}
		}
		if !math.IsInf(best, 1) {
			dists = append(dists, best)
		}
	}
	if len(dists) == 0 {
		return 1
	}
	sort.Float64s(dists)
	return dists[len(dists)/2]
}

func autoCellHint(c *cloud.PointCloud) float64 {
	// Start with a coarse estimate: scene diagonal / 100.
	min, max := bounds(c)
	h := max.Sub(min).Norm() / 100
	if h <= 0 {
		h = 1
	}
	return h
}

func bounds(c *cloud.PointCloud) (geom.Vec3, geom.Vec3) {
	min := geom.Vec3{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	max := geom.Vec3{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}
	for _, p := range c.Points {
		if p.Pos.X < min.X {
			min.X = p.Pos.X
		}
		if p.Pos.Y < min.Y {
			min.Y = p.Pos.Y
		}
		if p.Pos.Z < min.Z {
			min.Z = p.Pos.Z
		}
		if p.Pos.X > max.X {
			max.X = p.Pos.X
		}
		if p.Pos.Y > max.Y {
			max.Y = p.Pos.Y
		}
		if p.Pos.Z > max.Z {
			max.Z = p.Pos.Z
		}
	}
	return min, max
}

// localRoughness is the RMS distance of neighbor points to the best-fit
// plane through them (small on walls/slabs, large at clutter or edges).
func localRoughness(c *cloud.PointCloud, idx []int, center geom.Vec3) float64 {
	if len(idx) < 4 {
		return math.Inf(1)
	}
	var cov [3][3]float64
	for _, j := range idx {
		d := c.Points[j].Pos.Sub(center)
		dv := [3]float64{d.X, d.Y, d.Z}
		for r := 0; r < 3; r++ {
			for s := 0; s < 3; s++ {
				cov[r][s] += dv[r] * dv[s]
			}
		}
	}
	n := float64(len(idx))
	normal := smallestEigenVector(cov)
	var sq float64
	for _, j := range idx {
		res := c.Points[j].Pos.Sub(center).Dot(normal)
		sq += res * res
	}
	return math.Sqrt(sq / n)
}

// smallestEigenVector finds the eigenvector of the smallest eigenvalue of a
// 3x3 symmetric matrix via Jacobi rotation sweeps.
func smallestEigenVector(a [3][3]float64) geom.Vec3 {
	v := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for sweep := 0; sweep < 20; sweep++ {
		off := math.Abs(a[0][1]) + math.Abs(a[0][2]) + math.Abs(a[1][2])
		if off < 1e-14 {
			break
		}
		jacobiRotate(&a, &v, 0, 1)
		jacobiRotate(&a, &v, 0, 2)
		jacobiRotate(&a, &v, 1, 2)
	}
	// Column with the smallest diagonal eigenvalue.
	best := 0
	if a[1][1] < a[best][best] {
		best = 1
	}
	if a[2][2] < a[best][best] {
		best = 2
	}
	return geom.Vec3{X: v[0][best], Y: v[1][best], Z: v[2][best]}
}

// largestEigenVector returns the eigenvector associated with the largest
// eigenvalue, i.e. the principal axis of a point distribution.
func largestEigenVector(a [3][3]float64) geom.Vec3 {
	v := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for sweep := 0; sweep < 20; sweep++ {
		off := math.Abs(a[0][1]) + math.Abs(a[0][2]) + math.Abs(a[1][2])
		if off < 1e-14 {
			break
		}
		jacobiRotate(&a, &v, 0, 1)
		jacobiRotate(&a, &v, 0, 2)
		jacobiRotate(&a, &v, 1, 2)
	}
	best := 0
	if a[1][1] > a[best][best] {
		best = 1
	}
	if a[2][2] > a[best][best] {
		best = 2
	}
	return geom.Vec3{X: v[0][best], Y: v[1][best], Z: v[2][best]}
}

func jacobiRotate(a, v *[3][3]float64, p, q int) {
	if math.Abs(a[p][q]) < 1e-18 {
		return
	}
	tau := (a[q][q] - a[p][p]) / (2 * a[p][q])
	t := 1.0
	if tau >= 0 {
		t = 1 / (tau + math.Sqrt(1+tau*tau))
	} else {
		t = -1 / (-tau + math.Sqrt(1+tau*tau))
	}
	c := 1 / math.Sqrt(1+t*t)
	s := t * c

	app, aqq, apq := a[p][p], a[q][q], a[p][q]
	a[p][p] = c*c*app - 2*s*c*apq + s*s*aqq
	a[q][q] = s*s*app + 2*s*c*apq + c*c*aqq
	a[p][q], a[q][p] = 0, 0
	for _, r := range []int{0, 1, 2} {
		if r == p || r == q {
			continue
		}
		arp, arq := a[r][p], a[r][q]
		a[r][p] = c*arp - s*arq
		a[p][r] = a[r][p]
		a[r][q] = s*arp + c*arq
		a[q][r] = a[r][q]
	}
	for r := 0; r < 3; r++ {
		vp, vq := v[r][p], v[r][q]
		v[r][p] = c*vp - s*vq
		v[r][q] = s*vp + c*vq
	}
}

func smoothStep(t float64) float64 {
	t = geom.Clamp(t, 0, 1)
	return t * t * (3 - 2*t)
}
