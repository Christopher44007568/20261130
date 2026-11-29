package main

import (
	"math"
	"testing"
)

func newTestScene() (*Mesh, Camera, *SurfaceMap, Scale) {
	mesh := buildScene()
	cam := NewCamera(Vec3{0, 18, 72}, Vec3{0, 16, 0}, thermalF, thermalW, thermalH)
	sc := NewScale(AmbientC, 100)
	_, sm := renderThermal(cam, mesh, sc, newGaussian(7))
	return mesh, cam, sm, sc
}

func TestNoBackFaceHits(t *testing.T) {
	_, _, sm, _ := newTestScene()
	if sm.BackHits != 0 {
		t.Fatalf("back-face ray hits = %d, want 0", sm.BackHits)
	}
	if sm.HitPixels == 0 {
		t.Fatal("expected surface hits, got none")
	}
}

func TestScaleRoundTrip(t *testing.T) {
	sc := NewScale(AmbientC, 68.08)
	for f := 0.0; f <= 1.0; f += 0.05 {
		temp := sc.Temperature(f)
		if math.Abs(sc.Norm(temp)-f) > 1e-12 {
			t.Fatalf("round trip at %.2f diverged: %.4f", f, sc.Norm(temp))
		}
		if temp < sc.MinC || temp > sc.MaxC {
			t.Fatalf("temperature %.2f outside scale", temp)
		}
	}
	if sc.Color(sc.MinC) == sc.Color(sc.MaxC) {
		t.Fatal("endpoints must map to distinct colors")
	}
}

func TestBackFacesStayUnmapped(t *testing.T) {
	mesh, cam, sm, _ := newTestScene()
	for ti := range mesh.Tris {
		tri := &mesh.Tris[ti]
		towardCam := cam.Origin.Sub(tri.V[0]).Dot(tri.N)
		if towardCam < 0 && sm.Mapped[ti*3] {
			t.Fatalf("triangle %d faces away but is mapped", ti)
		}
	}
}

func TestVolumeFillsSolid(t *testing.T) {
	mesh, _, sm, _ := newTestScene()
	v := buildVolume(mesh, sm)
	solid, seeded := 0, 0
	for i := range v.Solid {
		if v.Solid[i] {
			solid++
			if v.Seeded[i] {
				seeded++
			}
		}
	}
	if solid == 0 || seeded != solid {
		t.Fatalf("solid=%d seeded=%d, every solid cell needs a seed ancestor", solid, seeded)
	}
}

func TestSectionSplit(t *testing.T) {
	mesh, _, sm, _ := newTestScene()
	v := buildVolume(mesh, sm)
	solid, measured := v.planeStats(3.0, sectionY)
	if solid == 0 || measured == 0 || measured >= solid {
		t.Fatalf("section needs both skin and interior: solid=%d measured=%d", solid, measured)
	}
}
