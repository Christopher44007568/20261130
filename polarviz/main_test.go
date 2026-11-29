package main

import (
	"math"
	"testing"
)

// Routes crossing the antimeridian must never produce a segment that
// jumps more than 180 degrees of longitude in equirectangular space
// (longitude used unwrapped, exactly as the global view renders it).
func TestAntimeridianNoStreak(t *testing.T) {
	for _, r := range Routes {
		gc := GreatCircle(r.A, r.B, 1)
		for _, run := range SplitAntimeridian(gc) {
			for i := 1; i < len(run); i++ {
				if d := math.Abs(run[i].Lon - run[i-1].Lon); d > 180 {
					t.Fatalf("%s->%s: x jump %.1f deg across map",
						r.From, r.To, d)
				}
			}
		}
	}
}

// Every meridian must converge to the exact pole point (map centre)
// under both polar stereographic projections.
func TestPoleConvergence(t *testing.T) {
	for _, north := range []bool{true, false} {
		proj := PolarStereo{North: north, LatEdge: 15}
		poleLat := 90.0
		if !north {
			poleLat = -90
		}
		for lon := -180.0; lon < 180; lon += 15 {
			xy, ok := proj.Forward(GeoPt{Lon: lon, Lat: poleLat})
			if !ok {
				t.Fatalf("north=%v lon=%v: pole rejected", north, lon)
			}
			if r := math.Hypot(xy.X, xy.Y); r > 1e-9 {
				t.Fatalf("north=%v lon=%v: pole radius %v", north, lon, r)
			}
		}
	}
}

// Boundary fallback: clipped runs must stay inside the boundary circle,
// and points beyond the boundary parallel must be rejected.
func TestBoundaryFallback(t *testing.T) {
	proj := PolarStereo{North: true, LatEdge: 15}
	R := proj.EdgeRadius()
	if _, ok := proj.Forward(GeoPt{Lon: 0, Lat: 0}); ok {
		t.Fatal("equator should be outside a lat>=15 view")
	}
	meridians, _ := Graticule(30, 15, 1)
	for _, m := range meridians {
		for _, run := range ClipPolyline(proj, m) {
			for _, xy := range run {
				if r := math.Hypot(xy.X, xy.Y); r > R+1e-6 {
					t.Fatalf("run escapes boundary: r=%v R=%v", r, R)
				}
			}
		}
	}
}

// A great-circle route crossing the antimeridian must actually be split
// into more than one run for the equirectangular view.
func TestRouteSplitHappens(t *testing.T) {
	gc := GreatCircle(Routes[0].A, Routes[0].B, 1) // Tokyo -> Los Angeles
	if n := len(SplitAntimeridian(gc)); n < 2 {
		t.Fatalf("expected split across antimeridian, got %d run(s)", n)
	}
}
