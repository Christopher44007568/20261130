package bim

import (
	"math"
	"testing"

	"regtool/internal/geom"
)

func TestBoxClosestPoint(t *testing.T) {
	box := &Primitive{
		Kind: KindBox,
		Min:  geom.Vec3{X: 0, Y: 0, Z: 0},
		Max:  geom.Vec3{X: 1, Y: 2, Z: 3},
	}
	// Outside along +X.
	s := box.ClosestPoint(geom.Vec3{X: 1.4, Y: 1, Z: 1.5})
	if s.Point != (geom.Vec3{X: 1, Y: 1, Z: 1.5}) {
		t.Fatalf("unexpected closest point: %+v", s.Point)
	}
	if math.Abs(s.Normal.X-1) > 1e-12 {
		t.Fatalf("expected +X normal, got %+v", s.Normal)
	}

	// Inside: nearest face is -Z.
	s = box.ClosestPoint(geom.Vec3{X: 0.5, Y: 1, Z: 0.2})
	if math.Abs(s.Point.Z) > 1e-12 || math.Abs(s.Normal.Z+1) > 1e-12 {
		t.Fatalf("inside query wrong: point=%+v normal=%+v", s.Point, s.Normal)
	}
}

func TestCylinderClosestPointSide(t *testing.T) {
	cyl := &Primitive{
		Kind: KindCylinder, Axis: 0, // X axis
		Center: geom.Vec3{Z: 2}, Radius: 1, HalfLen: 5,
	}
	// Radially outside at mid-length along +Y (perpendicular to X axis).
	q := geom.Vec3{X: 0, Y: 1.6, Z: 2}
	s := cyl.ClosestPoint(q)
	want := geom.Vec3{X: 0, Y: 1, Z: 2}
	if geom.Dist(s.Point, want) > 1e-12 {
		t.Fatalf("side closest point wrong: %+v", s.Point)
	}
	if math.Abs(s.Normal.Y-1) > 1e-12 {
		t.Fatalf("side normal wrong: %+v", s.Normal)
	}
}

func TestCylinderClosestPointCap(t *testing.T) {
	cyl := &Primitive{
		Kind: KindCylinder, Axis: 2,
		Center: geom.Vec3{}, Radius: 1, HalfLen: 2,
	}
	// Just beyond the +Z cap but inside its radius projects onto the cap face.
	q := geom.Vec3{X: 0.3, Y: 0, Z: 2.4}
	s := cyl.ClosestPoint(q)
	want := geom.Vec3{X: 0.3, Y: 0, Z: 2}
	if geom.Dist(s.Point, want) > 1e-12 {
		t.Fatalf("cap closest point wrong: %+v", s.Point)
	}
	if math.Abs(s.Normal.Z-1) > 1e-12 {
		t.Fatalf("cap normal wrong: %+v", s.Normal)
	}

	// Beyond the cap and outside its radius: rim point with blended normal.
	q = geom.Vec3{X: 1.4, Y: 0, Z: 2.4}
	s = cyl.ClosestPoint(q)
	if math.Abs(s.Point.Z-2) > 1e-12 || math.Abs(s.Point.X-1) > 1e-12 {
		t.Fatalf("rim closest point wrong: %+v", s.Point)
	}
}
