package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMeshCountsAndOBJReferences(t *testing.T) {
	scene := demoScene()
	req := demoRequest(scene)
	result, err := SolveRoute(req, scene.Capsules, scene.Boxes)
	if err != nil {
		t.Fatal(err)
	}
	mesh := BuildTubeMesh(result.Path, req.CableRadius, 0.005, 24)
	wantVerts := mesh.Rings*mesh.RadialSegments + 2*mesh.RadialSegments + 2
	if len(mesh.Vertices) != wantVerts {
		t.Fatalf("vertices = %d, want %d", len(mesh.Vertices), wantVerts)
	}
	wantTris := 2*(mesh.Rings-1)*mesh.RadialSegments + 2*mesh.RadialSegments
	if len(mesh.Triangles) != wantTris {
		t.Fatalf("triangles = %d, want %d", len(mesh.Triangles), wantTris)
	}

	var buf bytes.Buffer
	if err := WriteOBJ(&buf, result.Path, mesh); err != nil {
		t.Fatal(err)
	}
	text := buf.String()
	if got := strings.Count(text, "\nv "); got != len(mesh.Vertices) {
		t.Fatalf("OBJ v count = %d, want %d", got, len(mesh.Vertices))
	}
	if got := strings.Count(text, "\nvn "); got != len(mesh.Vertices) {
		t.Fatalf("OBJ vn count = %d, want %d", got, len(mesh.Vertices))
	}
	if got := strings.Count(text, "\nf "); got != len(mesh.Triangles) {
		t.Fatalf("OBJ f count = %d, want %d", got, len(mesh.Triangles))
	}

	for _, tri := range mesh.Triangles {
		if tri.I < 0 || tri.J < 0 || tri.K < 0 ||
			tri.I >= len(mesh.Vertices) || tri.J >= len(mesh.Vertices) || tri.K >= len(mesh.Vertices) {
			t.Fatalf("out-of-range triangle: %+v", tri)
		}
	}
}

func TestRerouteKeepsRequestedPorts(t *testing.T) {
	scene := demoScene()
	req := demoRequest(scene)
	// Add an unrelated nearby port. Endpoint locking must not snap to it merely
	// because it is closer to the cable body than the requested destination.
	scene.Ports["MB-J9"] = Port{
		ID: "MB-J9", Position: V(0.24, 0.10, 0.32), Axis: V(1, 0, 0),
	}
	result, err := SolveRoute(req, scene.Capsules, scene.Boxes)
	if err != nil {
		t.Fatal(err)
	}
	end := result.Path.Samples[len(result.Path.Samples)-1]
	if end.P.Distance(req.To.Position) > 1e-9 {
		t.Fatal("reroute moved to a different port")
	}
	if result.Path.Length > req.MaxLength {
		t.Fatal("reroute exceeded cable length limit")
	}
}
