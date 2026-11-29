package toolpath

import (
	"math"
	"time"
)

// Build creates the deterministic five-axis machining scene used by the viewer.
func Build() Simulation {
	started := time.Now()
	fixtures := fixtureSet()
	points := rawPath()
	protectFixtures(points, fixtures)
	analyzePath(points, fixtures)
	gouges := collectGouges(points)
	turns := collectSharpTurns(points)
	grid := buildSurface(points)

	stats := Stats{
		PathLength:       points[len(points)-1].Distance,
		PassCount:        passCount,
		SharpTurnCount:   len(turns),
		GougeCount:       len(gouges),
		MinClearance:     sampledMinClearance(points, fixtures),
		FixtureCollision: false,
	}
	for i := 1; i < len(points); i++ {
		length := points[i].Distance - points[i-1].Distance
		if points[i].Rapid || points[i-1].Rapid {
			stats.RapidLength += length
		} else {
			stats.CuttingLength += length
		}
	}
	for _, point := range points {
		tilt := math.Acos(math.Min(1, point.Az)) * 180 / math.Pi
		if tilt > stats.MaxAxisTilt {
			stats.MaxAxisTilt = tilt
		}
	}
	for _, gouge := range gouges {
		stats.MaxGouge = math.Max(stats.MaxGouge, gouge.Depth)
	}
	if stats.MinClearance < 0 {
		stats.FixtureCollision = true
	}
	stats.Status = "REVIEW"
	if stats.FixtureCollision {
		stats.Status = "BLOCKED"
	}

	return Simulation{
		Title:       "五轴刀路 · 干涉预检",
		Operation:   "曲面精加工 / 等距步进",
		GeneratedAt: started.UTC().Format(time.RFC3339),
		Workpiece: Bounds{
			Min: Vec3{-workHalfX, -workHalfY, workBottom},
			Max: Vec3{workHalfX, workHalfY, 30.4},
		},
		Table: Bounds{
			Min: Vec3{-132, -74, -7},
			Max: Vec3{132, 74, 0},
		},
		Fixtures: fixtures,
		Tool: Tool{
			Radius:      toolRadius,
			Diameter:    toolRadius * 2,
			RibbonWidth: toolRadius * 2.15,
			Clearance:   toolClear,
			Flutes:      4,
		},
		Path:       points,
		SharpTurns: turns,
		Gouges:     gouges,
		Surface:    grid,
		Stats:      stats,
		Palette: Palette{
			Forward: "#32e0c4",
			Reverse: "#ffad5c",
			Rapid:   "#92a4b3",
			Axis:    "#f4d18a",
			Gouge:   "#ff4d6d",
			Fixture: "#bd8d62",
		},
	}
}

func sampledMinClearance(points []Point, fixtures []Fixture) float64 {
	minimum := math.Inf(1)
	const divisions = 6
	for i := 1; i < len(points); i++ {
		for step := 0; step <= divisions; step++ {
			t := float64(step) / divisions
			sample := Point{
				X: points[i-1].X + (points[i].X-points[i-1].X)*t,
				Y: points[i-1].Y + (points[i].Y-points[i-1].Y)*t,
				Z: points[i-1].Z + (points[i].Z-points[i-1].Z)*t,
			}
			minimum = math.Min(minimum, distanceToFixtures(sample, fixtures))
		}
	}
	return minimum
}
