package main

import "math"

// Capsule is a swept-sphere collision body. Neighbouring harnesses are modelled
// as polylines of capsules, which gives a conservative round body at joints.
type Capsule struct {
	Name   string
	A, B   Vec3
	Radius float64
	Color  string
}

// Box is an axis-aligned cabinet keep-out body (chassis ribs, PSU body, etc.).
type Box struct {
	Name  string
	Min   Vec3
	Max   Vec3
	Color string
}

type BodyHit struct {
	Body      string
	S         float64
	Clearance float64
}

type CollisionReport struct {
	Hits          []BodyHit
	Collisions    int
	MinClearance  float64
	WorstBody     string
	WorstAt       float64
	Penetration   float64
	CheckedBodies int
}

// CheckCollisions tests every swept interval of the cable against every body.
// Clearance is measured surface-to-surface, including the cable radius, and
// must be at least margin to count as safe.
func CheckCollisions(path *CablePath, cableRadius float64, capsules []Capsule, boxes []Box, margin float64) CollisionReport {
	report := CollisionReport{MinClearance: math.Inf(1)}
	if path == nil || len(path.Samples) < 2 {
		return report
	}
	report.CheckedBodies = len(capsules) + len(boxes)
	hitBody := make(map[string]bool)

	for i := 0; i+1 < len(path.Samples); i++ {
		a, b := path.Samples[i], path.Samples[i+1]
		for _, c := range capsules {
			clearance := segmentDistance(a.P, b.P, c.A, c.B) - cableRadius - c.Radius
			report.observe(c.Name, a.S, clearance, margin, hitBody)
		}
		for _, box := range boxes {
			clearance := segmentBoxDistance(a.P, b.P, box.Min, box.Max) - cableRadius
			report.observe(box.Name, a.S, clearance, margin, hitBody)
		}
	}
	report.Collisions = len(hitBody)
	return report
}

func (r *CollisionReport) observe(name string, s, clearance, margin float64, hitBody map[string]bool) {
	if clearance < r.MinClearance {
		r.MinClearance = clearance
		r.WorstBody = name
		r.WorstAt = s
	}
	if clearance < margin {
		hitBody[name] = true
		r.Hits = append(r.Hits, BodyHit{
			Body: name, S: s, Clearance: clearance,
		})
		r.Penetration += margin - clearance
	}
}

func emptyCollisionReport() CollisionReport {
	return CollisionReport{MinClearance: math.Inf(1)}
}
