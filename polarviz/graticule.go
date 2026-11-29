package main

// Graticule builds the lon/lat grid as geographic polylines. Meridians
// run all the way to the exact pole so that, under a polar azimuthal
// projection, they converge to a single point (the map centre) instead of
// tearing or stopping short.
func Graticule(lonStep, latStep, sampleDeg float64) (meridians, parallels [][]GeoPt) {
	for lon := -180.0; lon <= 180.0+1e-9; lon += lonStep {
		var m []GeoPt
		for lat := -90.0; lat <= 90.0+1e-9; lat += sampleDeg {
			l := lat
			if l > 90 {
				l = 90
			}
			m = append(m, GeoPt{Lon: lon, Lat: l})
		}
		meridians = append(meridians, m)
	}
	for lat := -90 + latStep; lat <= 90-latStep+1e-9; lat += latStep {
		var p []GeoPt
		for lon := -180.0; lon <= 180.0+1e-9; lon += sampleDeg {
			p = append(p, GeoPt{Lon: lon, Lat: lat})
		}
		parallels = append(parallels, p)
	}
	return meridians, parallels
}
