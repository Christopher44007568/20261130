package assembly

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderSVGIsWellFormedAndCarriesOwnerIDs(t *testing.T) {
	doc := loadGearbox(t)
	for _, mode := range []Mode{ModeAssembled, ModeExploded, ModeDetail} {
		scene := BuildScene(doc, mode)
		data := RenderSVG(scene)
		var root struct {
			XMLName xml.Name
		}
		if err := xml.Unmarshal(data, &root); err != nil {
			t.Fatalf("%s SVG is not well formed: %v", mode, err)
		}
		if root.XMLName.Local != "svg" {
			t.Fatalf("%s root element is %q", mode, root.XMLName.Local)
		}
		if !strings.Contains(string(data), `class="label"`) {
			t.Fatalf("%s SVG has no labels", mode)
		}
		if mode == ModeDetail && !strings.Contains(string(data), "局部放大") {
			t.Fatal("detail SVG is missing its view title")
		}
	}
}

func TestSVGLabelAttributesKeepDuplicateOwnersDistinct(t *testing.T) {
	doc := loadGearbox(t)
	data := string(RenderSVG(BuildScene(doc, ModeExploded)))
	dec := xml.NewDecoder(strings.NewReader(data))
	counts := make(map[string]int)
	numbers := make(map[string]string)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "g" {
			continue
		}
		var class, id, number string
		for _, attr := range start.Attr {
			switch attr.Name.Local {
			case "class":
				class = attr.Value
			case "data-part-id":
				id = attr.Value
			case "data-part-number":
				number = attr.Value
			}
		}
		if class == "label" {
			counts[id]++
			numbers[id] = number
		}
	}
	if len(counts) != len(doc.Parts) {
		t.Fatalf("SVG has %d distinct label owners, want %d", len(counts), len(doc.Parts))
	}
	for _, id := range []string{"bearing-left", "bearing-right", "bearing-inner"} {
		if counts[id] != 1 || numbers[id] != "5" {
			t.Errorf("owner %s: count=%d number=%q", id, counts[id], numbers[id])
		}
	}
	for _, id := range []string{"bolt-nw", "bolt-ne", "bolt-sw", "bolt-se"} {
		if counts[id] != 1 || numbers[id] != "9" {
			t.Errorf("owner %s: count=%d number=%q", id, counts[id], numbers[id])
		}
	}
}

func TestExportWritesAllViewsAndReport(t *testing.T) {
	doc := loadGearbox(t)
	dir := t.TempDir()
	result, err := Export(doc, dir)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(result.Files) != 4 {
		t.Fatalf("exported %d files, want 4", len(result.Files))
	}
	for _, name := range []string{"assembled.svg", "exploded.svg", "detail.svg", "layout.json"} {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("missing %s: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("%s is empty", name)
		}
	}
	report, err := os.ReadFile(filepath.Join(dir, "layout.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Views map[string]struct {
			Labels []struct {
				PartID string `json:"part_id"`
				Number string `json:"number"`
			} `json:"labels"`
		} `json:"views"`
	}
	if err := json.Unmarshal(report, &parsed); err != nil {
		t.Fatalf("layout report is not valid JSON: %v", err)
	}
	if len(parsed.Views) != 3 {
		t.Fatalf("layout report has %d views, want 3", len(parsed.Views))
	}
	if !strings.Contains(string(report), `"part_id": "bearing-left"`) {
		t.Fatal("layout report does not expose stable label ownership")
	}
}
