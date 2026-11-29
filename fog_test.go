package main

import (
	"math"
	"testing"
)

const eps = 1e-9

func close(a, b float64) bool { return math.Abs(a-b) < eps }

// Beer-Lambert: a uniform slab of density sigma and thickness L must give
// T = exp(-sigma*L).
func TestSegmentBeerLambert(t *testing.T) {
	layers := []FogLayer{{Z0: 2, Z1: 6, Density: 0.1, Color: RGB{0.5, 0.5, 0.5}}}
	T, F := fogSegment(layers, 0, 0, 0, 10, 0) // clipped to the slab: L = 4
	want := math.Exp(-0.1 * 4)
	if !close(T, want) {
		t.Fatalf("T = %v, want %v", T, want)
	}
	if !close(F.R, 0.5*(1-want)) {
		t.Fatalf("F.R = %v, want %v", F.R, 0.5*(1-want))
	}
}

// Splitting a uniform slab at any depth must conserve the total
// transmittance and inscatter: this is what makes the front/back layer
// ordering around the subject exact rather than a hard mask.
func TestSegmentSplitConservation(t *testing.T) {
	layers := []FogLayer{
		{Z0: 1, Z1: 9, Density: 0.07, Color: RGB{0.4, 0.45, 0.5}},
		{Z0: 3, Z1: 12, Density: 0.03, Color: RGB{0.6, 0.55, 0.5}, NoiseAmt: 0},
	}
	tFull, fFull := fogSegment(layers, 100, 100, 0, 15, 0)
	t1, f1 := fogSegment(layers, 100, 100, 0, 5, 0)
	t2, f2 := fogSegment(layers, 100, 100, 5, 15, 0)
	tSplit := t1 * t2
	fSplit := f1.add(f2.scale(t1))
	if !close(tFull, tSplit) {
		t.Fatalf("transmittance mismatch: %v vs %v", tFull, tSplit)
	}
	if !close(fFull.R, fSplit.R) || !close(fFull.G, fSplit.G) || !close(fFull.B, fSplit.B) {
		t.Fatalf("inscatter mismatch: %v vs %v", fFull, fSplit)
	}
}

// Where the subject fully covers a pixel, no light from behind the subject
// (background or far fog) may contribute: distant scenery cannot leak
// through the nearer subject.
func TestCompositeOcclusion(t *testing.T) {
	bg := renderBackground()
	sub := renderSubject()
	expDepth, band := expandDepth(sub, imgW, imgH, 4.0)
	layers := defaultFog()
	comp := composite(bg, sub, layers, expDepth, band)

	// Torso centre: fully covered by the subject.
	x, y := int(bodyCX), int(bodyCY)
	i := y*imgW + x
	if sub.Alpha[i] != 1 {
		t.Fatalf("expected full coverage at torso, got %v", sub.Alpha[i])
	}
	zs := sub.Depth[i]
	sunDX := (float64(x) - 620) / 260
	sunDY := (float64(y) - 210) / 260
	glow := math.Exp(-(sunDX*sunDX + sunDY*sunDY))
	tFront, fFront := fogSegment(layers, x, y, 0, zs, glow)
	want := fFront.add(sub.Color[i].scale(tFront))
	got := comp.Color[i]
	if !close(got.R, want.R) || !close(got.G, want.G) || !close(got.B, want.B) {
		t.Fatalf("occluded pixel mismatch: got %v, want %v", got, want)
	}
}

// Depth edge expansion: pixels just outside the matte must inherit a nearby
// subject depth, and far pixels must stay untouched.
func TestExpandDepth(t *testing.T) {
	sub := &Subject{
		Color: make([]RGB, imgW*imgH),
		Alpha: make([]float64, imgW*imgH),
		Depth: make([]float64, imgW*imgH),
	}
	// 5x5 opaque block at (100,100) with depth 5.
	for y := 100; y < 105; y++ {
		for x := 100; x < 105; x++ {
			i := y*imgW + x
			sub.Alpha[i] = 1
			sub.Depth[i] = 5
		}
	}
	expDepth, band := expandDepth(sub, imgW, imgH, 4.0)

	near := 103*imgW + 107 // 2 px right of the block
	if !band[near] || expDepth[near] != 5 {
		t.Fatalf("edge pixel not expanded: band=%v depth=%v", band[near], expDepth[near])
	}
	far := 103*imgW + 120 // well outside the band
	if band[far] || !math.IsInf(expDepth[far], 1) {
		t.Fatalf("far pixel wrongly expanded: band=%v depth=%v", band[far], expDepth[far])
	}
}
