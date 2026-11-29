package sonar

import "math"

// Config controls reconstruction and display confidence.
type Config struct {
	MinRange       float64
	MaxRange       float64
	HullRadius     float64
	HullConfidence float64
	HullPlanarity  float64
}

func DefaultConfig() Config {
	return Config{
		MinRange:       0.25,
		MaxRange:       250,
		HullRadius:     1.25,
		HullConfidence: 0.55,
		HullPlanarity:  0.72,
	}
}

// Reconstruct converts one slant-range sample to world coordinates using a
// right-handed sensor frame: +x forward, +y port, +z up.
func Reconstruct(s Sample, cfg Config) (Point, bool) {
	if !finite(s.Range) || !finite(s.Azimuth) || !finite(s.Elevation) ||
		!finite(s.Intensity) || !finite(s.Pose.X) || !finite(s.Pose.Y) ||
		!finite(s.Pose.Z) || !finite(s.Pose.Heading) {
		return Point{}, false
	}
	if s.Range < cfg.MinRange || s.Range > cfg.MaxRange {
		return Point{}, false
	}
	ce := math.Cos(s.Elevation)
	lx := s.Range * ce * math.Cos(s.Azimuth)
	ly := s.Range * ce * math.Sin(s.Azimuth)
	lz := s.Range * math.Sin(s.Elevation)
	ch, sh := math.Cos(s.Pose.Heading), math.Sin(s.Pose.Heading)
	return Point{
		X:         s.Pose.X + ch*lx - sh*ly,
		Y:         s.Pose.Y + sh*lx + ch*ly,
		Z:         s.Pose.Z + lz,
		Intensity: s.Intensity,
		Range:     s.Range,
	}, true
}

// Project converts a world point to local sonar coordinates. It is used by
// tests and by callers that need to validate a reconstructed point.
func Project(p Point, pose Pose) (slant, azimuth, elevation float64) {
	dx, dy, dz := p.X-pose.X, p.Y-pose.Y, p.Z-pose.Z
	ch, sh := math.Cos(pose.Heading), math.Sin(pose.Heading)
	lx := ch*dx + sh*dy
	ly := -sh*dx + ch*dy
	slant = math.Sqrt(lx*lx + ly*ly + dz*dz)
	if slant == 0 {
		return 0, 0, 0
	}
	azimuth = math.Atan2(ly, lx)
	elevation = math.Asin(math.Max(-1, math.Min(1, dz/slant)))
	return slant, azimuth, elevation
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
