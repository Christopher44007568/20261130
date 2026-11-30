package render

import (
	"math"
	"testing"

	"ensglobe/geo"
)

func TestRibbonCannotPenetrateBackHemisphere(t *testing.T) {
	cam := NewCamera(geo.LatLon{Lat: 0, Lon: 0}, 100, Point{X: 0, Y: 0})
	scene := Scene{Camera: cam}

	// Build a ribbon that walks from the front center across the limb to the
	// antipode, with a fixed angular width.
	var ribbon BandRibbon
	for k := 0; k <= 40; k++ {
		lon := -10.0 + float64(k)*4.75 // reaches ~180 degrees, fully behind
		center := geo.LatLon{Lat: 0, Lon: lon}.Vec()
		east := geo.Vec3{X: -math.Sin(geo.Rad(lon)), Y: math.Cos(geo.Rad(lon)), Z: 0}
		north := east.Cross(center).Normalized()
		r := geo.Rad(3)
		ribbon.Left = append(ribbon.Left, geo.Offset(center, north, r))
		ribbon.Right = append(ribbon.Right, geo.Offset(center, north, -r))
	}

	polys := scene.clipRibbon(ribbon)
	if len(polys) == 0 {
		t.Fatal("front portion of the crossing ribbon must still render")
	}
	for _, poly := range polys {
		for _, p := range poly {
			if radius := math.Hypot(p.X, p.Y); radius > 100+1e-6 {
				t.Fatalf("ribbon point %v escapes globe radius 100", p)
			}
		}
	}

	// A ribbon entirely on the back hemisphere must produce nothing.
	var back BandRibbon
	for k := 0; k < 10; k++ {
		v := geo.LatLon{Lat: 0, Lon: 170 + float64(k)}.Vec()
		back.Left = append(back.Left, v)
		back.Right = append(back.Right, v)
	}
	if got := scene.clipRibbon(back); got != nil {
		t.Fatalf("back-hemisphere ribbon leaked %d polygons", len(got))
	}
}
