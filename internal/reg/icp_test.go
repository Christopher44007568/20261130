package reg

import (
	"math"
	"math/rand"
	"testing"

	"regtool/internal/geom"
	"regtool/internal/scene"
)

func TestRegistrationRecoversGroundTruth(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	truth := geom.RigidTransform{
		Yaw: 0.18,
		T:   geom.Vec3{X: 0.42, Y: -0.31, Z: 0.05},
	}
	desc := scene.Build(rng, 0.02, truth)

	cfg := DefaultConfig()
	cfg.OutlierLimit = 0.6
	coarse, _ := CoarseYaw(desc.Cloud, desc.Model, 0.05, cfg.OutlierLimit)
	rep := Register(desc.Cloud, desc.Model, coarse, cfg)
	if !rep.Converged {
		t.Fatal("registration did not converge")
	}

	want := truth.Invert()
	dYaw := math.Mod(rep.Transform.Yaw-want.Yaw+math.Pi, 2*math.Pi) - math.Pi
	if math.Abs(dYaw) > 0.5*math.Pi/180 {
		t.Fatalf("yaw recovery error too large: %.4f deg", math.Abs(dYaw)*180/math.Pi)
	}
	if rep.Transform.T.Sub(want.T).Norm() > 0.02 {
		t.Fatalf("translation recovery error too large: %v", rep.Transform.T.Sub(want.T).Norm())
	}
	if rep.RMSE > 0.05 {
		t.Fatalf("post-registration RMSE too large: %v", rep.RMSE)
	}
}

func TestRegistrationHandlesLargeYaw(t *testing.T) {
	rng := rand.New(rand.NewSource(31337))
	truth := geom.RigidTransform{
		Yaw: 1.2, // ~69 degrees, well beyond single-basin ICP capture range
		T:   geom.Vec3{X: 0.8, Y: -0.7, Z: 0.15},
	}
	desc := scene.Build(rng, 0.02, truth)

	cfg := DefaultConfig()
	cfg.OutlierLimit = 0.6
	candidates := CoarseCandidates(desc.Cloud, desc.Model, 0.05, cfg.OutlierLimit, 8)
	rep := RegisterMultiStart(desc.Cloud, desc.Model, candidates, cfg)

	want := truth.Invert()
	dYaw := math.Mod(rep.Transform.Yaw-want.Yaw+math.Pi, 2*math.Pi) - math.Pi
	if math.Abs(dYaw) > 0.5*math.Pi/180 {
		t.Fatalf("large-yaw recovery failed: %.4f deg", math.Abs(dYaw)*180/math.Pi)
	}
	if rep.Transform.T.Sub(want.T).Norm() > 0.02 {
		t.Fatalf("large-yaw translation failed: %v", rep.Transform.T.Sub(want.T).Norm())
	}
}

func TestRegistrationHasNoTiltDOF(t *testing.T) {
	// No matter what the data looks like, the estimated transform must have
	// zero roll/pitch: its vertical action is pure translation.
	rng := rand.New(rand.NewSource(7))
	truth := geom.RigidTransform{Yaw: 0.1, T: geom.Vec3{X: 0.2, Y: 0.2, Z: 0.1}}
	desc := scene.Build(rng, 0.01, truth)
	cfg := DefaultConfig()
	cfg.OutlierLimit = 0.6
	coarse, _ := CoarseYaw(desc.Cloud, desc.Model, 0.1, cfg.OutlierLimit)
	rep := Register(desc.Cloud, desc.Model, coarse, cfg)

	up := geom.Vec3{Z: 1}
	tilted := rep.Transform.ApplyVec(up)
	if math.Abs(tilted.Dot(up)-1) > 1e-12 {
		t.Fatalf("registration introduced tilt: %+v", tilted)
	}
}

func TestSPDSolver(t *testing.T) {
	// Known positive-definite system.
	a := [][]float64{{4, 1}, {1, 3}}
	b := []float64{1, 2}
	x, ok := solveSPD(a, b)
	if !ok {
		t.Fatal("solver reported singularity")
	}
	want := []float64{1.0 / 11, 7.0 / 11}
	for i := range x {
		if math.Abs(x[i]-want[i]) > 1e-10 {
			t.Fatalf("component %d: got %v want %v", i, x[i], want[i])
		}
	}
}
