package assembly

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestExplodeUsesPartLocalAxis(t *testing.T) {
	p := Part{
		ID: "rotated", Number: "1",
		Center: Vec2{100, 100}, Rotation: 90,
		Axis: Vec2{1, 0}, Explode: 50,
		Shape: Shape{Kind: "rect", Width: 20, Height: 10},
	}
	offset := p.ExplodeVector()
	if !near(offset.X, 0) || !near(offset.Y, 50) {
		t.Fatalf("local axis was not rotated with the part: got %+v", offset)
	}
	assembled := p.ToWorld(Vec2{10, 0}, false)
	exploded := p.ToWorld(Vec2{10, 0}, true)
	if !near(assembled.X, 100) || !near(assembled.Y, 110) {
		t.Fatalf("unexpected assembled transform: %+v", assembled)
	}
	if !near(exploded.X, 100) || !near(exploded.Y, 160) {
		t.Fatalf("unexpected exploded transform: %+v", exploded)
	}
}

func TestNegativeExplodeDistanceReversesLocalAxis(t *testing.T) {
	p := Part{
		ID: "reverse", Center: Vec2{0, 0}, Axis: Vec2{0, 1}, Explode: -30,
		Shape: Shape{Kind: "rect", Width: 10, Height: 10},
	}
	offset := p.ExplodeVector()
	if !near(offset.X, 0) || !near(offset.Y, -30) {
		t.Fatalf("unexpected reverse offset: %+v", offset)
	}
}

func TestValidationAllowsDuplicateNumbersButNotIDs(t *testing.T) {
	doc := Document{
		Title: "duplicates", Width: 500, Height: 400,
		Detail: Detail{Center: Vec2{250, 200}, Width: 100, Height: 80},
		Parts: []Part{
			{ID: "bolt-a", Number: "8", Shape: Shape{Kind: "circle", Radius: 5}},
			{ID: "bolt-b", Number: "8", Shape: Shape{Kind: "circle", Radius: 5}},
		},
	}
	if err := doc.Validate(); err != nil {
		t.Fatalf("duplicate display numbers should be valid: %v", err)
	}
	doc.Parts[1].ID = "bolt-a"
	if err := doc.Validate(); err == nil {
		t.Fatal("duplicate part IDs must be rejected")
	}
}

func TestShapeOutline(t *testing.T) {
	cases := []struct {
		name string
		s    Shape
		min  int
	}{
		{"rect", Shape{Kind: "rect", Width: 10, Height: 8}, 4},
		{"circle", Shape{Kind: "circle", Radius: 5}, 40},
		{"gear", Shape{Kind: "gear", Radius: 20, Teeth: 12}, 48},
		{"polygon", Shape{Kind: "polygon", Points: []Vec2{{0, 0}, {1, 0}, {0, 1}}}, 3},
	}
	for _, tc := range cases {
		if got := len(tc.s.Outline()); got < tc.min {
			t.Errorf("%s outline has %d points, want at least %d", tc.name, got, tc.min)
		}
	}
}

func TestRectGeometry(t *testing.T) {
	r := RectFromPoints([]Vec2{{10, 20}, {-5, 40}, {30, 5}})
	if r.X != -5 || r.Y != 5 || r.W != 35 || r.H != 35 {
		t.Fatalf("unexpected bounds: %+v", r)
	}
	if !r.IntersectsSegment(Vec2{-10, 15}, Vec2{20, 15}) {
		t.Fatal("segment crossing rectangle was not detected")
	}
	if r.IntersectsSegment(Vec2{-10, 60}, Vec2{20, 60}) {
		t.Fatal("segment outside rectangle was reported as crossing")
	}
}
