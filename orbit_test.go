package main

import (
	"math"
	"testing"
)

func TestKeplerRoundTrip(t *testing.T) {
	orb := NewOrbit()
	for _, nu := range []float64{0, 0.7, math.Pi / 2, math.Pi, 4.0, 3 * math.Pi / 2} {
		tm := orb.TimeOfTrueAnomaly(nu)
		p := orb.PosAt(tm)
		want := orb.PosFromTrue(nu)
		if d := p.Sub(want).Len(); d > 1e-9 {
			t.Fatalf("nu=%.3f: position mismatch %.2e", nu, d)
		}
	}
}

func TestOrbitRadiusRange(t *testing.T) {
	orb := NewOrbit()
	rp := orb.PosFromTrue(0).Len()
	ra := orb.PosFromTrue(math.Pi).Len()
	if math.Abs(rp-orb.A*(1-orb.E)) > 1e-12 || math.Abs(ra-orb.A*(1+orb.E)) > 1e-12 {
		t.Fatalf("apsis radii wrong: rp=%.6f ra=%.6f", rp, ra)
	}
}

func TestShadowFactor(t *testing.T) {
	sun := V(1, 0, 0)
	if s := shadowFactor(V(2, 0, 0), sun); s != 1 {
		t.Fatalf("sunlit point shadowed: %v", s)
	}
	if s := shadowFactor(V(-2, 0, 0), sun); s > 0.2 {
		t.Fatalf("umbra point not shadowed: %v", s)
	}
	if s := shadowFactor(V(-2, 2, 0), sun); s != 1 {
		t.Fatalf("point outside cylinder shadowed: %v", s)
	}
}

func TestOcclusionGeometry(t *testing.T) {
	cam := NewCamera(V(3, 0, 0), V(0, 0, 0), 50, 800, 600)
	if !cam.Occluded(V(-2, 0, 0)) {
		t.Fatal("far-side point should be occluded")
	}
	if cam.Occluded(V(2, 0, 0)) {
		t.Fatal("near-side point should be visible")
	}
	if cam.Occluded(V(0, 3, 0)) {
		t.Fatal("side point should be visible")
	}
}

func TestAltitudeInvariantUnderCameraRotation(t *testing.T) {
	orb := NewOrbit()
	for _, az := range []float64{0, 137, 289} {
		cam := NewCamera(sph(4, az, 15), V(0, 0, 0), 45, 800, 600)
		for k := 0; k < 50; k++ {
			p := orb.PosAt(float64(k) * orb.Period / 50)
			x, y, z, ok := cam.Project(p)
			if !ok {
				continue
			}
			back := cam.Unproject(x, y, z)
			if d := math.Abs(back.Len() - p.Len()); d > 1e-9 {
				t.Fatalf("az=%.0f k=%d: altitude drift %.2e", az, k, d)
			}
		}
	}
}
