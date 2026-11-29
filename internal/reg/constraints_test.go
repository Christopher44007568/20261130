package reg

import (
	"math"
	"math/rand"
	"testing"

	"regtool/internal/geom"
	"regtool/internal/scene"
)

// registeredScan runs the full pipeline and returns the cloud transformed
// into the BIM frame.
func registeredScan(t *testing.T) *scene.Description {
	t.Helper()
	rng := rand.New(rand.NewSource(99))
	truth := geom.RigidTransform{
		Yaw: 0.22,
		T:   geom.Vec3{X: -0.4, Y: 0.33, Z: 0.08},
	}
	desc := scene.Build(rng, 0.02, truth)
	cfg := DefaultConfig()
	cfg.OutlierLimit = 0.6
	coarse, _ := CoarseYaw(desc.Cloud, desc.Model, 0.05, cfg.OutlierLimit)
	rep := Register(desc.Cloud, desc.Model, coarse, cfg)
	for _, p := range desc.Cloud.Points {
		p.Pos = rep.Transform.Apply(p.Pos)
	}
	return desc
}

func TestFloorStaysHorizontalAfterRegistration(t *testing.T) {
	desc := registeredScan(t)

	// Fit a plane to the lowest layer of points (the floor slab samples).
	var floor []geom.Vec3
	minZ := math.Inf(1)
	for _, p := range desc.Cloud.Points {
		if p.Pos.Z < minZ {
			minZ = p.Pos.Z
		}
	}
	for _, p := range desc.Cloud.Points {
		if p.Pos.Z-minZ < 0.05 {
			floor = append(floor, p.Pos)
		}
	}
	if len(floor) < 50 {
		t.Fatalf("not enough floor points: %d", len(floor))
	}

	// The fitted normal must align with the vertical axis.
	var center geom.Vec3
	for _, p := range floor {
		center = center.Add(p)
	}
	center = center.Scale(1 / float64(len(floor)))
	var cov [3][3]float64
	for _, p := range floor {
		d := p.Sub(center)
		dv := [3]float64{d.X, d.Y, d.Z}
		for r := 0; r < 3; r++ {
			for s := 0; s < 3; s++ {
				cov[r][s] += dv[r] * dv[s]
			}
		}
	}
	normal := smallestEigenVector(cov)
	if math.Abs(math.Abs(normal.Z)-1) > 1e-6 {
		t.Fatalf("floor normal not vertical: %+v", normal)
	}
}

func TestPipePointsStayCollinear(t *testing.T) {
	desc := registeredScan(t)

	// The X-axis pipe runs through (0, 0, 1.8) with radius 0.18. Collect
	// the scan points sampling that pipe (roughly on its cylindrical wall).
	var pipe []geom.Vec3
	for _, p := range desc.Cloud.Points {
		if math.Abs(p.Pos.Z-1.8) < 0.22 && math.Abs(p.Pos.Y) < 0.22 &&
			math.Abs(p.Pos.X) < 2.6 {
			pipe = append(pipe, p.Pos)
		}
	}
	if len(pipe) < 100 {
		t.Fatalf("not enough pipe points: %d", len(pipe))
	}

	// Fit the dominant axis with PCA; a bent centerline would spread the
	// perpendicular residual well beyond the isotropic measurement noise.
	var center geom.Vec3
	for _, p := range pipe {
		center = center.Add(p)
	}
	center = center.Scale(1 / float64(len(pipe)))
	var cov [3][3]float64
	for _, p := range pipe {
		d := p.Sub(center)
		dv := [3]float64{d.X, d.Y, d.Z}
		for r := 0; r < 3; r++ {
			for s := 0; s < 3; s++ {
				cov[r][s] += dv[r] * dv[s]
			}
		}
	}
	axis := largestEigenVector(cov)

	var sq float64
	for _, p := range pipe {
		d := p.Sub(center)
		perp := d.Sub(axis.Scale(d.Dot(axis)))
		sq += perp.Norm2()
	}
	rms := math.Sqrt(sq / float64(len(pipe)))
	// Points sit on a radius-0.18 wall, so perpendicular RMS naturally
	// equals the radius (~0.18). A bent pipe would inflate it beyond the
	// radius plus the 3-sigma noise floor.
	if rms > 0.18+0.06 {
		t.Fatalf("pipe appears bent: perpendicular RMS %v", rms)
	}
}
