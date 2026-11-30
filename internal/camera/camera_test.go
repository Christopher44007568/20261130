package camera

import (
	"testing"

	"tracker/internal/geom"
)

func TestHomographyPoseAgreesOnPlane(t *testing.T) {
	in := DefaultIntrinsics()
	pose := LookAt(
		geom.Vec3{X: 0.4, Y: -0.1, Z: -5},
		geom.Vec3{X: 0, Y: 0, Z: 0},
		geom.Vec3{Y: 1},
		in,
	)
	h := homographyForPose(pose)
	got, err := FromHomography(h, in)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []geom.Vec2{
		{X: -1, Y: -0.5}, {X: 0, Y: 0}, {X: 1, Y: 0.7},
	} {
		want := h.MulVec(p)
		have, z := got.Project(geom.Vec3{X: p.X, Y: p.Y})
		if z <= 0 || geom.Distance(want, have) > 1e-6 {
			t.Fatalf("plane point %v: want %v got %v depth %.3f", p, want, have, z)
		}
	}
}

func TestPlaneOriginRoundTrip(t *testing.T) {
	in := DefaultIntrinsics()
	pose := LookAt(
		geom.Vec3{X: -0.3, Y: 0.2, Z: -4},
		geom.Vec3{X: 0.1, Y: 0, Z: 0},
		geom.Vec3{Y: 1},
		in,
	)
	want := geom.Vec3{X: 0.7, Y: -0.4, Z: 0}
	px, _ := pose.Project(want)
	got, ok := pose.PlaneOrigin(px)
	if !ok || geom.Distance(geom.Vec2{X: got.X, Y: got.Y}, geom.Vec2{X: want.X, Y: want.Y}) > 1e-7 {
		t.Fatalf("round trip: want %v got %v", want, got)
	}
}

func homographyForPose(p Pose) geom.Mat3 {
	r1 := geom.Vec3{X: p.R[0][0], Y: p.R[1][0], Z: p.R[2][0]}
	r2 := geom.Vec3{X: p.R[0][1], Y: p.R[1][1], Z: p.R[2][1]}
	h := geom.Mat3{
		{p.K[0][0]*r1.X + p.K[0][2]*r1.Z, p.K[0][0]*r2.X + p.K[0][2]*r2.Z, p.K[0][0]*p.T.X + p.K[0][2]*p.T.Z},
		{p.K[1][1]*r1.Y + p.K[1][2]*r1.Z, p.K[1][1]*r2.Y + p.K[1][2]*r2.Z, p.K[1][1]*p.T.Y + p.K[1][2]*p.T.Z},
		{r1.Z, r2.Z, p.T.Z},
	}
	return h.Normalize()
}
