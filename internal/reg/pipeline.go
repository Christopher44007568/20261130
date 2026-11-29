package reg

import (
	"math"
	"sort"

	"regtool/internal/bim"
	"regtool/internal/cloud"
	"regtool/internal/geom"
)

// centroid returns the mean point position.
func centroid(c *cloud.PointCloud) geom.Vec3 {
	var s geom.Vec3
	for _, p := range c.Points {
		s = s.Add(p.Pos)
	}
	n := float64(len(c.Points))
	return s.Scale(1 / n)
}

// CoarseYaw sweeps yaw over [0, 2π) at the given step after centroid
// alignment and keeps the candidate with the lowest mean absolute
// point-to-plane residual. It removes the need for an initial guess.
func CoarseYaw(scan *cloud.PointCloud, model *bim.Model, stepRad float64, outlier float64) (geom.RigidTransform, float64) {
	cands := CoarseCandidates(scan, model, stepRad, outlier, 1)
	return cands[0].Transform, cands[0].Cost
}

// Candidate is one coarse yaw hypothesis with its alignment cost.
type Candidate struct {
	Transform geom.RigidTransform
	Cost      float64
}

// CoarseCandidates sweeps the full yaw circle and returns the k lowest-cost
// hypotheses. Multiple distinct starts let the fine ICP escape flipped
// local minima on strongly rotated scans.
func CoarseCandidates(scan *cloud.PointCloud, model *bim.Model, stepRad float64, outlier float64, k int) []Candidate {
	scanCenter := centroid(scan)
	modelCenter := modelCentroid(scan, model, geom.Identity())

	type candidate struct {
		x    geom.RigidTransform
		cost float64
	}
	var ranked []candidate
	for yaw := 0.0; yaw < 2*math.Pi; yaw += stepRad {
		x := geom.RigidTransform{
			Yaw: yaw,
			T:   modelCenter.Sub(rotYaw(yaw, scanCenter)),
		}
		cost := meanResidual(scan, model, x, outlier)
		ranked = append(ranked, candidate{x: x, cost: cost})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].cost < ranked[j].cost })
	if k > len(ranked) {
		k = len(ranked)
	}

	// De-duplicate near-identical yaw hypotheses so the budget is spent on
	// distinct basins of attraction.
	out := make([]Candidate, 0, k)
	for _, c := range ranked {
		unique := true
		for _, seen := range out {
			if math.Abs(angleWrap(c.x.Yaw-seen.Transform.Yaw)) < 5*stepRad {
				unique = false
				break
			}
		}
		if !unique {
			continue
		}
		out = append(out, Candidate{Transform: c.x, Cost: c.cost})
		if len(out) >= k {
			break
		}
	}
	return out
}

func angleWrap(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a < -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func rotYaw(yaw float64, p geom.Vec3) geom.Vec3 {
	c, s := math.Cos(yaw), math.Sin(yaw)
	return geom.Vec3{X: c*p.X - s*p.Y, Y: s*p.X + c*p.Y, Z: p.Z}
}

// modelCentroid approximates the model centroid as seen from the scan:
// it averages the closest surface points, which is robust to parts of the
// BIM model that have no scan coverage.
func modelCentroid(scan *cloud.PointCloud, model *bim.Model, x geom.RigidTransform) geom.Vec3 {
	var s geom.Vec3
	n := 0
	for _, p := range scan.Points {
		q := x.Apply(p.Pos)
		s = s.Add(model.ClosestPoint(q).Point)
		n++
	}
	if n == 0 {
		return geom.Vec3{}
	}
	return s.Scale(1 / float64(n))
}

func meanResidual(scan *cloud.PointCloud, model *bim.Model, x geom.RigidTransform, outlier float64) float64 {
	var sum float64
	n := 0
	for _, p := range scan.Points {
		q := x.Apply(p.Pos)
		surf := model.ClosestPoint(q)
		d := geom.Dist(q, surf.Point)
		if d > outlier {
			continue
		}
		sum += d
		n++
	}
	if n == 0 {
		return math.Inf(1)
	}
	return sum / float64(n)
}

// Evaluate recomputes per-point signed deviation against the BIM model
// under transform x and stores it on each point. It returns RMSE over the
// inliers (points within outlierLimit).
func Evaluate(scan *cloud.PointCloud, model *bim.Model, x geom.RigidTransform, outlierLimit float64) (rmse float64, inliers int) {
	var sq float64
	for _, p := range scan.Points {
		q := x.Apply(p.Pos)
		surf := model.ClosestPoint(q)
		res := q.Sub(surf.Point).Dot(surf.Normal)
		p.Deviation = res
		if geom.Dist(q, surf.Point) <= outlierLimit {
			sq += res * res
			inliers++
		}
	}
	if inliers > 0 {
		rmse = math.Sqrt(sq / float64(inliers))
	}
	return rmse, inliers
}
