package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	input := flag.String("input", "", "input Wavefront OBJ (default: testdata/drapery.obj)")
	outDir := flag.String("out", "artifacts/demo", "output directory")
	undo := flag.String("undo", "", "comma-separated patch IDs to revert, or all")
	width := flag.Int("width", 960, "render width")
	height := flag.Int("height", 720, "render height")
	nowFlag := flag.String("now", "", "RFC3339 timestamp for reproducible output")
	flag.Parse()

	now := time.Now().UTC().Format(time.RFC3339)
	if *nowFlag != "" {
		now = *nowFlag
	}
	inputPath, inputKind, m, err := loadInput(*input)
	if err != nil {
		fail(err)
	}
	undoIDs, undoSet, err := parseUndo(*undo)
	if err != nil {
		fail(err)
	}
	state, err := BuildRepair(m, RepairOptions{UndoIDs: undoSet, Now: now})
	if err != nil {
		fail(err)
	}
	if err := validateUndoIDs(state, undoIDs); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fail(err)
	}
	prov := BuildProvenance(m, state, inputKind, inputPath, now)
	if !prov.Verification.OriginalVerticesUnmodified ||
		!prov.Verification.OriginalFacesUnmodified ||
		!prov.Verification.PatchUsesOnlyBoundaryVertices ||
		!prov.Verification.FacesReferenceExistingVertices ||
		prov.Verification.PatchVerticesOutsideScanBounds != 0 {
		fail(fmt.Errorf("repair verification failed: %+v", prov.Verification))
	}
	if err := WriteOBJ(filepath.Join(*outDir, "original_scan.obj"), state.OriginalVertices, state.SourceFaces); err != nil {
		fail(err)
	}
	if err := WriteOBJ(filepath.Join(*outDir, "repaired.obj"), state.OriginalVertices, state.FinalFaces); err != nil {
		fail(err)
	}
	if err := WriteJSON(filepath.Join(*outDir, "boundaries.json"), state.Boundaries); err != nil {
		fail(err)
	}
	if err := WriteJSON(filepath.Join(*outDir, "components.json"), state.Components); err != nil {
		fail(err)
	}
	if err := WriteJSON(filepath.Join(*outDir, "provenance.json"), prov); err != nil {
		fail(err)
	}
	if err := RenderImages(*outDir, m, state, *width, *height); err != nil {
		fail(err)
	}
	if err := WriteReport(filepath.Join(*outDir, "index.html"), prov, undoIDs); err != nil {
		fail(err)
	}
	fmt.Printf("input:   %s (%s)\n", inputPath, inputKind)
	fmt.Printf("output:  %s\n", *outDir)
	fmt.Printf("mesh:    %d vertices, %d -> %d faces\n", len(state.OriginalVertices), len(state.SourceFaces), len(state.FinalFaces))
	fmt.Printf("defects: %d boundaries, %d components, %d patches\n", len(state.Boundaries), len(state.Components), len(state.Patches))
	fmt.Printf("guard:   vertex_hash=%s silhouette_delta=%.0f\n", prov.Original.VertexHash[:16], prov.Verification.PatchSilhouetteDelta)
}

func loadInput(path string) (string, string, *Mesh, error) {
	if path == "" {
		if _, err := os.Stat("testdata/drapery.obj"); err == nil {
			path = "testdata/drapery.obj"
		} else if _, err := os.Stat("artifacts/demo/original_scan.obj"); err == nil {
			path = "artifacts/demo/original_scan.obj"
		} else {
			return "", "generated_demo", generateDemoMesh(), nil
		}
	}
	m, err := LoadOBJ(path)
	if err != nil {
		return path, "", nil, fmt.Errorf("load %s: %w", path, err)
	}
	return path, "wavefront_obj", m, nil
}

func parseUndo(raw string) ([]string, map[string]bool, error) {
	set := make(map[string]bool)
	if strings.TrimSpace(raw) == "" {
		return nil, set, nil
	}
	ids := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		id := strings.ToUpper(strings.TrimSpace(part))
		if id == "" {
			continue
		}
		set[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, set, fmt.Errorf("-undo contains no patch ID")
	}
	sort.Strings(ids)
	return ids, set, nil
}

func validateUndoIDs(state *RepairState, ids []string) error {
	valid := make(map[string]bool)
	valid["ALL"] = true
	for _, p := range state.Patches {
		valid[p.ID] = true
	}
	for _, id := range ids {
		if !valid[id] {
			return fmt.Errorf("unknown patch ID %s (available: %s)", id, strings.Join(SortedPatchIDs(state.Patches), ", "))
		}
	}
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "sculptrepair:", err)
	os.Exit(1)
}
