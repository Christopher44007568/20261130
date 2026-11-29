package main

import (
	"os"
	"path/filepath"
	"testing"
)

func loadFixture(t *testing.T) *Mesh {
	t.Helper()
	m, err := LoadOBJ("testdata/drapery.obj")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	return m
}

func TestBoundaryAndComponentRecognition(t *testing.T) {
	m := loadFixture(t)
	components := FindComponents(m)
	if len(components) != 2 {
		t.Fatalf("components = %d, want 2", len(components))
	}
	if !components[0].IsMain || components[0].FaceCount != 7517 {
		t.Fatalf("unexpected main component: %+v", components[0])
	}
	if !components[1].MisplacedCandidate || components[1].GapToMain < 0.1 {
		t.Fatalf("detached fragment not recognized: %+v", components[1])
	}
	boundaries := FindBoundaries(m, components[0].FaceIndices)
	if len(boundaries) != 2 {
		t.Fatalf("boundaries = %d, want 2", len(boundaries))
	}
	for _, b := range boundaries {
		if b.Kind != "hole" || !b.Repairable {
			t.Fatalf("boundary %s was not repairable: %+v", b.ID, b)
		}
		if len(b.Vertices) < 3 || b.ProjectedArea <= 0 {
			t.Fatalf("invalid boundary geometry: %+v", b)
		}
	}
}

func TestRepairPreservesSourceGeometry(t *testing.T) {
	m := loadFixture(t)
	beforeHash := hashVertices(m.Vertices)
	state, err := BuildRepair(m, RepairOptions{Now: "test"})
	if err != nil {
		t.Fatalf("repair: %v", err)
	}
	if got := hashVertices(state.OriginalVertices); got != beforeHash {
		t.Fatal("original vertex coordinates changed")
	}
	if !facesEqual(state.SourceFaces, m.Faces) {
		t.Fatal("original face list changed")
	}
	if len(state.FinalFaces) != 7568 {
		t.Fatalf("repaired faces = %d, want 7568", len(state.FinalFaces))
	}
	if len(state.Patches) != 3 {
		t.Fatalf("patches = %d, want 3", len(state.Patches))
	}
	for _, p := range state.Patches {
		if p.Kind != "surface_fill" {
			continue
		}
		allowed := make(map[int]bool)
		for _, vi := range p.BoundaryVertices {
			allowed[vi] = true
		}
		for _, fi := range p.FaceIndices {
			for _, vi := range state.RepairFaces[fi-len(state.SourceFaces)].V {
				if !allowed[vi] {
					t.Fatalf("%s uses non-boundary vertex %d", p.ID, vi)
				}
			}
		}
	}
	prov := BuildProvenance(m, state, "wavefront_obj", "testdata/drapery.obj", "test")
	if !prov.Verification.OriginalVerticesUnmodified ||
		!prov.Verification.OriginalFacesUnmodified ||
		!prov.Verification.PatchUsesOnlyBoundaryVertices {
		t.Fatalf("verification failed: %+v", prov.Verification)
	}
}

func TestPerPatchUndo(t *testing.T) {
	m := loadFixture(t)
	undone, err := BuildRepair(m, RepairOptions{UndoIDs: map[string]bool{"P02": true}, Now: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(undone.FinalFaces) != 7537 {
		t.Fatalf("undo P02 faces = %d, want 7537", len(undone.FinalFaces))
	}
	if undone.Patches[1].Status != "undone" || undone.Patches[2].Status != "active" {
		t.Fatalf("P02 undo affected another patch: %+v", undone.Patches)
	}

	restored, err := BuildRepair(m, RepairOptions{UndoIDs: map[string]bool{"P01": true}, Now: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.FinalFaces) != 7616 {
		t.Fatalf("undo P01 faces = %d, want 7616", len(restored.FinalFaces))
	}
	if restored.Patches[0].Status != "undone" {
		t.Fatal("P01 should be undone")
	}

	all, err := BuildRepair(m, RepairOptions{UndoIDs: map[string]bool{"ALL": true}, Now: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.FinalFaces) != 7565 {
		t.Fatalf("undo all faces = %d, want 7565", len(all.FinalFaces))
	}
}

func TestOBJRoundTrip(t *testing.T) {
	m := loadFixture(t)
	path := filepath.Join(t.TempDir(), "roundtrip.obj")
	if err := WriteOBJ(path, m.Vertices, m.Faces); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadOBJ(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Vertices) != len(m.Vertices) || len(loaded.Faces) != len(m.Faces) {
		t.Fatal("round-trip changed mesh counts")
	}
	for i := range m.Vertices {
		if loaded.Vertices[i] != m.Vertices[i] {
			t.Fatalf("vertex %d changed in round-trip", i)
		}
	}
	if !facesEqual(loaded.Faces, m.Faces) {
		t.Fatal("faces changed in round-trip")
	}
}

func TestGeneratedDemoIsRepairable(t *testing.T) {
	m := generateDemoMesh()
	state, err := BuildRepair(m, RepairOptions{Now: "test"})
	if err != nil {
		t.Fatalf("generated demo repair: %v", err)
	}
	if len(state.Boundaries) < 2 || len(state.Patches) < 3 {
		t.Fatalf("demo defects not detected: %+v", state.Patches)
	}
	if _, err := os.Stat("testdata/drapery.obj"); err != nil {
		t.Fatalf("fixture missing: %v", err)
	}
}
