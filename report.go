package main

import (
	"encoding/json"
	"os"
)

type SafetyReport struct {
	LinkRadius      float64          `json:"linkRadius"`
	Fence           Rect             `json:"fence"`
	FenceClearance  float64          `json:"fenceClearance"`
	SafeFenceBounds Rect             `json:"safeFenceBounds"`
	Obstacles       []ObstacleReport `json:"obstacles"`
}

type Report struct {
	Scenario         string       `json:"scenario"`
	Units            string       `json:"units"`
	Base             Point        `json:"base"`
	LinkLengths      []float64    `json:"linkLengths"`
	CurrentPoseDeg   []float64    `json:"currentPoseDeg"`
	CurrentJoints    []Point      `json:"currentJoints"`
	CurrentEnd       Point        `json:"currentEnd"`
	CurrentSafe      bool         `json:"currentSafe"`
	CurrentReason    string       `json:"currentReason"`
	CurrentClearance float64      `json:"currentClearance"`
	Envelope         Envelope     `json:"envelope"`
	Targets          []TargetPlan `json:"targets"`
	Safety           SafetyReport `json:"safety"`
	ReachableCount   int          `json:"reachableCount"`
	UnreachableCount int          `json:"unreachableCount"`
}

func BuildReport(scene Scene, sampleCount int, stepDeg float64) Report {
	envelope := BuildEnvelope(scene, sampleCount)
	current := scene.PoseReport(scene.CurrentPoseDeg)
	plans := make([]TargetPlan, 0, len(scene.Targets))
	reachable := 0
	for _, target := range scene.Targets {
		plan := scene.PlanTarget(target, scene.CurrentPoseDeg, stepDeg)
		plan.EnvelopeDistance = polygonDistance(target.Position, envelope.Hull)
		if plan.Reachable {
			plan.EnvelopeDistance = 0
			reachable++
		}
		plans = append(plans, plan)
	}
	obstacles := make([]ObstacleReport, 0, len(scene.Obstacles))
	for _, o := range scene.Obstacles {
		item := ObstacleReport{Kind: o.Kind, Name: o.Name}
		if o.Kind == ObstacleCircle {
			center := o.Center
			radius := o.Radius
			hazard := o.HazardRadius
			item.Center = &center
			item.Radius = &radius
			item.HazardRadius = &hazard
		} else {
			bounds := o.Bounds
			hazard := o.HazardBounds
			item.Bounds = &bounds
			item.HazardBounds = &hazard
		}
		obstacles = append(obstacles, item)
	}
	return Report{
		Scenario:         scene.Name,
		Units:            scene.Units,
		Base:             scene.Base,
		LinkLengths:      scene.LinkLengths,
		CurrentPoseDeg:   current.PoseDeg,
		CurrentJoints:    current.Joints,
		CurrentEnd:       current.End,
		CurrentSafe:      current.Safe,
		CurrentReason:    current.Reason,
		CurrentClearance: current.Clearance,
		Envelope:         envelope,
		Targets:          plans,
		Safety: SafetyReport{
			LinkRadius:      scene.LinkRadius,
			Fence:           scene.Fence,
			FenceClearance:  scene.FenceClearance,
			SafeFenceBounds: scene.SafeFenceBounds(),
			Obstacles:       obstacles,
		},
		ReachableCount:   reachable,
		UnreachableCount: len(plans) - reachable,
	}
}

func WriteReport(path string, report Report) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
