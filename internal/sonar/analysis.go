package sonar

import (
	"math"
	"sort"
)

// Stats summarises filtering decisions so plots can state what is shown.
type Stats struct {
	Input        int
	Invalid      int
	RangeReject  int
	HullRejected int
	Kept         int
	WeakEchoes   int
}

// BuildPoints reconstructs and scores a full ping set. Rejected points remain
// in the slice with Rejected=true so they can be audited instead of silently
// becoming visual interpolation.
func BuildPoints(samples []Sample, cfg Config) ([]Point, []Pose, Stats) {
	stats := Stats{Input: len(samples)}
	points := make([]Point, 0, len(samples))
	poses := make([]Pose, 0, len(samples))
	for _, sample := range samples {
		p, ok := Reconstruct(sample, cfg)
		if !ok {
			if finite(sample.Range) && (sample.Range < cfg.MinRange || sample.Range > cfg.MaxRange) {
				stats.RangeReject++
			} else {
				stats.Invalid++
			}
			continue
		}
		points = append(points, p)
		poses = append(poses, sample.Pose)
	}
	if len(points) == 0 {
		return points, nil, stats
	}

	echo := robustEcho(points)
	track, sensorIndex := uniqueTrack(poses)
	for i := range points {
		points[i].Echo = echo[i]
		points[i].SensorIndex = sensorIndex[i]
		points[i].Alpha = 1
	}
	normals, neighbours, planarity := localGeometry(points, 0.9)
	distances := trackDistances(points, track, cfg.HullRadius)
	for i := range points {
		p := &points[i]
		p.Neighbours = neighbours[i]
		p.Normal = normals[i]
		p.Planarity = planarity[i]
		p.Structure = classifyStructure(normals[i], planarity[i], neighbours[i])
		p.Confidence = confidence(p.Echo, neighbours[i], planarity[i])
		p.Alpha = 0.10 + 0.90*math.Pow(p.Confidence, 1.45)
		if p.Echo < 0.18 {
			p.Alpha *= 0.82
			stats.WeakEchoes++
		}
		// Near the vehicle, incoherent fragments are hull/track clutter. Keep
		// coherent high-confidence surfaces even inside the corridor.
		if maskHullPoint(*p, distances[i], cfg) {
			p.Rejected = true
			stats.HullRejected++
			continue
		}
		stats.Kept++
	}
	return points, track, stats
}

func maskHullPoint(p Point, trackDistance float64, cfg Config) bool {
	if trackDistance > cfg.HullRadius {
		return false
	}
	return p.Confidence < cfg.HullConfidence ||
		p.Structure == StructureRough ||
		p.Planarity < cfg.HullPlanarity ||
		p.Neighbours < 6
}

func robustEcho(points []Point) []float64 {
	values := make([]float64, len(points))
	for i, p := range points {
		values[i] = p.Intensity
	}
	sort.Float64s(values)
	lo := quantile(values, 0.02)
	hi := quantile(values, 0.98)
	out := make([]float64, len(points))
	if hi-lo < 1e-9 {
		for i := range out {
			out[i] = 0.55
		}
		return out
	}
	for i, p := range points {
		t := clamp01((p.Intensity - lo) / (hi - lo))
		out[i] = math.Pow(t, 0.82)
	}
	return out
}

func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	return lerp(sorted[lo], sorted[hi], pos-float64(lo))
}

func uniqueTrack(poses []Pose) ([]Pose, []int) {
	var track []Pose
	index := make([]int, len(poses))
	const mergeDistance = 1e-5
	lastSensor := -1
	for i, pose := range poses {
		if len(track) == 0 || math.Hypot(pose.X-track[len(track)-1].X, pose.Y-track[len(track)-1].Y) > mergeDistance ||
			math.Abs(pose.Z-track[len(track)-1].Z) > mergeDistance {
			track = append(track, pose)
		}
		lastSensor = len(track) - 1
		index[i] = lastSensor
	}
	return track, index
}

func trackDistances(points []Point, track []Pose, radius float64) []float64 {
	out := make([]float64, len(points))
	for i := range out {
		out[i] = math.Inf(1)
	}
	if len(track) == 0 || radius <= 0 {
		return out
	}
	cell := radius
	bins := make(map[[2]int][]Pose, len(track))
	for _, p := range track {
		key := [2]int{int(math.Floor(p.X / cell)), int(math.Floor(p.Y / cell))}
		bins[key] = append(bins[key], p)
	}
	for i, p := range points {
		cx := int(math.Floor(p.X / cell))
		cy := int(math.Floor(p.Y / cell))
		best := math.Inf(1)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for _, q := range bins[[2]int{cx + dx, cy + dy}] {
					d := math.Hypot(p.X-q.X, p.Y-q.Y)
					if d < best {
						best = d
					}
				}
			}
		}
		out[i] = best
	}
	return out
}

func confidence(echo float64, neighbours int, planarity float64) float64 {
	support := math.Min(1, float64(neighbours)/6)
	quality := math.Min(1, planarity*1.35)
	v := 0.48*echo + 0.34*support + 0.18*quality
	if neighbours < 2 {
		v *= 0.55
	}
	return clamp01(v)
}

func classifyStructure(normal [3]float64, planarity float64, neighbours int) Structure {
	if neighbours < 4 || planarity < 0.16 {
		return StructureRough
	}
	nz := math.Abs(normal[2])
	switch {
	case nz >= 0.72:
		return StructureHorizontal
	case nz <= 0.40:
		return StructureVertical
	default:
		return StructureSloped
	}
}
