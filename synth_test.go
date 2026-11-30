package main

import "testing"

func TestGenerateSceneDeterministic(t *testing.T) {
	a := GenerateScene(42)
	b := GenerateScene(42)
	if len(a) != len(b) {
		t.Fatalf("scene size differs: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("point %d differs for same seed", i)
		}
	}
}

func TestSceneContainsMarkingsAndVegetation(t *testing.T) {
	points := GenerateScene(42)
	classes := map[Class]int{}
	for _, p := range points {
		classes[p.Class]++
		if p.Intensity < 0 || p.Intensity > 1 {
			t.Fatalf("intensity out of range: %v", p.Intensity)
		}
	}
	for _, class := range []Class{ClassGround, ClassRoadMarking, ClassVegMed,
		ClassBuilding, ClassPole} {
		if classes[class] == 0 {
			t.Fatalf("scene is missing class %s (%d)", ClassName(class), class)
		}
	}
	// Markings must be the high-intensity channel so they read in grayscale.
	var markings []Point
	for _, p := range points {
		if p.Class == ClassRoadMarking {
			markings = append(markings, p)
		}
	}
	for _, p := range markings {
		if p.Intensity < 0.8 {
			t.Fatalf("road marking intensity too low to be visible: %v", p.Intensity)
		}
	}
}
