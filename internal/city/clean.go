package city

import (
	"math"
	"sort"
)

type CleanConfig struct {
	MinHeight     float64
	MaxHeight     float64
	NeighborCount int
	LocalRatio    float64
	LocalMargin   float64
	RobustSigmas  float64
	Hysteresis    float64
	HighRatio     float64
	MediumRatio   float64
}

func DefaultCleanConfig() CleanConfig {
	return CleanConfig{
		MinHeight:     4,
		MaxHeight:     120,
		NeighborCount: 8,
		LocalRatio:    3.1,
		LocalMargin:   24,
		RobustSigmas:  6.5,
		Hysteresis:    0.06,
		HighRatio:     0.48,
		MediumRatio:   0.82,
	}
}

func (c CleanConfig) withDefaults() CleanConfig {
	d := DefaultCleanConfig()
	if c.MinHeight <= 0 {
		c.MinHeight = d.MinHeight
	}
	if c.MaxHeight <= c.MinHeight {
		c.MaxHeight = d.MaxHeight
	}
	if c.NeighborCount <= 0 {
		c.NeighborCount = d.NeighborCount
	}
	if c.LocalRatio <= 0 {
		c.LocalRatio = d.LocalRatio
	}
	if c.LocalMargin <= 0 {
		c.LocalMargin = d.LocalMargin
	}
	if c.RobustSigmas <= 0 {
		c.RobustSigmas = d.RobustSigmas
	}
	if c.Hysteresis < 0 || c.Hysteresis >= 0.5 {
		c.Hysteresis = d.Hysteresis
	}
	if c.HighRatio <= 0 || c.HighRatio >= 1 {
		c.HighRatio = d.HighRatio
	}
	if c.MediumRatio <= c.HighRatio || c.MediumRatio >= 1 {
		c.MediumRatio = d.MediumRatio
	}
	return c
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func polygonCenter(points []Vec2) Vec2 {
	if len(points) == 0 {
		return Vec2{}
	}
	var x, z float64
	for _, p := range points {
		x += p.X
		z += p.Z
	}
	n := float64(len(points))
	return Vec2{X: x / n, Z: z / n}
}

func polygonArea(points []Vec2) float64 {
	if len(points) < 3 {
		return 0
	}
	var twice float64
	for i, p := range points {
		q := points[(i+1)%len(points)]
		twice += p.X*q.Z - q.X*p.Z
	}
	return math.Abs(twice) / 2
}

type neighborValue struct {
	distance float64
	height   float64
}

type outlierContext struct {
	median float64
	sigma  float64
	cap    float64
}

func buildContext(raw []RawBuilding, cfg CleanConfig) outlierContext {
	values := make([]float64, 0, len(raw))
	for _, b := range raw {
		if finite(b.RawHeight) && b.RawHeight > 0 {
			values = append(values, b.RawHeight)
		}
	}
	if len(values) == 0 {
		return outlierContext{
			median: cfg.MinHeight,
			sigma:  1,
			cap:    cfg.MaxHeight,
		}
	}

	med := median(values)
	deviations := make([]float64, 0, len(values))
	for _, v := range values {
		deviations = append(deviations, math.Abs(v-med))
	}
	sigma := 1.4826 * median(deviations)
	if sigma < 1 {
		sigma = 1
	}
	cap := med + cfg.RobustSigmas*sigma
	cap = math.Max(cap, med*1.9)
	cap = math.Min(cap, cfg.MaxHeight)
	if cap < cfg.MinHeight {
		cap = cfg.MinHeight
	}
	return outlierContext{median: med, sigma: sigma, cap: cap}
}

func localMedian(raw []RawBuilding, index int, count int) (float64, float64) {
	center := polygonCenter(raw[index].Footprint)
	neighbors := make([]neighborValue, 0, len(raw)-1)
	for i, b := range raw {
		if i == index {
			continue
		}
		h := b.RawHeight
		if !finite(h) || h <= 0 {
			continue
		}
		c := polygonCenter(b.Footprint)
		dx, dz := c.X-center.X, c.Z-center.Z
		neighbors = append(neighbors, neighborValue{
			distance: math.Hypot(dx, dz),
			height:   h,
		})
	}
	if len(neighbors) == 0 {
		return 0, 0
	}
	sort.Slice(neighbors, func(i, j int) bool {
		return neighbors[i].distance < neighbors[j].distance
	})
	if count > len(neighbors) {
		count = len(neighbors)
	}
	values := make([]float64, count)
	for i := 0; i < count; i++ {
		values[i] = neighbors[i].height
	}
	return median(values), neighbors[0].distance
}

// CleanBuildings is the data trust boundary for extruded footprints. Invalid
// heights fall back to a local median and extreme values are winsorised. A
// flagged building is always retained so it can be inspected in the scene.
func CleanBuildings(raw []RawBuilding, cfg CleanConfig) ([]Building, Stats) {
	cfg = cfg.withDefaults()
	ctx := buildContext(raw, cfg)
	clean := make([]Building, 0, len(raw))
	stats := Stats{
		Buildings: len(raw),
		Median:    round1(ctx.median),
		Limit:     round1(ctx.cap),
	}

	for i, b := range raw {
		footprint := CopyFootprint(b.Footprint)
		center := polygonCenter(footprint)
		area := polygonArea(footprint)
		rawHeight := b.RawHeight
		target := rawHeight
		flags := make([]string, 0, 2)
		var anomaly *Anomaly

		localMed, _ := localMedian(raw, i, cfg.NeighborCount)
		if localMed <= 0 {
			localMed = ctx.median
		}
		localLimit := localMed*cfg.LocalRatio + cfg.LocalMargin
		localLimit = math.Min(localLimit, ctx.cap)
		if localLimit < cfg.MinHeight {
			localLimit = cfg.MinHeight
		}

		switch {
		case !finite(rawHeight) || rawHeight <= 0:
			target = localMed
			flags = append(flags, "fallback")
			stats.Fallback++
			anomaly = &Anomaly{
				Kind:      "missing",
				Reason:    "non-finite or non-positive height replaced with local median",
				RawHeight: rawHeight,
				Severity:  1,
			}
		case rawHeight > cfg.MaxHeight || rawHeight > localLimit ||
			(rawHeight-ctx.median)/ctx.sigma > cfg.RobustSigmas:
			target = math.Min(rawHeight, localLimit)
			flags = append(flags, "clamped")
			stats.Clamped++
			severity := 1 + math.Min(8, (rawHeight-math.Max(localMed, ctx.median))/math.Max(ctx.sigma, 1))
			anomaly = &Anomaly{
				Kind:      "outlier",
				Reason:    "height exceeds the local robust limit",
				RawHeight: rawHeight,
				Severity:  round1(severity),
			}
		}

		target = math.Max(cfg.MinHeight, math.Min(cfg.MaxHeight, target))
		if target < rawHeight && anomaly == nil {
			flags = append(flags, "clamped")
			stats.Clamped++
			anomaly = &Anomaly{
				Kind:      "outlier",
				Reason:    "height capped at the city limit",
				RawHeight: rawHeight,
				Severity:  1,
			}
		}
		target = round1(target)
		if area == 0 {
			flags = append(flags, "degenerate")
		}

		clean = append(clean, Building{
			ID:        b.ID,
			BlockID:   b.BlockID,
			Footprint: footprint,
			Height:    target,
			RawHeight: rawHeight,
			Style:     b.Style,
			Flags:     flags,
			Anomaly:   anomaly,
			Center:    center,
			Area:      round1(area),
		})
	}

	for _, b := range raw {
		if finite(b.RawHeight) && b.RawHeight > stats.RawMax {
			stats.RawMax = b.RawHeight
		}
	}
	stats.RawMax = round1(stats.RawMax)
	for _, b := range clean {
		if b.Height > stats.CleanedMax {
			stats.CleanedMax = b.Height
		}
		if b.Anomaly != nil {
			stats.Anomalies++
		}
		if b.Area == 0 {
			stats.Dropped++
		}
	}
	return clean, stats
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
