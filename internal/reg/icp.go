package reg

import (
	"math"

	"regtool/internal/bim"
	"regtool/internal/cloud"
	"regtool/internal/geom"
)

// Config holds ICP tuning parameters.
type Config struct {
	MaxIterations int
	Tolerance     float64 // stop when the parameter update norm falls below
	HuberDelta    float64 // robust kernel transition (in scene units)
	OutlierLimit  float64 // correspondences farther than this are ignored
}

// DefaultConfig returns conservative scene-unit-agnostic defaults.
func DefaultConfig() Config {
	return Config{
		MaxIterations: 60,
		Tolerance:     1e-7,
		HuberDelta:    0.08,
		OutlierLimit:  1.0,
	}
}

// Report summarizes one registration run.
type Report struct {
	Transform      geom.RigidTransform
	Iterations     int
	Converged      bool
	RMSE           float64
	InlierFraction float64
	History        []float64 // per-iteration mean inlier residual
}

// Register aligns the scan cloud to the BIM model with a 4-DOF rigid
// transform (yaw about Z + 3D translation). The cloud itself is never
// warped: the same transform is later applied to every point, so straight
// pipes stay straight and the floor plane stays horizontal.
func Register(scan *cloud.PointCloud, model *bim.Model, init geom.RigidTransform, cfg Config) Report {
	x := init
	rep := Report{Transform: x}

	for it := 0; it < cfg.MaxIterations; it++ {
		atA := make([][]float64, 4)
		for i := range atA {
			atA[i] = make([]float64, 4)
		}
		atb := make([]float64, 4)

		var sumSq, sumRes float64
		inliers := 0

		for _, p := range scan.Points {
			q := x.Apply(p.Pos)
			surf := model.ClosestPoint(q)
			res := q.Sub(surf.Point).Dot(surf.Normal)
			d := geom.Dist(q, surf.Point)
			if d > cfg.OutlierLimit {
				continue
			}

			// Huber robust weight.
			ad := math.Abs(res)
			w := 1.0
			if ad > cfg.HuberDelta {
				w = cfg.HuberDelta / ad
			}

			// Jacobian of the point-to-plane residual w.r.t.
			// [dyaw, dtx, dty, dtz] (local update composed on the right).
			j := jacobian(q, x.T, surf.Normal)
			for r := 0; r < 4; r++ {
				atb[r] += w * j[r] * res
				for c := 0; c < 4; c++ {
					atA[r][c] += w * j[r] * j[c]
				}
			}
			sumSq += res * res
			sumRes += math.Abs(res)
			inliers++
		}

		if inliers < 7 {
			break
		}
		rep.History = append(rep.History, sumRes/float64(inliers))

		// Gauss-Newton step: (JᵀWJ) δ = -JᵀWr.
		delta, ok := solveSPD(atA, neg(atb))
		if !ok {
			break
		}
		var d [4]float64
		copy(d[:], delta)
		x = x.Delta(d)

		rep.Iterations = it + 1
		rep.RMSE = math.Sqrt(sumSq / float64(inliers))
		rep.InlierFraction = float64(inliers) / float64(len(scan.Points))

		updateNorm := math.Sqrt(d[1]*d[1] + d[2]*d[2] + d[3]*d[3])
		if updateNorm < cfg.Tolerance && math.Abs(d[0]) < cfg.Tolerance {
			rep.Converged = true
			break
		}
	}
	rep.Transform = x
	return rep
}

// RegisterMultiStart runs ICP from every coarse candidate and returns the
// report with the lowest final RMSE. This makes registration robust to
// large initial yaw where a single start can settle into a flipped basin.
func RegisterMultiStart(scan *cloud.PointCloud, model *bim.Model, inits []Candidate, cfg Config) Report {
	best := Report{RMSE: math.Inf(1)}
	for _, c := range inits {
		rep := Register(scan, model, c.Transform, cfg)
		if rep.RMSE < best.RMSE {
			best = rep
		}
	}
	return best
}

func neg(v []float64) []float64 {
	out := make([]float64, len(v))
	for i := range v {
		out[i] = -v[i]
	}
	return out
}

// jacobian returns d(residual)/d(params) at transformed point q with
// target-plane unit normal n. Rz'(yaw)*p equals (-qy+ty, qx-tx, 0), so the
// yaw derivative only acts through the horizontal components of n.
func jacobian(q, t, n geom.Vec3) [4]float64 {
	// d/dδ Rz(δ)(Rz(yaw)p) at δ=0, with q = Rz(yaw)p + T.
	rotDeriv := geom.Vec3{X: -(q.Y - t.Y), Y: q.X - t.X, Z: 0}
	return [4]float64{
		rotDeriv.Dot(n), // dyaw
		n.X,             // dtx
		n.Y,             // dty
		n.Z,             // dtz
	}
}
