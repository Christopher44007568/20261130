package main

import (
	"image"
	"testing"
)

func testRenderer(t *testing.T) *renderer {
	t.Helper()
	r := newRNG(20261130)
	model := newFabricModel(12, r)
	damage := buildDamage(r)
	return &renderer{model: model, damage: damage, rng: r}
}

// TestDensityPreserved verifies colour repair never changes the measured
// warp/weft thread density.
func TestDensityPreserved(t *testing.T) {
	rd := testRenderer(t)
	faded := rd.renderFaded()
	rep := residualColors(faded, rd)
	restored := rd.renderFragment(true, rep)

	before := analyzeWeave(faded)
	after := analyzeWeave(restored)
	if densityChanged(before, after) {
		t.Fatalf("density changed: %+v vs %+v", before, after)
	}
	if before.AngleDeg != 45 || after.AngleDeg != 45 {
		t.Fatalf("weave angle drifted: %v vs %v", before.AngleDeg, after.AngleDeg)
	}
}

// TestDefectPixelsUntouched ensures holes, cracks and fibre layers are
// byte-identical between the fragment and the reconstruction.
func TestDefectPixelsUntouched(t *testing.T) {
	rd := testRenderer(t)
	faded := rd.renderFaded()
	rep := residualColors(faded, rd)
	restored := rd.renderFragment(true, rep)

	kept := countKeptDefects(rd, faded, restored)
	damaged, _ := countDamage(rd, rd.renderMask(faded))
	if kept != damaged || kept == 0 {
		t.Fatalf("kept %d of %d defect pixels", kept, damaged)
	}
}

// TestMaskMarksDamage checks the mask emits red signal and never paints
// intact weave red.
func TestMaskMarksDamage(t *testing.T) {
	rd := testRenderer(t)
	faded := rd.renderFaded()
	mask := rd.renderMask(faded)
	_, red := countDamage(rd, mask)
	if red < 1000 {
		t.Fatalf("too few mask pixels: %d", red)
	}
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if cls, _ := rd.classify(fx, fy); cls == defectNone {
				c := mask.RGBAAt(x, y)
				if c.R > 150 && c.G < 120 {
					t.Fatalf("red leaked onto intact weave at %d,%d", x, y)
				}
			}
		}
	}
}

// TestZoomBlockStructure verifies each source pixel becomes a constant 4x4
// block, so magnification cannot alter weave density or hole edges.
func TestZoomBlockStructure(t *testing.T) {
	rd := testRenderer(t)
	faded := rd.renderFaded()
	zoom := renderZoom(faded)
	if zoom.Bounds().Dx() != zoomSize {
		t.Fatalf("zoom size = %d, want %d", zoom.Bounds().Dx(), zoomSize)
	}
	for by := 0; by < 16; by++ {
		for bx := 0; bx < 16; bx++ {
			base := zoom.RGBAAt(bx*zoomScale, by*zoomScale)
			for dy := 0; dy < zoomScale; dy++ {
				for dx := 0; dx < zoomScale; dx++ {
					if zoom.RGBAAt(bx*zoomScale+dx, by*zoomScale+dy) != base {
						t.Fatalf("non-constant block at %d,%d", bx, by)
					}
				}
			}
		}
	}
}

// TestDeterministic ensures repeated runs with the same seed match exactly.
func TestDeterministic(t *testing.T) {
	render := func() *image.RGBA {
		rd := testRenderer(t)
		return rd.renderFaded()
	}
	a := render()
	b := render()
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatalf("non-deterministic output at pixel byte %d", i)
		}
	}
}

// TestResidualClassification confirms both yarn systems are detected and
// inferred dye restores their warm/cool identity.
func TestResidualClassification(t *testing.T) {
	rd := testRenderer(t)
	faded := rd.renderFaded()
	rep := residualColors(faded, rd)
	if rep.WarmResidual.R <= rep.WarmResidual.B {
		t.Fatalf("warm residual not warm: %+v", rep.WarmResidual)
	}
	if rep.CoolResidual.B <= rep.CoolResidual.R {
		t.Fatalf("cool residual not cool: %+v", rep.CoolResidual)
	}
	if rep.WarmInferred.R-rep.WarmInferred.B <=
		rep.WarmResidual.R-rep.WarmResidual.B {
		t.Fatalf("warm chroma was not restored: %+v", rep)
	}
}
