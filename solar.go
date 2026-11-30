package main

import (
	"math"
	"time"
)

const (
	siteName   = "SHANGHAI"
	siteLat    = 31.23
	siteLon    = 121.47
	siteUTC    = 8.0
	studyYear  = 2026
	studyMonth = time.November
	studyDay   = 30
	sunriseMin = 6*60 + 34
	sunsetMin  = 16*60 + 52
)

var momentMinutes = [6]int{
	6*60 + 56,
	8*60 + 41,
	10*60 + 44,
	12*60 + 48,
	14*60 + 52,
	16*60 + 30,
}

type SunPosition struct {
	Altitude float64
	Azimuth  float64
	Dir      Vec3
}

func dayOfYear(y int, m time.Month, d int) int {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).YearDay()
}

// solarPosition uses the NOAA fractional-year approximation. Azimuth is
// measured clockwise from north; altitude includes no atmospheric refraction.
func solarPosition(minuteOfDay float64) SunPosition {
	n := dayOfYear(studyYear, studyMonth, studyDay)
	gamma := 2 * math.Pi / 365 * (float64(n-1) + (minuteOfDay/60-12)/24)

	eqTime := 229.18 * (0.000075 +
		0.001868*math.Cos(gamma) -
		0.032077*math.Sin(gamma) -
		0.014615*math.Cos(2*gamma) -
		0.040849*math.Sin(2*gamma))
	decl := 0.006918 -
		0.399912*math.Cos(gamma) +
		0.070257*math.Sin(gamma) -
		0.006758*math.Cos(2*gamma) +
		0.000907*math.Sin(2*gamma) -
		0.002697*math.Cos(3*gamma) +
		0.00148*math.Sin(3*gamma)

	trueSolar := minuteOfDay + eqTime + 4*siteLon - 60*siteUTC
	hourAngle := (trueSolar/4 - 180) * radiansPerDegree
	lat := siteLat * radiansPerDegree
	cosZenith := math.Sin(lat)*math.Sin(decl) +
		math.Cos(lat)*math.Cos(decl)*math.Cos(hourAngle)
	altitude := math.Asin(cosZenith)

	cosAz := (math.Sin(decl) - math.Sin(altitude)*math.Sin(lat)) /
		(math.Cos(altitude) * math.Cos(lat))
	azimuth := math.Acos(clampFloat(cosAz, -1, 1))
	if hourAngle > 0 {
		azimuth = 2*math.Pi - azimuth
	}

	altDeg := altitude / radiansPerDegree
	azDeg := azimuth / radiansPerDegree
	return SunPosition{
		Altitude: altDeg,
		Azimuth:  azDeg,
		Dir:      sunDirection(altDeg, azDeg),
	}
}

func sunDirection(altDeg, azDeg float64) Vec3 {
	alt := altDeg * radiansPerDegree
	az := azDeg * radiansPerDegree
	return V(
		math.Cos(alt)*math.Sin(az),
		math.Sin(alt),
		-math.Cos(alt)*math.Cos(az),
	).Unit()
}

func shadowLengthRatio(altDeg float64) float64 {
	// A small elevation floor keeps the ratio finite but continuous as the
	// solar disk crosses the horizon; it no longer switches to a sentinel.
	const minElevation = 0.0005
	elevation := math.Max(altDeg, minElevation)
	return 1 / math.Tan(elevation*radiansPerDegree)
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
