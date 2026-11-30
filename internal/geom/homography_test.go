package geom

import (
	"math"
	"testing"
)

func TestFitHomographyRecoversProjection(t *testing.T) {
	want := Mat3{
		{1.8, 0.12, 315},
		{-0.08, 1.6, 238},
		{0.001, -0.0005, 1},
	}
	world := []Vec2{
		{X: -1.2, Y: -0.7}, {X: 0, Y: -0.7}, {X: 1.2, Y: -0.7},
		{X: -1.2, Y: 0.8}, {X: 0, Y: 0.8}, {X: 1.2, Y: 0.8},
	}
	var cs []Correspondence
	for i, p := range world {
		q := want.MulVec(p)
		if i%2 == 0 {
			q.X += 0.08
			q.Y -= 0.05
		}
		cs = append(cs, Correspondence{World: p, Image: q})
	}
	got, err := FitHomographyRobust(cs, 1.0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Inliers) != len(cs) {
		t.Fatalf("inliers=%d want %d", len(got.Inliers), len(cs))
	}
	for _, c := range cs {
		d := Distance(got.M.MulVec(c.World), c.Image)
		if d > 1.0 {
			t.Fatalf("residual %.3f exceeds threshold", d)
		}
	}
}

func TestMatrixInverse(t *testing.T) {
	m := Mat3{{2, 0.3, 12}, {-0.2, 1.7, -4}, {0.001, 0.002, 1}}
	inv, err := m.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	got := m.Mul(inv)
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			want := 0.0
			if r == c {
				want = 1
			}
			if math.Abs(got[r][c]-want) > 1e-9 {
				t.Fatalf("identity[%d][%d]=%.12f", r, c, got[r][c])
			}
		}
	}
}
