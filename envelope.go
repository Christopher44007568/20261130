package main

import (
	"math"
	"sort"
)

type Envelope struct {
	Hull            []Point `json:"hull"`
	RawHull         []Point `json:"rawHull"`
	SampleCount     int     `json:"sampleCount"`
	SafeSampleCount int     `json:"safeSampleCount"`
	Area            float64 `json:"area"`
	RawArea         float64 `json:"rawArea"`
	MaxReach        float64 `json:"maxReach"`
	SafePoints      []Point `json:"-"`
}

func BuildEnvelope(scene Scene, sampleCount int) Envelope {
	if sampleCount < 100 {
		sampleCount = 100
	}
	raw := make([]Point, 0, sampleCount)
	safe := make([]Point, 0, sampleCount/2)
	index := 1
	for len(raw) < sampleCount {
		u := halton(index, 2)
		v := halton(index, 3)
		w := halton(index, 5)
		index++
		pose := []float64{
			lerp(scene.PoseLimits[0][0], scene.PoseLimits[0][1], u),
			lerp(scene.PoseLimits[1][0], scene.PoseLimits[1][1], v),
			lerp(scene.PoseLimits[2][0], scene.PoseLimits[2][1], w),
		}
		joints := ForwardKinematics(scene.Base, scene.LinkLengths, pose)
		end := joints[len(joints)-1]
		raw = append(raw, end)
		if ok, _ := scene.PoseClearance(pose); ok {
			safe = append(safe, end)
		}
	}
	rawHull := convexHull(raw)
	safeHull := convexHull(safe)
	return Envelope{
		Hull:            safeHull,
		RawHull:         rawHull,
		SampleCount:     len(raw),
		SafeSampleCount: len(safe),
		Area:            polygonArea(safeHull),
		RawArea:         polygonArea(rawHull),
		MaxReach:        scene.MaxReach(),
		SafePoints:      safe,
	}
}

func halton(index, base int) float64 {
	f := 1.0
	result := 0.0
	i := index
	for i > 0 {
		f /= float64(base)
		result += f * float64(i%base)
		i /= base
	}
	return result
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func convexHull(points []Point) []Point {
	if len(points) < 3 {
		return append([]Point(nil), points...)
	}
	pts := append([]Point(nil), points...)
	sort.Slice(pts, func(i, j int) bool {
		if math.Abs(pts[i].X-pts[j].X) > eps {
			return pts[i].X < pts[j].X
		}
		return pts[i].Y < pts[j].Y
	})
	lower := make([]Point, 0, len(pts))
	for _, p := range pts {
		for len(lower) >= 2 && lower[len(lower)-1].Sub(lower[len(lower)-2]).Cross(p.Sub(lower[len(lower)-1])) <= eps {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}
	upper := make([]Point, 0, len(pts))
	for i := len(pts) - 1; i >= 0; i-- {
		p := pts[i]
		for len(upper) >= 2 && upper[len(upper)-1].Sub(upper[len(upper)-2]).Cross(p.Sub(upper[len(upper)-1])) <= eps {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}
	return append(lower[:len(lower)-1], upper[:len(upper)-1]...)
}

func polygonArea(poly []Point) float64 {
	area := 0.0
	for i := range poly {
		j := (i + 1) % len(poly)
		area += poly[i].Cross(poly[j])
	}
	return math.Abs(area) / 2
}

func pointInPolygon(p Point, poly []Point) bool {
	if len(poly) < 3 {
		return false
	}
	sign := 0
	for i := range poly {
		a := poly[i]
		b := poly[(i+1)%len(poly)]
		cross := b.Sub(a).Cross(p.Sub(a))
		if math.Abs(cross) < eps {
			continue
		}
		current := 1
		if cross < 0 {
			current = -1
		}
		if sign == 0 {
			sign = current
		} else if sign != current {
			return false
		}
	}
	return true
}

func polygonDistance(p Point, poly []Point) float64 {
	if len(poly) < 3 {
		return math.Inf(1)
	}
	if pointInPolygon(p, poly) {
		return 0
	}
	best := math.Inf(1)
	for i := range poly {
		best = math.Min(best, pointSegmentDistance(p, poly[i], poly[(i+1)%len(poly)]))
	}
	return best
}
