package terrain

import "math"

func GeoFromWorld(x, z float64) (lon, lat float64) {
	return OriginLon + x/MetersPerDegLon, OriginLat + z/MetersPerDegLat
}

func WorldFromGeo(lon, lat float64) (x, z float64) {
	return (lon - OriginLon) * MetersPerDegLon, (lat - OriginLat) * MetersPerDegLat
}

func Normalized(x, z float64) (nx, nz float64) {
	return x / (WorldWidth / 2), z / (WorldDepth / 2)
}

func CoastRadius(angle float64) float64 {
	return 0.824 +
		0.034*math.Sin(3*angle+0.72) +
		0.024*math.Sin(5*angle-1.18) +
		0.013*math.Sin(9*angle+0.43) +
		0.009*math.Sin(13*angle-0.31)
}

func LandnessAt(x, z float64) float64 {
	nx, nz := Normalized(x, z)
	r := math.Hypot(nx, nz)
	d := CoastRadius(math.Atan2(nz, nx)) - r
	if d <= -0.008 {
		return 0
	}
	if d >= 0.008 {
		return 1
	}
	t := (d + 0.008) / 0.016
	return t * t * (3 - 2*t)
}

// ShoreDistance is positive on land and negative offshore, in metres. The
// local half-width is used because the island is expressed in normalized
// lon/lat coordinates while the renderer works in metres.
func ShoreDistance(x, z float64) float64 {
	nx, nz := Normalized(x, z)
	r := math.Hypot(nx, nz)
	d := CoastRadius(math.Atan2(nz, nx)) - r
	return d * (WorldWidth / 2)
}

func BaseUV(x, z float64) (u, v float64) {
	lon, lat := GeoFromWorld(x, z)
	u = (lon - LonMin) / (LonMax - LonMin)
	v = (LatMax - lat) / (LatMax - LatMin)
	return u, v
}
