package main

import (
	"math"
	"strings"
	"testing"
)

func TestCurrentPoseIsInsideSafeFence(t *testing.T) {
	scene := DefaultScene()
	report := scene.PoseReport(scene.CurrentPoseDeg)
	if !report.Safe {
		t.Fatalf("current pose should be safe: %s", report.Reason)
	}
	if !scene.SafeFenceBounds().Contains(report.End) {
		t.Fatalf("current end effector escaped safe fence bounds: %+v", report.End)
	}
	if distance(report.End, Point{79.6716146375, 115.7120706992}) > 1e-6 {
		t.Fatalf("unexpected current end effector: %+v", report.End)
	}
}

func TestPickTargetPlansSafeSweep(t *testing.T) {
	scene := DefaultScene()
	target := scene.Targets[0]
	plan := scene.PlanTarget(target, scene.CurrentPoseDeg, 0.75)
	if !plan.Reachable {
		t.Fatalf("pick target should be reachable: %s", plan.Reason)
	}
	if plan.IKError > target.Tolerance {
		t.Fatalf("IK error %.4f exceeds tolerance %.4f", plan.IKError, target.Tolerance)
	}
	ok, reason := scene.PoseClearance(plan.PlannedPoseDeg)
	if !ok {
		t.Fatalf("planned pose is unsafe: %s", reason)
	}
	for step := 0; step <= plan.MotionSteps*2; step++ {
		pose := interpolatePose(scene.CurrentPoseDeg, plan.PlannedPoseDeg,
			float64(step)/float64(plan.MotionSteps*2))
		if safe, why := scene.PoseClearance(pose); !safe {
			t.Fatalf("planned sweep crossed safety boundary at step %d: %s", step, why)
		}
		for _, joint := range ForwardKinematics(scene.Base, scene.LinkLengths, pose) {
			if !scene.SafeFenceBounds().Contains(joint) {
				t.Fatalf("joint escaped fence at step %d: %+v", step, joint)
			}
		}
	}
}

func TestDockTargetIsOutsideReach(t *testing.T) {
	scene := DefaultScene()
	if got := scene.MaxReach(); got != 84 {
		t.Fatalf("max reach = %.1f, want 84", got)
	}
	plan := scene.PlanTarget(scene.Targets[1], scene.CurrentPoseDeg, 0.75)
	if plan.Reachable {
		t.Fatal("dock target must be unreachable")
	}
	if plan.Status != "outside_envelope" {
		t.Fatalf("dock status = %q, want outside_envelope", plan.Status)
	}
}

func TestRenderContainsReachabilityStates(t *testing.T) {
	scene := DefaultScene()
	report := BuildReport(scene, 600, 0.75)
	svg, err := RenderWorkspace(report, scene)
	if err != nil {
		t.Fatal(err)
	}
	output := string(svg)
	for _, expected := range []string{
		"<svg",
		"COLLISION-SAFE ENVELOPE",
		"PICK · REACHABLE",
		"DOCK · UNREACHABLE",
		"SAFETY FENCE",
		"CURRENT POSE",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("rendered SVG is missing %q", expected)
		}
	}
}

func TestSweepRejectsFenceCrossing(t *testing.T) {
	scene := DefaultScene()
	unsafe := []float64{-95, -60, 40}
	ok, _, reason := scene.SweepClearance(scene.CurrentPoseDeg, unsafe, 0.5)
	if ok {
		t.Fatal("fence-crossing sweep should be rejected")
	}
	if reason == "" {
		t.Fatal("rejected sweep should explain the collision")
	}
}

func TestConvexHullContainsSafeSamples(t *testing.T) {
	scene := DefaultScene()
	env := BuildEnvelope(scene, 4000)
	if len(env.Hull) < 3 {
		t.Fatalf("envelope hull has only %d points", len(env.Hull))
	}
	if env.SafeSampleCount == 0 || env.SafeSampleCount >= env.SampleCount {
		t.Fatalf("unexpected safe sample count %d/%d", env.SafeSampleCount, env.SampleCount)
	}
	if math.Abs(env.Area) < 1 {
		t.Fatalf("envelope area is too small: %.3f", env.Area)
	}
	for _, p := range env.SafePoints[:20] {
		if !pointInPolygon(p, env.Hull) {
			t.Fatalf("safe sample %+v not inside hull", p)
		}
	}
}
