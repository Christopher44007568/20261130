package sonar

import "math"

// Sample is one sonar return in the sensor frame plus the sensor pose.
// Azimuth and elevation are stored in radians. Range is slant range in metres.
type Sample struct {
	Time      float64
	Range     float64
	Azimuth   float64
	Elevation float64
	Intensity float64
	Pose      Pose
}

// Pose describes the sonar head in world coordinates. Heading rotates the
// local x axis (forward) towards world +y.
type Pose struct {
	X       float64
	Y       float64
	Z       float64
	Heading float64
}

// Point is a reconstructed sonar return.
type Point struct {
	X, Y, Z     float64
	Intensity   float64
	Echo        float64 // robust-normalised echo strength, 0..1
	Confidence  float64 // combined echo/local-support confidence, 0..1
	Alpha       float64 // display opacity after confidence fading
	Range       float64
	SensorIndex int
	Neighbours  int
	Planarity   float64
	Normal      [3]float64
	Structure   Structure
	Rejected    bool
}

// Structure is a geometry-led class. It deliberately does not use height, so
// vertical walls and overhangs remain distinguishable.
type Structure uint8

const (
	StructureUnknown Structure = iota
	StructureHorizontal
	StructureSloped
	StructureVertical
	StructureRough
)

func (s Structure) String() string {
	switch s {
	case StructureHorizontal:
		return "HORIZONTAL"
	case StructureSloped:
		return "SLOPED"
	case StructureVertical:
		return "VERTICAL"
	case StructureRough:
		return "ROUGH"
	default:
		return "UNRESOLVED"
	}
}

func (p Point) IsFinite() bool {
	return finite(p.X) && finite(p.Y) && finite(p.Z) &&
		finite(p.Intensity) && finite(p.Echo) && finite(p.Confidence)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
