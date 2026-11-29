package main

import (
	"math"
	"sort"
)

type PoseReport struct {
	PoseDeg   []float64 `json:"poseDeg"`
	Joints    []Point   `json:"joints"`
	End       Point     `json:"end"`
	Safe      bool      `json:"safe"`
	Reason    string    `json:"reason"`
	Clearance float64   `json:"clearance"`
}

type TargetPlan struct {
	Name             string    `json:"name"`
	Position         Point     `json:"position"`
	Tolerance        float64   `json:"tolerance"`
	Reachable        bool      `json:"reachable"`
	Status           string    `json:"status"`
	Reason           string    `json:"reason"`
	EnvelopeDistance float64   `json:"envelopeDistance"`
	IKError          float64   `json:"ikError,omitempty"`
	PlannedPoseDeg   []float64 `json:"plannedPoseDeg,omitempty"`
	PlannedEnd       *Point    `json:"plannedEnd,omitempty"`
	MotionSteps      int       `json:"motionSteps,omitempty"`
	SweepDeg         float64   `json:"sweepDeg,omitempty"`
	Clearance        float64   `json:"clearance,omitempty"`
}

type PoseCandidate struct {
	Pose  []float64
	Error float64
	Score float64
}

func ForwardKinematics(base Point, lengths, poseDeg []float64) []Point {
	joints := make([]Point, 0, len(lengths)+1)
	joints = append(joints, base)
	angle := 0.0
	for i, length := range lengths {
		if i < len(poseDeg) {
			angle += poseDeg[i]
		}
		joints = append(joints, polar(joints[len(joints)-1], length, angle))
	}
	return joints
}

func GlobalWristAngle(pose []float64) float64 {
	return pose[0] + pose[1] + pose[2]
}

func SolveIK(scene Scene, target Point, current []float64) []PoseCandidate {
	l1, l2, l3 := scene.LinkLengths[0], scene.LinkLengths[1], scene.LinkLengths[2]
	seen := make(map[int]bool)
	candidates := make([]PoseCandidate, 0, 720)
	addPose := func(pose []float64) {
		key := int(math.Round(normalizeDeg(pose[0])*100))*1000000 +
			int(math.Round(normalizeDeg(pose[1])*100))*1000 +
			int(math.Round(normalizeDeg(pose[2])*100))
		if seen[key] {
			return
		}
		seen[key] = true
		end := ForwardKinematics(scene.Base, scene.LinkLengths, pose)[len(scene.LinkLengths)]
		err := end.Distance(target)
		if err > 1e-6 {
			return
		}
		score := 0.0
		for i := range pose {
			weight := 1.0
			if i > 0 {
				weight = 0.82
			}
			score += math.Abs(normalizeDeg(pose[i]-current[i])) * weight
		}
		candidates = append(candidates, PoseCandidate{Pose: pose, Error: err, Score: score})
	}

	angles := make([]float64, 0, 362)
	for deg := -180.0; deg < 180; deg += 1 {
		angles = append(angles, deg)
	}
	angles = append(angles, normalizeDeg(GlobalWristAngle(current)))
	for _, globalWrist := range angles {
		rad := globalWrist * math.Pi / 180
		wrist := Point{
			target.X - l3*math.Cos(rad),
			target.Y - l3*math.Sin(rad),
		}
		delta := wrist.Sub(scene.Base)
		d := delta.Length()
		if d < math.Abs(l1-l2)+1e-7 || d > l1+l2+1e-7 {
			continue
		}
		cosElbow := clamp((d*d-l1*l1-l2*l2)/(2*l1*l2), -1, 1)
		elbow := math.Acos(cosElbow)
		for _, sign := range []float64{1, -1} {
			theta2 := sign * elbow
			theta1 := math.Atan2(delta.Y, delta.X) -
				math.Atan2(l2*math.Sin(theta2), l1+l2*math.Cos(theta2))
			theta3 := rad - theta1 - theta2
			pose := []float64{
				normalizeDeg(theta1 * 180 / math.Pi),
				normalizeDeg(theta2 * 180 / math.Pi),
				normalizeDeg(theta3 * 180 / math.Pi),
			}
			if !poseWithinLimits(pose, scene.PoseLimits) {
				continue
			}
			addPose(pose)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if math.Abs(candidates[i].Score-candidates[j].Score) > 1e-7 {
			return candidates[i].Score < candidates[j].Score
		}
		return candidates[i].Pose[0] < candidates[j].Pose[0]
	})
	return candidates
}

func poseWithinLimits(pose []float64, limits [][2]float64) bool {
	for i := range pose {
		if i >= len(limits) {
			break
		}
		if pose[i] < limits[i][0]-1e-7 || pose[i] > limits[i][1]+1e-7 {
			return false
		}
	}
	return true
}

func maxPoseDelta(a, b []float64) float64 {
	max := 0.0
	for i := range a {
		max = math.Max(max, math.Abs(normalizeDeg(a[i]-b[i])))
	}
	return max
}

func interpolatePose(from, to []float64, t float64) []float64 {
	out := make([]float64, len(from))
	for i := range from {
		out[i] = from[i] + (to[i]-from[i])*t
	}
	return out
}

func (s Scene) SweepClearance(from, to []float64, stepDeg float64) (bool, int, string) {
	delta := maxPoseDelta(from, to)
	steps := int(math.Ceil(delta / stepDeg))
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		pose := interpolatePose(from, to, float64(i)/float64(steps))
		if safe, reason := s.PoseClearance(pose); !safe {
			return false, steps, reason
		}
	}
	return true, steps, "sweep clear"
}

func (s Scene) PlanTarget(spec TargetSpec, current []float64, stepDeg float64) TargetPlan {
	plan := TargetPlan{
		Name:      spec.Name,
		Position:  spec.Position,
		Tolerance: spec.Tolerance,
	}
	if spec.Position.Distance(s.Base) > s.MaxReach()+spec.Tolerance {
		plan.Status = "outside_envelope"
		plan.Reason = "target lies beyond the robot's maximum reach"
		return plan
	}
	candidates := SolveIK(s, spec.Position, current)
	bestBlockedReason := "no collision-free inverse-kinematics solution"
	for _, candidate := range candidates {
		safe, reason := s.PoseClearance(candidate.Pose)
		if !safe {
			bestBlockedReason = reason
			continue
		}
		pathSafe, steps, reason := s.SweepClearance(current, candidate.Pose, stepDeg)
		if !pathSafe {
			bestBlockedReason = "motion sweep blocked: " + reason
			continue
		}
		end := ForwardKinematics(s.Base, s.LinkLengths, candidate.Pose)[len(s.LinkLengths)]
		plan.Reachable = true
		plan.Status = "reachable"
		plan.Reason = "safe IK pose with a collision-free motion sweep"
		plan.IKError = end.Distance(spec.Position)
		plan.PlannedPoseDeg = candidate.Pose
		plan.PlannedEnd = &end
		plan.MotionSteps = steps
		plan.SweepDeg = maxPoseDelta(current, candidate.Pose)
		plan.Clearance = s.minClearance(
			ForwardKinematics(s.Base, s.LinkLengths, candidate.Pose),
		)
		return plan
	}
	plan.Status = "blocked"
	plan.Reason = bestBlockedReason
	return plan
}
