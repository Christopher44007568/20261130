package main

import (
	"fmt"
	"math"
	"sort"
)

type Patch struct {
	ID                 string  `json:"id"`
	Kind               string  `json:"kind"`
	Status             string  `json:"status"`
	SourceGroup        string  `json:"source_group"`
	BoundaryID         string  `json:"boundary_id,omitempty"`
	Method             string  `json:"method"`
	Confidence         float64 `json:"confidence"`
	RemovedFaceIndices []int   `json:"removed_face_indices,omitempty"`
	BoundaryVertices   []int   `json:"boundary_vertices,omitempty"`
	TriangleCount      int     `json:"triangle_count"`
	VertexCount        int     `json:"vertex_count"`
	FoldAmplitude      float64 `json:"fold_amplitude"`
	Area               float64 `json:"area"`
	SilhouetteDelta    float64 `json:"silhouette_delta"`
	CreatedAt          string  `json:"created_at"`
	FaceIndices        []int   `json:"-"`
}

type RepairState struct {
	OriginalVertices []Vec3
	SourceFaces      []Face
	RepairFaces      []Face
	FinalFaces       []Face
	Patches          []*Patch
	Components       []Component
	Boundaries       []Boundary
	RemovedByPatch   map[string]map[int]bool
}

type RepairOptions struct {
	UndoIDs map[string]bool
	Now     string
}

func BuildRepair(m *Mesh, opts RepairOptions) (*RepairState, error) {
	state := &RepairState{
		OriginalVertices: append([]Vec3(nil), m.Vertices...),
		SourceFaces:      append([]Face(nil), m.Faces...),
		RemovedByPatch:   make(map[string]map[int]bool),
	}
	state.Components = FindComponents(m)
	mainFaces := state.Components[0].FaceIndices

	patchNo := 1
	for ci := range state.Components {
		comp := &state.Components[ci]
		if !comp.MisplacedCandidate {
			continue
		}
		id := fmt.Sprintf("P%02d", patchNo)
		patchNo++
		removed := append([]int(nil), comp.FaceIndices...)
		sort.Ints(removed)
		removeSet := make(map[int]bool, len(removed))
		for _, fi := range removed {
			removeSet[fi] = true
		}
		p := &Patch{
			ID:                 id,
			Kind:               "misplaced_fragment",
			Status:             statusFor(id, opts.UndoIDs),
			SourceGroup:        "quarantine_" + comp.ID,
			Method:             "detached_component_gap_guard",
			Confidence:         0.82,
			RemovedFaceIndices: removed,
			CreatedAt:          opts.Now,
		}
		state.Patches = append(state.Patches, p)
		state.RemovedByPatch[p.ID] = removeSet
	}

	state.Boundaries = FindBoundaries(m, mainFaces)
	nextFace := len(m.Faces)
	for bi := range state.Boundaries {
		b := &state.Boundaries[bi]
		if !b.Repairable {
			continue
		}
		orientation := b.IncidentNormal
		if orientation.Length() < 0.5 {
			orientation = b.Normal
		}
		triangles, err := triangulateBoundary(m.Vertices, b.Vertices, orientation)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", b.ID, err)
		}
		id := fmt.Sprintf("P%02d", patchNo)
		patchNo++
		p := &Patch{
			ID:               id,
			Kind:             "surface_fill",
			Status:           statusFor(id, opts.UndoIDs),
			SourceGroup:      "repair_" + id,
			BoundaryID:       b.ID,
			Method:           "curvature_guarded_boundary_ear_clip",
			Confidence:       surfacePatchConfidence(m, b),
			BoundaryVertices: append([]int(nil), b.Vertices...),
			TriangleCount:    len(triangles),
			VertexCount:      len(b.Vertices),
			FoldAmplitude:    b.FoldAmplitude,
			CreatedAt:        opts.Now,
		}
		for _, t := range triangles {
			p.Area += triangleArea(m.Vertices[t.V[0]], m.Vertices[t.V[1]], m.Vertices[t.V[2]])
			rf := Face{V: t.V, Group: p.SourceGroup}
			state.RepairFaces = append(state.RepairFaces, rf)
			p.FaceIndices = append(p.FaceIndices, nextFace)
			nextFace++
		}
		state.Patches = append(state.Patches, p)
	}
	state.FinalFaces = activeFaces(state)
	return state, nil
}

func statusFor(id string, undo map[string]bool) string {
	if undo["all"] || undo["ALL"] || undo[id] {
		return "undone"
	}
	return "active"
}

func activeFaces(state *RepairState) []Face {
	removed := make(map[int]bool)
	activePatches := make(map[string]bool)
	groups := make(map[string]string)
	for _, p := range state.Patches {
		groups[p.SourceGroup] = p.Status
		if p.Kind == "misplaced_fragment" && p.Status == "active" {
			for _, fi := range p.RemovedFaceIndices {
				removed[fi] = true
			}
		}
		if p.Kind == "surface_fill" && p.Status == "active" {
			activePatches[p.SourceGroup] = true
		}
	}
	out := make([]Face, 0, len(state.SourceFaces)+len(state.SourceFaces)/20)
	for fi, f := range state.SourceFaces {
		if !removed[fi] {
			out = append(out, f)
		}
	}
	for _, f := range state.RepairFaces {
		if activePatches[f.Group] {
			out = append(out, f)
		}
	}
	return out
}

func surfacePatchConfidence(m *Mesh, b *Boundary) float64 {
	scale := math.Max(b.ProjectedArea, 1e-12)
	roughness := b.FoldAmplitude / math.Sqrt(scale)
	confidence := 0.985 - 0.035*math.Min(1, roughness)
	return math.Max(0.90, math.Min(0.99, confidence))
}

type point2 struct {
	X float64
	Y float64
}

func triangulateBoundary(vertices []Vec3, loop []int, hintNormal Vec3) ([]Face, error) {
	if len(loop) < 3 {
		return nil, fmt.Errorf("boundary has fewer than 3 vertices")
	}
	n := hintNormal.Normalized()
	if n.Length() < 0.5 {
		n = newellNormal(vertices, loop)
	}
	if n.Length() < 0.5 {
		return nil, fmt.Errorf("degenerate boundary plane")
	}
	axis := Vec3{1, 0, 0}
	if math.Abs(n.X) > math.Abs(n.Y) && math.Abs(n.X) > math.Abs(n.Z) {
		axis = Vec3{0, 1, 0}
	} else if math.Abs(n.Y) > math.Abs(n.Z) {
		axis = Vec3{0, 0, 1}
	}
	u := axis.Cross(n).Normalized()
	v := n.Cross(u).Normalized()

	nodes := make([]int, len(loop))
	copy(nodes, loop)
	pts := make([]point2, len(nodes))
	for i, vi := range nodes {
		pts[i] = point2{X: vertices[vi].Dot(u), Y: vertices[vi].Dot(v)}
	}
	if signedArea2(pts) < 0 {
		for i, j := 0, len(nodes)-1; i < j; i, j = i+1, j-1 {
			nodes[i], nodes[j] = nodes[j], nodes[i]
			pts[i], pts[j] = pts[j], pts[i]
		}
	}

	triangles := make([]Face, 0, len(nodes)-2)
	guard := 0
	for len(nodes) > 3 {
		if guard > len(loop)*len(loop) {
			return nil, fmt.Errorf("ear clipping stalled")
		}
		guard++
		found := false
		for i := range nodes {
			prev := (i + len(nodes) - 1) % len(nodes)
			next := (i + 1) % len(nodes)
			if !isEar(pts, prev, i, next) {
				continue
			}
			tri := orientPatchTriangle(vertices, [3]int{nodes[prev], nodes[i], nodes[next]}, n)
			triangles = append(triangles, Face{V: tri})
			nodes = append(nodes[:i], nodes[i+1:]...)
			pts = append(pts[:i], pts[i+1:]...)
			found = true
			break
		}
		if !found {
			return nil, fmt.Errorf("no valid ear found")
		}
	}
	tri := orientPatchTriangle(vertices, [3]int{nodes[0], nodes[1], nodes[2]}, n)
	triangles = append(triangles, Face{V: tri})
	return triangles, nil
}

func newellNormal(vertices []Vec3, loop []int) Vec3 {
	var sum Vec3
	center := Vec3{}
	for _, vi := range loop {
		center = center.Add(vertices[vi])
	}
	center = center.Mul(1 / float64(len(loop)))
	for i, a := range loop {
		b := loop[(i+1)%len(loop)]
		sum = sum.Add(vertices[a].Sub(center).Cross(vertices[b].Sub(center)))
	}
	return sum.Normalized()
}

func signedArea2(p []point2) float64 {
	var area float64
	for i := range p {
		j := (i + 1) % len(p)
		area += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	return area * 0.5
}

func isEar(p []point2, a, b, c int) bool {
	cross := (p[b].X-p[a].X)*(p[c].Y-p[a].Y) - (p[b].Y-p[a].Y)*(p[c].X-p[a].X)
	if cross <= 1e-12 {
		return false
	}
	for i := range p {
		if i == a || i == b || i == c {
			continue
		}
		if pointInTriangle(p[i], p[a], p[b], p[c]) {
			return false
		}
	}
	return true
}

func pointInTriangle(p, a, b, c point2) bool {
	d1 := (p.X-b.X)*(a.Y-b.Y) - (a.X-b.X)*(p.Y-b.Y)
	d2 := (p.X-c.X)*(b.Y-c.Y) - (b.X-c.X)*(p.Y-c.Y)
	d3 := (p.X-a.X)*(c.Y-a.Y) - (c.X-a.X)*(p.Y-a.Y)
	hasNeg := d1 < -1e-12 || d2 < -1e-12 || d3 < -1e-12
	hasPos := d1 > 1e-12 || d2 > 1e-12 || d3 > 1e-12
	return !(hasNeg && hasPos)
}

func orientPatchTriangle(vertices []Vec3, tri [3]int, normal Vec3) [3]int {
	if faceNormal(vertices[tri[0]], vertices[tri[1]], vertices[tri[2]]).Dot(normal) < 0 {
		tri[1], tri[2] = tri[2], tri[1]
	}
	return tri
}
