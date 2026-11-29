package main

import (
	"math"
	"testing"
)

func TestGlassVerticesUseSharedSurface(t *testing.T) {
	surface := NewWavySurface()
	layout := NewGridLayout(surface)
	scene := BuildScene(layout)

	glassTriangles := 0
	for _, tri := range scene.Triangles {
		if tri.M.Kind != matGlass {
			continue
		}
		glassTriangles++
		for _, v := range tri.V {
			want := surface.Point(v.U, v.V)
			if v.P.Sub(want).Len() > 1e-9 {
				t.Fatalf("glass vertex left surface: got %v want %v", v.P, want)
			}
			wantNormal := surface.Normal(v.U, v.V)
			if v.N.Dot(wantNormal) < 0.999999 {
				t.Fatalf("glass normal does not match surface at u=%v v=%v", v.U, v.V)
			}
		}
	}
	if glassTriangles < layout.Columns*layout.Rows {
		t.Fatalf("not enough curved glass tessellation: got %d triangles", glassTriangles)
	}
}

func TestSeamsInsetPanelsWithoutScalingWall(t *testing.T) {
	surface := NewWavySurface()
	layout := NewGridLayout(surface)
	originalLines := append([]float64(nil), layout.ULines...)
	originalArc := append([]float64(nil), layout.BoundaryArc...)
	originalWidth := surface.Width
	originalTotalArc := surface.TotalArc()

	layout.MullionGap = 0.230
	layout.TransomGap = 0.180
	layout.rebuildPanels()

	if surface.Width != originalWidth || surface.TotalArc() != originalTotalArc {
		t.Fatal("changing seam width scaled the facade instead of inset the panes")
	}
	for i := range originalLines {
		if layout.ULines[i] != originalLines[i] || layout.BoundaryArc[i] != originalArc[i] {
			t.Fatal("changing seam width moved a structural grid line")
		}
	}
	for _, p := range layout.Panels {
		left := surface.ArcAtU(p.U0) - layout.BoundaryArc[p.Column]
		right := layout.BoundaryArc[p.Column+1] - surface.ArcAtU(p.U1)
		if math.Abs(left-layout.MullionGap/2) > 1e-3 ||
			math.Abs(right-layout.MullionGap/2) > 1e-3 {
			t.Fatalf("vertical seam is not applied to one panel edge: %v %v", left, right)
		}
		bottom := (p.V0 - p.CellV0) * surface.Height
		top := (p.CellV1 - p.V1) * surface.Height
		if math.Abs(bottom-layout.TransomGap/2) > 1e-9 ||
			math.Abs(top-layout.TransomGap/2) > 1e-9 {
			t.Fatalf("horizontal seam is not applied to one panel edge: %v %v", bottom, top)
		}
	}
}

func TestNodesAreAlignedAcrossConnections(t *testing.T) {
	surface := NewWavySurface()
	layout := NewGridLayout(surface)
	for i := 0; i <= layout.Columns; i++ {
		for j := 0; j <= layout.Rows; j++ {
			p := layout.Node(i, j)
			want := surface.Point(layout.ULines[i], layout.VLines[j])
			if p.Sub(want).Len() > 1e-12 {
				t.Fatalf("node %d,%d is not on the shared surface", i, j)
			}
			normal := layout.NodeNormal(i, j)
			if math.Abs(normal.Len()-1) > 1e-9 || math.Abs(normal.Dot(Vec3{Y: 1})) > 1e-9 {
				t.Fatalf("invalid node frame at %d,%d: %v", i, j, normal)
			}
		}
	}
}

func TestArcLengthMappingIsMonotonic(t *testing.T) {
	surface := NewWavySurface()
	previous := -1.0
	for i := 0; i <= 1000; i++ {
		u := float64(i) / 1000
		arc := surface.ArcAtU(u)
		if arc <= previous {
			t.Fatalf("surface arc is not increasing at u=%v", u)
		}
		previous = arc
	}
}
