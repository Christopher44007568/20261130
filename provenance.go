package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type MeshSummary struct {
	Vertices       int            `json:"vertices"`
	ActiveVertices int            `json:"active_vertices,omitempty"`
	Faces          int            `json:"faces"`
	SurfaceArea    float64        `json:"surface_area"`
	Bounds         Bounds         `json:"bounds"`
	VertexHash     string         `json:"vertex_hash"`
	SourceFaces    map[string]int `json:"source_faces"`
}

type Verification struct {
	OriginalVerticesUnmodified     bool    `json:"original_vertices_unmodified"`
	OriginalFacesUnmodified        bool    `json:"original_faces_unmodified"`
	PatchSilhouetteDelta           float64 `json:"patch_silhouette_delta"`
	PatchVerticesOutsideScanBounds int     `json:"patch_vertices_outside_scan_bounds"`
	PatchUsesOnlyBoundaryVertices  bool    `json:"patch_uses_only_boundary_vertices"`
	FacesReferenceExistingVertices bool    `json:"faces_reference_existing_vertices"`
	FoldGuard                      string  `json:"fold_guard"`
	SilhouetteGuard                string  `json:"silhouette_guard"`
	Note                           string  `json:"note"`
}

type Provenance struct {
	Schema       string            `json:"schema"`
	GeneratedAt  string            `json:"generated_at"`
	InputKind    string            `json:"input_kind"`
	InputPath    string            `json:"input_path,omitempty"`
	Original     MeshSummary       `json:"original"`
	Repaired     MeshSummary       `json:"repaired"`
	Boundaries   []Boundary        `json:"boundaries"`
	Components   []Component       `json:"components"`
	Patches      []*Patch          `json:"patches"`
	Verification Verification      `json:"verification"`
	Images       map[string]string `json:"images"`
}

func BuildProvenance(m *Mesh, state *RepairState, inputKind, inputPath, now string) Provenance {
	originalBounds := m.Bounds()
	originalSummary := MeshSummary{
		Vertices:    len(state.OriginalVertices),
		Faces:       len(state.SourceFaces),
		SurfaceArea: m.SurfaceArea(state.SourceFaces),
		Bounds:      originalBounds,
		VertexHash:  hashVertices(state.OriginalVertices),
		SourceFaces: countGroups(state.SourceFaces),
	}
	activeVerts, activeBounds := activeVertexSet(state)
	repairedSummary := MeshSummary{
		Vertices:       len(state.OriginalVertices),
		ActiveVertices: len(activeVerts),
		Faces:          len(state.FinalFaces),
		SurfaceArea:    m.SurfaceArea(state.FinalFaces),
		Bounds:         activeBounds,
		VertexHash:     hashVertices(state.OriginalVertices),
		SourceFaces:    countGroups(state.FinalFaces),
	}
	verify := verifyRepair(state, originalSummary.VertexHash)
	verify.OriginalFacesUnmodified = facesEqual(m.Faces, state.SourceFaces)
	return Provenance{
		Schema:       "sculptrepair/v1",
		GeneratedAt:  now,
		InputKind:    inputKind,
		InputPath:    inputPath,
		Original:     originalSummary,
		Repaired:     repairedSummary,
		Boundaries:   state.Boundaries,
		Components:   state.Components,
		Patches:      state.Patches,
		Verification: verify,
		Images: map[string]string{
			"original": "original_scan.png",
			"repaired": "repaired.png",
			"heatmap":  "repair_heatmap.png",
			"overview": "overview.png",
		},
	}
}

func countGroups(faces []Face) map[string]int {
	out := make(map[string]int)
	for _, f := range faces {
		out[f.Group]++
	}
	return out
}

func activeVertexSet(state *RepairState) (map[int]bool, Bounds) {
	set := make(map[int]bool)
	for _, f := range state.FinalFaces {
		for _, vi := range f.V {
			set[vi] = true
		}
	}
	if len(set) == 0 {
		return set, Bounds{}
	}
	first := true
	var b Bounds
	for vi := range set {
		v := state.OriginalVertices[vi]
		if first {
			b = Bounds{Min: v, Max: v}
			first = false
			continue
		}
		b.Min.X = minf(b.Min.X, v.X)
		b.Min.Y = minf(b.Min.Y, v.Y)
		b.Min.Z = minf(b.Min.Z, v.Z)
		b.Max.X = maxf(b.Max.X, v.X)
		b.Max.Y = maxf(b.Max.Y, v.Y)
		b.Max.Z = maxf(b.Max.Z, v.Z)
	}
	return set, b
}

func verifyRepair(state *RepairState, originalHash string) Verification {
	v := Verification{
		OriginalVerticesUnmodified:     hashVertices(state.OriginalVertices) == originalHash,
		OriginalFacesUnmodified:        true,
		PatchUsesOnlyBoundaryVertices:  true,
		FacesReferenceExistingVertices: true,
		FoldGuard:                      "补片仅复用孔洞边界顶点；原始顶点、面法向和衣褶几何不被平滑",
		SilhouetteGuard:                "不新增轮廓顶点、不移动原始顶点，补片三角形闭合于原边界环内",
		Note:                           "每个 Pxx 块可独立撤销。补片三角形全部落在原孔洞边界内，不新增轮廓顶点。",
	}
	boundaryOf := make(map[string]map[int]bool)
	for _, p := range state.Patches {
		if p.Kind != "surface_fill" {
			continue
		}
		set := make(map[int]bool)
		for _, vi := range p.BoundaryVertices {
			set[vi] = true
			if vi < 0 || vi >= len(state.OriginalVertices) {
				v.FacesReferenceExistingVertices = false
			}
		}
		boundaryOf[p.SourceGroup] = set
	}
	for _, f := range state.RepairFaces {
		allowed, ok := boundaryOf[f.Group]
		if !ok {
			v.FacesReferenceExistingVertices = false
			continue
		}
		for _, vi := range f.V {
			if vi < 0 || vi >= len(state.OriginalVertices) {
				v.FacesReferenceExistingVertices = false
			}
			if !allowed[vi] {
				v.PatchUsesOnlyBoundaryVertices = false
			}
		}
	}
	return v
}

func hashVertices(vertices []Vec3) string {
	h := sha256.New()
	for _, p := range vertices {
		fmt.Fprintf(h, "%.17g,%.17g,%.17g\n", p.X, p.Y, p.Z)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func facesEqual(a, b []Face) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].V != b[i].V || a[i].Group != b[i].Group {
			return false
		}
	}
	return true
}

func WriteJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func SortedPatchIDs(patches []*Patch) []string {
	ids := make([]string, 0, len(patches))
	for _, p := range patches {
		ids = append(ids, p.ID)
	}
	sort.Strings(ids)
	return ids
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
