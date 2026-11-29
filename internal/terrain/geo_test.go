package terrain

import (
	"math"
	"testing"
)

func TestGeoRoundTrip(t *testing.T) {
	points := [][2]float64{{0, 0}, {-7300, 4200}, {7400, -4900}, {1220, -31}}
	for _, p := range points {
		lon, lat := GeoFromWorld(p[0], p[1])
		x, z := WorldFromGeo(lon, lat)
		if math.Abs(x-p[0]) > 1e-6 || math.Abs(z-p[1]) > 1e-6 {
			t.Fatalf("round trip failed for %v: got (%f,%f)", p, x, z)
		}
	}
}

func TestBaseUVCorners(t *testing.T) {
	cases := []struct {
		x, z float64
		u, v float64
	}{
		{-WorldWidth / 2, WorldDepth / 2, 0, 0},
		{WorldWidth / 2, WorldDepth / 2, 1, 0},
		{-WorldWidth / 2, -WorldDepth / 2, 0, 1},
		{WorldWidth / 2, -WorldDepth / 2, 1, 1},
	}
	for _, tc := range cases {
		u, v := BaseUV(tc.x, tc.z)
		if math.Abs(u-tc.u) > 1e-12 || math.Abs(v-tc.v) > 1e-12 {
			t.Fatalf("BaseUV(%v,%v)=(%v,%v), want (%v,%v)", tc.x, tc.z, u, v, tc.u, tc.v)
		}
	}
}

func TestCoastMaskIsOneSided(t *testing.T) {
	for i := 0; i < 32; i++ {
		a := float64(i) / 32 * 2 * math.Pi
		r := CoastRadius(a)
		insideX := math.Cos(a) * r * 0.92 * WorldWidth / 2
		insideZ := math.Sin(a) * r * 0.92 * WorldDepth / 2
		outsideX := math.Cos(a) * (r + 0.025) * WorldWidth / 2
		outsideZ := math.Sin(a) * (r + 0.025) * WorldDepth / 2
		if LandnessAt(insideX, insideZ) != 1 {
			t.Fatalf("angle %v: land sample was not fully opaque", a)
		}
		if LandnessAt(outsideX, outsideZ) != 0 {
			t.Fatalf("angle %v: offshore sample retained texture coverage", a)
		}
	}
}

func TestSurfaceCorrectionIncreasesAlongSteepPath(t *testing.T) {
	ter := New()
	var steep Vertex
	for _, v := range ter.Verts {
		if v.Land > 0.98 && v.Slope > steep.Slope {
			steep = v
		}
	}
	gain := math.Abs(steep.SurfaceU-steep.X) + math.Abs(steep.SurfaceV-steep.Z)
	if gain < 100 {
		t.Fatalf("expected integrated surface coordinates to diverge on a steep wall, got %f m", gain)
	}
}
