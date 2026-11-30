package geom

import (
	"math"
	"testing"
)

func TestOBBContainsAndCorners(t *testing.T) {
	o := NewOBB(V(1, 1), 2, 1, 0)
	if !o.Contains(V(1, 1)) || !o.Contains(V(2, 1.5)) {
		t.Fatal("axis-aligned OBB containment failed")
	}
	if o.Contains(V(2.1, 1.5)) {
		t.Fatal("point outside OBB reported inside")
	}
	rot := NewOBB(V(0, 0), 2, 2, 45)
	area := rot.Polygon().Area()
	if math.Abs(area-4) > 1e-6 {
		t.Fatalf("rotated OBB area = %v, want 4", area)
	}
}

func TestIntersectsAndPenetration(t *testing.T) {
	a := NewOBB(V(0, 0), 2, 2, 0).Polygon()
	b := NewOBB(V(1.5, 0), 2, 2, 0).Polygon()
	if !Intersects(a, b) {
		t.Fatal("overlapping boxes reported disjoint")
	}
	push := Penetration(a, b)
	if push.Len() < 0.49 || push.Len() > 0.51 {
		t.Fatalf("penetration depth = %v, want ~0.5", push.Len())
	}
	c := NewOBB(V(5, 5), 1, 1, 0).Polygon()
	if Intersects(a, c) {
		t.Fatal("disjoint boxes reported overlapping")
	}
	if (Penetration(a, c) != Vec2{}) {
		t.Fatal("penetration should be zero for disjoint boxes")
	}
}

func TestSectorContainsClockwise(t *testing.T) {
	s := NewSector(V(0, 0), 1, 90, 0)
	if s.CCW() {
		t.Fatal("sector should be clockwise")
	}
	if !s.Contains(V(0.5, 0.5)) {
		t.Fatal("first-quadrant point should be inside sector")
	}
	if s.Contains(V(-0.5, 0.5)) {
		t.Fatal("second-quadrant point should be outside sector")
	}
	if math.Abs(s.Span()-math.Pi/2) > 1e-9 {
		t.Fatalf("sector span = %v, want pi/2", s.Span())
	}
}

func TestDiskClearance(t *testing.T) {
	o := NewOBB(V(2, 0), 2, 2, 0)
	if got := DiskClearance(V(5, 0), o); math.Abs(got-2) > 1e-9 {
		t.Fatalf("clearance = %v, want 2", got)
	}
	if DiskClearance(V(2, 0), o) != 0 {
		t.Fatal("centre point must have zero clearance")
	}
}

func TestPointInPolygon(t *testing.T) {
	p := Polygon{{0, 0}, {4, 0}, {4, 3}, {0, 3}}
	if !p.Contains(V(1, 1)) || p.Contains(V(5, 5)) {
		t.Fatal("polygon containment is wrong")
	}
	if !p.Contains(V(0, 1.5)) {
		t.Fatal("boundary point must count as contained")
	}
}
