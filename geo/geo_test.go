package geo

import (
	"math"
	"testing"
)

func TestLatLonRoundTrip(t *testing.T) {
	cases := []LatLon{
		{Lat: 0, Lon: 0},
		{Lat: 45, Lon: 90},
		{Lat: -60, Lon: -135},
		{Lat: 12.345, Lon: -177.25},
	}
	for _, p := range cases {
		got := p.Vec().LatLon()
		if math.Abs(got.Lat-p.Lat) > 1e-9 || math.Abs(got.Lon-p.Lon) > 1e-9 {
			t.Fatalf("round trip mismatch: %+v -> %+v", p, got)
		}
	}
}

func TestSlerpEndpointsAndUnit(t *testing.T) {
	a := LatLon{Lat: 10, Lon: 0}.Vec()
	b := LatLon{Lat: 10, Lon: 40}.Vec()
	if got := Slerp(a, b, 0); math.Abs(got.Dot(a)-1) > 1e-12 {
		t.Fatalf("slerp t=0 should equal start, got %v", got)
	}
	if got := Slerp(a, b, 1); math.Abs(got.Dot(b)-1) > 1e-12 {
		t.Fatalf("slerp t=1 should equal end, got %v", got)
	}
	mid := Slerp(a, b, 0.5)
	if math.Abs(mid.Norm()-1) > 1e-12 {
		t.Fatalf("slerp midpoint not unit: %f", mid.Norm())
	}
	want := Angular(a, b) / 2
	if got := Angular(a, mid); math.Abs(got-want) > 1e-9 {
		t.Fatalf("slerp midpoint angle = %v, want %v", got, want)
	}
}

func TestTangentNormalOrthogonal(t *testing.T) {
	center := LatLon{Lat: 30, Lon: 120}.Vec()
	along := LatLon{Lat: 31, Lon: 121}.Vec()
	n := TangentNormal(center, along)
	if math.Abs(n.Dot(center)) > 1e-9 {
		t.Fatalf("tangent normal not on tangent plane: dot=%g", n.Dot(center))
	}
	if math.Abs(n.Norm()-1) > 1e-9 {
		t.Fatalf("tangent normal not unit: %f", n.Norm())
	}
}
