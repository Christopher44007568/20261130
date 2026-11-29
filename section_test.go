package main

import (
	"math"
	"testing"
)

var testPlanes = []Plane{
	{P: Vec3{0, 4.0, 0}, N: Vec3{0, 1, 0}},  // full section
	{P: Vec3{0, 5.5, 0}, N: Vec3{0, 1, 0}},  // stair section
	{P: Vec3{0, 0, 1.4}, N: Vec3{0, 0, -1}}, // plan cut
}

// Cap normals must point toward the removed half-space (-N), i.e. the
// section's inner surfaces face outward toward the viewer.
func TestCapNormalsOutward(t *testing.T) {
	solids := buildModel()
	for _, pl := range testPlanes {
		sec := Section(solids, pl)
		if len(sec.Caps) == 0 {
			t.Fatalf("plane %+v: no caps generated", pl)
		}
		for i, tri := range sec.Caps {
			n := tri.B.Sub(tri.A).Cross(tri.C.Sub(tri.A)).Norm()
			want := pl.N.Scale(-1)
			if n.Dot(want) < 0.999 {
				t.Errorf("plane %+v cap[%d]: normal %+v not facing removed side %+v", pl, i, n, want)
			}
		}
		// caps must lie on the cut plane
		for i, tri := range sec.Caps {
			for _, v := range []Vec3{tri.A, tri.B, tri.C} {
				if math.Abs(pl.dist(v)) > 1e-6 {
					t.Errorf("plane %+v cap[%d]: vertex off plane by %v", pl, i, pl.dist(v))
				}
			}
		}
	}
}

// Kept geometry (the only shadow caster) must lie entirely in the kept
// half-space, so cut-away parts can never cast shadows.
func TestRemovedGeometryFullyDropped(t *testing.T) {
	solids := buildModel()
	for _, pl := range testPlanes {
		sec := Section(solids, pl)
		for i, tri := range sec.Kept {
			for _, v := range []Vec3{tri.A, tri.B, tri.C} {
				if pl.dist(v) < -1e-6 {
					t.Errorf("plane %+v kept[%d]: vertex leaks into removed side (%v)", pl, i, pl.dist(v))
				}
			}
		}
		shadows := projectShadow(sec.Kept, shadowColor)
		if len(shadows) != len(sec.Kept) {
			t.Errorf("plane %+v: shadow tri count mismatch", pl)
		}
	}
}

// Doors and windows must survive as real openings: the front wall of the
// ground floor must not be a single solid box.
func TestOpeningsPreserved(t *testing.T) {
	solids := buildModel()
	// cast a ray through the front door (x=10.7, z=1.0) along +Y;
	// it must pass through the doorway without hitting wall solids
	hit := false
	for _, s := range solids {
		p := Vec3{10.7, 0.15, 1.0}
		if p.X > s.Min.X && p.X < s.Max.X && p.Y > s.Min.Y && p.Y < s.Max.Y && p.Z > s.Min.Z && p.Z < s.Max.Z {
			hit = true
		}
	}
	if hit {
		t.Error("door opening is blocked by a solid")
	}
	// and through a window (x=2.25, z=1.6, front wall)
	for _, s := range solids {
		p := Vec3{2.25, 0.15, 1.6}
		if p.X > s.Min.X && p.X < s.Max.X && p.Y > s.Min.Y && p.Y < s.Max.Y && p.Z > s.Min.Z && p.Z < s.Max.Z {
			t.Error("window opening is blocked by a solid")
		}
	}
}
