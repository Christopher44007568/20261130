package main

import (
	"math"
	"strings"
	"testing"
)

// Transparent primitives must blend in depth order no matter how they
// are ordered inside the scene slices.
func TestTransparentSortingOrderIndependent(t *testing.T) {
	near := Sphere{C: V(0, 0, 2), R: 1, Col: RGB(1, 0, 0), Alpha: 0.5}
	far := Sphere{C: V(0, 0, 4), R: 1, Col: RGB(0, 0, 1), Alpha: 1}
	fwd := &Scene{Spheres: []Sphere{near, far}}
	rev := &Scene{Spheres: []Sphere{far, near}}
	ro, rd := V(0, 0, -5), V(0, 0, 1)
	c1, _ := trace(fwd, ro, rd, 100, 200)
	c2, _ := trace(rev, ro, rd, 100, 200)
	if math.Abs(c1.R-c2.R) > 1e-9 || math.Abs(c1.B-c2.B) > 1e-9 {
		t.Fatalf("order-dependent blend: %+v vs %+v", c1, c2)
	}
	// Red transparent ball in front of blue: both must contribute
	// (correct front-to-back compositing after shading).
	if c1.R < 0.15 || c1.B < 0.1 {
		t.Fatalf("bad transparent composite: %+v", c1)
	}
}

// Coordination bonds must expand to several alternating-tone dashes,
// never a single plain cylinder.
func TestCoordinationBondIsDashed(t *testing.T) {
	mol, err := ParseMolecule(strings.NewReader(sampleXYZ))
	if err != nil {
		t.Fatal(err)
	}
	s := BuildScene(mol, Vec3{}, 0)
	plain := 0
	colors := map[[3]int]int{}
	for _, cy := range s.Cylinders {
		key := [3]int{int(cy.Col.R * 100), int(cy.Col.G * 100), int(cy.Col.B * 100)}
		colors[key]++
		if cy.A.Dist(V(0, 0, 0)) < 0.1 || cy.B.Dist(V(0, 0, 0)) < 0.1 {
			plain++
		}
	}
	if len(colors) < 3 {
		t.Fatalf("coordination dashes need multiple tones, got %d colors", len(colors))
	}
}

func TestBondOrderExpansion(t *testing.T) {
	mk := func(order float64) *Scene {
		m := &Molecule{
			Atoms: []Atom{
				{lookupElement("C"), V(0, 0, 0), 1},
				{lookupElement("C"), V(1.3, 0, 0), 1},
			},
			Bonds: []Bond{{0, 1, order, order == 0}},
			Site:  0,
		}
		return BuildScene(m, Vec3{}, 0)
	}
	if n := len(mk(1).Cylinders); n != 1 {
		t.Fatalf("single bond: want 1 stick, got %d", n)
	}
	if n := len(mk(2).Cylinders); n != 2 {
		t.Fatalf("double bond: want 2 sticks, got %d", n)
	}
	if n := len(mk(3).Cylinders); n != 3 {
		t.Fatalf("triple bond: want 3 sticks, got %d", n)
	}
	if n := len(mk(1.5).Cylinders); n < 3 {
		t.Fatalf("aromatic bond: want solid+dashes, got %d", n)
	}
	if n := len(mk(0).Cylinders); n != coordSegments {
		t.Fatalf("coordination bond: want %d dashes, got %d", coordSegments, n)
	}
}

// Depth fog must push distant surfaces toward the fog color.
func TestDepthFog(t *testing.T) {
	s := &Scene{Spheres: []Sphere{{C: V(0, 0, 10), R: 1, Col: RGB(1, 0, 0), Alpha: 1}}}
	ro, rd := V(0, 0, 0), V(0, 0, 1)
	near, _ := trace(s, ro, rd, 0, 1000)
	far, _ := trace(s, ro, rd, 0, 9.5)
	if far.R <= near.R || far.B <= near.B {
		t.Fatalf("fog did not lift far surface: near=%+v far=%+v", near, far)
	}
}

func TestParseSample(t *testing.T) {
	mol, err := ParseMolecule(strings.NewReader(sampleXYZ))
	if err != nil {
		t.Fatal(err)
	}
	if len(mol.Atoms) != 24 {
		t.Fatalf("want 24 atoms, got %d", len(mol.Atoms))
	}
	if mol.Site != 0 {
		t.Fatalf("want site 0 (Fe), got %d", mol.Site)
	}
	coord := 0
	for _, b := range mol.Bonds {
		if b.Coord {
			coord++
		}
	}
	if coord != 4 {
		t.Fatalf("want 4 coordination bonds, got %d", coord)
	}
	if mol.Atoms[21].Alpha >= 1 {
		t.Fatalf("solvent O should be transparent, alpha=%v", mol.Atoms[21].Alpha)
	}
}

// Bond perception must classify metal-ligand contacts as coordination.
func TestBondPerception(t *testing.T) {
	m := &Molecule{
		Atoms: []Atom{
			{lookupElement("Fe"), V(0, 0, 0), 1},
			{lookupElement("N"), V(2.1, 0, 0), 1},
			{lookupElement("C"), V(0, 1.0, 0), 1},
			{lookupElement("C"), V(0, 2.4, 0), 1},
		},
		Site: 0,
	}
	m.perceiveBonds()
	var sawCoord, sawCovalent bool
	for _, b := range m.Bonds {
		if b.Coord {
			sawCoord = true
		} else {
			sawCovalent = true
		}
	}
	if !sawCoord || !sawCovalent {
		t.Fatalf("perception missing bond types: %+v", m.Bonds)
	}
}
