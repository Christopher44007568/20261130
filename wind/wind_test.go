package wind

import (
	"testing"

	"ensglobe/geo"
)

func TestFieldFiniteAndBounded(t *testing.T) {
	f := New()
	_, max := Bounds()
	for lat := -80; lat <= 80; lat += 10 {
		for lon := -180; lon < 180; lon += 15 {
			v := f.Evaluate(geo.LatLon{Lat: float64(lat), Lon: float64(lon)})
			speed := v.Speed()
			if speed != speed || speed < 0 || speed > max+1 {
				t.Fatalf("invalid wind at (%d,%d): %+v speed=%f", lat, lon, v, speed)
			}
		}
	}
}
