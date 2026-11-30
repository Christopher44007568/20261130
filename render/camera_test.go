package render

import (
	"math"
	"testing"

	"ensglobe/geo"
)

func TestCameraProjectsCenterToOrigin(t *testing.T) {
	center := geo.LatLon{Lat: 25, Lon: 100}
	cam := NewCamera(center, 100, Point{X: 200, Y: 300})
	p := cam.Project(cam.ToCamera(center.Vec()))
	if math.Abs(p.X-200) > 1e-9 || math.Abs(p.Y-300) > 1e-9 {
		t.Fatalf("center projects to %v, want origin", p)
	}
}

func TestCameraFrontAndBack(t *testing.T) {
	center := geo.LatLon{Lat: 0, Lon: 0}
	cam := NewCamera(center, 100, Point{X: 0, Y: 0})
	if !cam.Visible(geo.LatLon{Lat: 0, Lon: 90}) {
		t.Fatal("point on the limb should be visible")
	}
	if cam.Visible(geo.LatLon{Lat: 0, Lon: 180}) {
		t.Fatal("antipodal point must be hidden")
	}
}

func TestClipSegmentCullsFullyHidden(t *testing.T) {
	front := geo.Vec3{X: 0, Y: 0, Z: 0.5}
	back := geo.Vec3{X: 0, Y: 0, Z: -0.5}
	if _, _, ok := ClipSegment(back, geo.Vec3{X: 0, Y: 0, Z: -0.2}); ok {
		t.Fatal("segment fully behind limb should be culled")
	}
	a, b, ok := ClipSegment(front, back)
	if !ok {
		t.Fatal("front-to-back segment should survive clipping")
	}
	if a.Z < 0 || math.Abs(b.Z) > 1e-9 {
		t.Fatalf("clipped segment crosses limb: %v -> %v", a, b)
	}
}

func TestClipPolygonKeepsFrontHalf(t *testing.T) {
	poly := []geo.Vec3{
		{X: -1, Y: -1, Z: 1},
		{X: 1, Y: -1, Z: 1},
		{X: 1, Y: 1, Z: -1},
		{X: -1, Y: 1, Z: -1},
	}
	got := ClipPolygon(poly)
	if len(got) != 4 {
		t.Fatalf("expected quad clipped to 4 vertices, got %d", len(got))
	}
	for _, v := range got {
		if v.Z < -1e-9 {
			t.Fatalf("clipped polygon contains back vertex: %+v", v)
		}
	}
}

func TestProjectedPolylineSplitsAtLimb(t *testing.T) {
	center := geo.LatLon{Lat: 0, Lon: 0}
	cam := NewCamera(center, 100, Point{X: 0, Y: 0})
	path := cam.WorldPath([]geo.LatLon{
		{Lat: 0, Lon: -60},
		{Lat: 0, Lon: 60},
		{Lat: 0, Lon: 180},
	})
	runs := cam.ProjectedPolyline(path)
	if len(runs) == 0 {
		t.Fatal("expected visible runs through the front hemisphere")
	}
	for _, run := range runs {
		for _, p := range run {
			r := math.Hypot(p.X, p.Y)
			if r > 100+1e-6 {
				t.Fatalf("projected point %v escapes globe radius", p)
			}
		}
	}
}
