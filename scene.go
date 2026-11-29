package main

import "fmt"

// Wall is a finite-height plan segment. It blocks a ray when the ray crosses
// the segment below the wall's top height.
type Wall struct {
	A, B      Vec2
	Height    float64
	Thickness float64
	Label     string
}

// Sensor is a downward-tilted area sensor.
type Sensor struct {
	Name    string
	Pos     Vec3
	Yaw     float64
	Pitch   float64
	HFOV    float64
	VFOV    float64
	Range   float64
	Power   float64
	Enabled bool
}

func (s Sensor) WithOrientation(yaw, pitch, span float64) Sensor {
	s.Yaw = yaw
	s.Pitch = pitch
	if span > 0 {
		s.Range = span
	}
	return s
}

func (s Sensor) FootprintCenter() Vec3 {
	b := MakeSensorBasis(s.Yaw, s.Pitch)
	if b.Forward.Z >= -1e-6 {
		return Vec3{s.Pos.X, s.Pos.Y, 0}
	}
	t := s.Pos.Z / -b.Forward.Z
	p := s.Pos.Add(b.Forward.Scale(t))
	p.Z = 0
	return p
}

type Scene struct {
	Min, Max Vec2
	Name     string
	Walls    []Wall
	Sensors  []Sensor
}

func DefaultScene() Scene {
	outer := []Wall{
		{A: Vec2{0, 0}, B: Vec2{14, 0}, Height: 3.2, Thickness: 0.3, Label: "south wall"},
		{A: Vec2{14, 0}, B: Vec2{14, 9.5}, Height: 3.2, Thickness: 0.3, Label: "east wall"},
		{A: Vec2{14, 9.5}, B: Vec2{0, 9.5}, Height: 3.2, Thickness: 0.3, Label: "north wall"},
		{A: Vec2{0, 9.5}, B: Vec2{0, 0}, Height: 3.2, Thickness: 0.3, Label: "west wall"},
	}
	interior := []Wall{
		{A: Vec2{6.2, 0.25}, B: Vec2{6.2, 5.65}, Height: 2.45, Thickness: 0.28, Label: "partition A"},
		{A: Vec2{6.2, 5.65}, B: Vec2{9.25, 5.65}, Height: 2.45, Thickness: 0.28, Label: "partition B"},
	}
	sensors := []Sensor{
		{
			Name: "S1", Pos: Vec3{2.55, 4.95, 2.85},
			Yaw: 3, Pitch: 58, HFOV: 92, VFOV: 64,
			Range: 8.8, Power: 1, Enabled: true,
		},
		{
			Name: "S2", Pos: Vec3{1.65, 7.75, 2.65},
			Yaw: -28, Pitch: 56, HFOV: 88, VFOV: 62,
			Range: 8.2, Power: 0.96, Enabled: true,
		},
		{
			Name: "S3", Pos: Vec3{12.35, 7.75, 2.7},
			Yaw: 208, Pitch: 57, HFOV: 90, VFOV: 63,
			Range: 8.4, Power: 0.98, Enabled: true,
		},
		{
			Name: "S4", Pos: Vec3{1.7, 1.65, 2.75},
			Yaw: 27, Pitch: 59, HFOV: 91, VFOV: 64,
			Range: 8.3, Power: 0.95, Enabled: true,
		},
		{
			Name: "S5", Pos: Vec3{12.15, 1.6, 2.6},
			Yaw: 151, Pitch: 55, HFOV: 89, VFOV: 62,
			Range: 8.5, Power: 0.97, Enabled: true,
		},
	}
	return Scene{
		Min:     Vec2{0, 0},
		Max:     Vec2{14, 9.5},
		Name:    "Assembly hall / level 01",
		Walls:   append(outer, interior...),
		Sensors: sensors,
	}
}

func (s Scene) SensorIndex(name string) int {
	for i := range s.Sensors {
		if s.Sensors[i].Name == name {
			return i
		}
	}
	return -1
}

func (s Scene) Describe() string {
	return fmt.Sprintf("%s · %.1f × %.1f m", s.Name, s.Max.X-s.Min.X, s.Max.Y-s.Min.Y)
}
