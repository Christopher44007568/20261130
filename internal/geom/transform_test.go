package geom

import (
	"math"
	"testing"
)

func TestRigidTransformPreservesDistances(t *testing.T) {
	x := RigidTransform{
		Yaw: 0.73,
		T:   Vec3{X: 1.2, Y: -3.4, Z: 0.9},
	}
	pts := []Vec3{
		{X: 0, Y: 0, Z: 0},
		{X: 2.5, Y: -1.1, Z: 4.2},
		{X: -3.0, Y: 2.7, Z: 0.4},
		{X: 1.9, Y: 1.9, Z: -0.6},
	}
	for i := 0; i < len(pts); i++ {
		for j := i + 1; j < len(pts); j++ {
			before := Dist(pts[i], pts[j])
			after := Dist(x.Apply(pts[i]), x.Apply(pts[j]))
			if math.Abs(before-after) > 1e-12 {
				t.Fatalf("distance changed: before=%v after=%v", before, after)
			}
		}
	}
}

func TestRigidTransformKeepsHorizontalPlaneHorizontal(t *testing.T) {
	// A yaw+translation transform must leave the Z axis invariant, so any
	// horizontal plane remains horizontal (no roll/pitch DOF exists).
	x := RigidTransform{
		Yaw: 1.3,
		T:   Vec3{X: 5, Y: -2, Z: 0.4},
	}
	up := Vec3{Z: 1}
	got := x.ApplyVec(up)
	if math.Abs(got.Dot(up)-1) > 1e-12 {
		t.Fatalf("vertical axis tilted: %v", got)
	}

	// Two points sharing a Z value must still share a Z value afterwards.
	a := Vec3{X: 1, Y: 2, Z: 0.5}
	b := Vec3{X: -4, Y: 7, Z: 0.5}
	if math.Abs(x.Apply(a).Z-x.Apply(b).Z) > 1e-12 {
		t.Fatal("horizontal plane was tilted")
	}
}

func TestRigidTransformKeepsStraightLineStraight(t *testing.T) {
	// A straight pipe centerline must remain exactly collinear after any
	// allowed transform (rigid motions preserve straightness).
	x := RigidTransform{Yaw: 0.41, T: Vec3{X: 0.8, Y: 0.2, Z: 1.1}}
	dir := Vec3{X: 1, Y: 0.3, Z: 0.2}.Normalized()
	start := Vec3{X: -2, Y: 1, Z: 1.5}

	p0 := x.Apply(start)
	p1 := x.Apply(start.Add(dir.Scale(3)))
	p2 := x.Apply(start.Add(dir.Scale(7)))
	moved := p1.Sub(p0)
	proj := p0.Add(moved.Normalized().Scale(p2.Sub(p0).Dot(moved.Normalized())))
	if Dist(proj, p2) > 1e-12 {
		t.Fatalf("centerline bent: deviation=%v", Dist(proj, p2))
	}
}

func TestInverseRoundTrip(t *testing.T) {
	x := RigidTransform{Yaw: 0.9, T: Vec3{X: -1.5, Y: 2.2, Z: 0.7}}
	p := Vec3{X: 3.1, Y: -0.7, Z: 2.4}
	got := x.Invert().Apply(x.Apply(p))
	if Dist(got, p) > 1e-12 {
		t.Fatalf("inverse round trip failed: %v vs %v", got, p)
	}
}
