package verify

import (
	"math"

	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

type ScaleSample struct {
	Name       string  `json:"name"`
	Longitude  float64 `json:"longitude"`
	Latitude   float64 `json:"latitude"`
	ElevationM float64 `json:"elevationM"`
	SlopeDeg   float64 `json:"slopeDeg"`
	Corrected  float64 `json:"correctedScale"`
	FlatPlane  float64 `json:"flatPlaneScale"`
}

type ScaleSummary struct {
	Samples               []ScaleSample `json:"samples"`
	CorrectedPeakValley   float64       `json:"correctedPeakValleyRatio"`
	FlatPlanePeakValley   float64       `json:"flatPlanePeakValleyRatio"`
	CorrectedMaxDeviation float64       `json:"correctedMaxDeviation"`
	FlatPlaneMaxDeviation float64       `json:"flatPlaneMaxDeviation"`
}

type Metrics struct {
	Scale                 ScaleSummary `json:"scale"`
	PartitionVertexCounts [3]int       `json:"partitionVertexCounts"`
	SatelliteOpaquePixels int          `json:"satelliteOpaquePixels"`
	CoastLeakPixels       int          `json:"coastLeakPixels"`
}

func Analyze(ter *terrain.Terrain, tex *satellite.Texture) Metrics {
	peak, valley, wall := pickSamples(ter)
	names := []string{"summit", "valley-floor", "canyon-wall"}
	points := []terrain.Vertex{peak, valley, wall}
	var out Metrics
	for i, p := range points {
		correct := correctedScale(p)
		flat := flatPlaneScale(p)
		out.Scale.Samples = append(out.Scale.Samples, ScaleSample{
			Name:       names[i],
			Longitude:  p.Lon,
			Latitude:   p.Lat,
			ElevationM: p.Height,
			SlopeDeg:   p.Slope * 180 / math.Pi,
			Corrected:  correct,
			FlatPlane:  flat,
		})
	}
	pvCorrected := out.Scale.Samples[0].Corrected / out.Scale.Samples[1].Corrected
	pvFlat := out.Scale.Samples[0].FlatPlane / out.Scale.Samples[1].FlatPlane
	out.Scale.CorrectedPeakValley = pvCorrected
	out.Scale.FlatPlanePeakValley = pvFlat
	for _, v := range ter.Verts {
		if v.Land < 0.95 {
			continue
		}
		c := math.Abs(correctedScale(v) - 1)
		f := math.Abs(flatPlaneScale(v) - 1)
		if c > out.Scale.CorrectedMaxDeviation {
			out.Scale.CorrectedMaxDeviation = c
		}
		if f > out.Scale.FlatPlaneMaxDeviation {
			out.Scale.FlatPlaneMaxDeviation = f
		}
		switch {
		case v.Slope > 0.72:
			out.PartitionVertexCounts[2]++
		case v.Slope > 0.36:
			out.PartitionVertexCounts[1]++
		default:
			out.PartitionVertexCounts[0]++
		}
	}
	out.SatelliteOpaquePixels, out.CoastLeakPixels = coastAudit(tex)
	return out
}

func pickSamples(ter *terrain.Terrain) (peak, valley, wall terrain.Vertex) {
	peak.Height = -1e9
	valley.Height = 1e9
	wall.Slope = -1
	for _, v := range ter.Verts {
		if v.Land < 0.98 {
			continue
		}
		if v.Height > peak.Height {
			peak = v
		}
		nx, nz := terrain.Normalized(v.X, v.Z)
		nearCanyon := math.Abs(nx-terrain.CanyonCenter(nz)) < 0.038 && math.Abs(nz) < 0.30
		if nearCanyon && v.Height < valley.Height {
			valley = v
		}
		if nearCanyon && v.Slope > wall.Slope && v.Height < peak.Height*0.92 {
			wall = v
		}
	}
	return
}

func correctedScale(v terrain.Vertex) float64 {
	secX := math.Hypot(1, v.GradientEast*terrain.VerticalExp)
	secZ := math.Hypot(1, v.GradientNorth*terrain.VerticalExp)
	du := 0.06 + 0.94*secX
	dv := 0.06 + 0.94*secZ
	return secX * secZ / (du * dv)
}

func flatPlaneScale(v terrain.Vertex) float64 {
	return math.Hypot(1, v.GradientEast*terrain.VerticalExp) *
		math.Hypot(1, v.GradientNorth*terrain.VerticalExp)
}

func coastAudit(tex *satellite.Texture) (opaque, leaks int) {
	img := tex.Levels[0]
	b := img.Bounds()
	for y := 0; y < b.Dy(); y++ {
		lat := terrain.LatMax - (float64(y)+0.5)/float64(b.Dy())*(terrain.LatMax-terrain.LatMin)
		for x := 0; x < b.Dx(); x++ {
			if img.RGBAAt(x, y).A == 0 {
				continue
			}
			opaque++
			lon := terrain.LonMin + (float64(x)+0.5)/float64(b.Dx())*(terrain.LonMax-terrain.LonMin)
			wx, wz := terrain.WorldFromGeo(lon, lat)
			if terrain.LandnessAt(wx, wz) < 0.5 {
				leaks++
			}
		}
	}
	return
}
