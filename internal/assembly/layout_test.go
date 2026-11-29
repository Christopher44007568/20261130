package assembly

import (
	"path/filepath"
	"testing"
)

func loadGearbox(t *testing.T) *Document {
	t.Helper()
	doc, err := Load(filepath.Join("..", "..", "examples", "gearbox.json"))
	if err != nil {
		t.Fatalf("load example: %v", err)
	}
	return doc
}

func labelsByPart(scene *Scene) map[string]SceneLabel {
	out := make(map[string]SceneLabel, len(scene.Labels))
	for _, label := range scene.Labels {
		out[label.PartID] = label
	}
	return out
}

func itemsByPart(scene *Scene) map[string]SceneItem {
	out := make(map[string]SceneItem, len(scene.Items))
	for _, item := range scene.Items {
		out[item.PartID] = item
	}
	return out
}

func assertCleanLayout(t *testing.T, scene *Scene) {
	t.Helper()
	if len(scene.Warnings) != 0 {
		t.Fatalf("%s layout has warnings: %v", scene.Mode, scene.Warnings)
	}
	items := itemsByPart(scene)
	for _, label := range scene.Labels {
		if !anchorBelongsToPart(label.Anchor, label.PartID, scene.Items) {
			t.Errorf("leader for %s is not anchored to its owner part", label.PartID)
		}
		for _, item := range scene.Items {
			if label.Box.Expand(1).IntersectsPolygon(item.Polygon) {
				t.Errorf("label %s overlaps part %s", label.PartID, item.PartID)
			}
		}
		for _, axis := range scene.Axes {
			if label.Box.IntersectsSegment(axis.A, axis.B) {
				t.Errorf("label %s overlaps axis %s", label.PartID, axis.ID)
			}
		}
		if item, ok := items[label.PartID]; !ok || !RectFromPoints(item.Polygon).Contains(label.Anchor) {
			t.Errorf("label %s points outside its exploded part", label.PartID)
		}
	}
	for i := range scene.Labels {
		for j := 0; j < i; j++ {
			if scene.Labels[i].Box.Expand(1).Overlaps(scene.Labels[j].Box) {
				t.Errorf("labels %s and %s overlap", scene.Labels[j].PartID, scene.Labels[i].PartID)
			}
		}
	}
	bounds := labelBounds(scene.ViewBox)
	for i, axis := range scene.Axes {
		if axis.Label == "" {
			continue
		}
		if !bounds.ContainsRect(axis.LabelBox) {
			t.Errorf("%s: axis label %s is outside the safe area", scene.Mode, axis.ID)
		}
		for _, item := range scene.Items {
			if axis.LabelBox.IntersectsPolygon(item.Polygon) {
				t.Errorf("%s: axis label %s overlaps part %s", scene.Mode, axis.ID, item.PartID)
			}
		}
		for _, label := range scene.Labels {
			if axis.LabelBox.Expand(1).Overlaps(label.Box) {
				t.Errorf("%s: axis label %s overlaps part label %s", scene.Mode, axis.ID, label.PartID)
			}
		}
		for _, other := range scene.Axes {
			if axis.LabelBox.IntersectsSegment(other.A, other.B) {
				t.Errorf("%s: axis label %s overlaps axis %s", scene.Mode, axis.ID, other.ID)
			}
		}
		for j := 0; j < i; j++ {
			if scene.Axes[j].Label != "" && axis.LabelBox.Expand(2).Overlaps(scene.Axes[j].LabelBox) {
				t.Errorf("%s: axis labels %s and %s overlap", scene.Mode, scene.Axes[j].ID, axis.ID)
			}
		}
	}
}

func TestAllViewsRetreatFromPartsAxesAndLabels(t *testing.T) {
	doc := loadGearbox(t)
	for _, mode := range []Mode{ModeAssembled, ModeExploded, ModeDetail} {
		scene := BuildScene(doc, mode)
		assertCleanLayout(t, scene)
	}
}

func TestExplodedAnchorStaysOnMovedOwner(t *testing.T) {
	doc := loadGearbox(t)
	scene := BuildScene(doc, ModeExploded)
	labels := labelsByPart(scene)
	items := itemsByPart(scene)

	for _, id := range []string{"bearing-left", "bearing-right", "gear-out"} {
		label, ok := labels[id]
		if !ok {
			t.Fatalf("missing label for %s", id)
		}
		item := items[id]
		center := polygonCentroid(item.Polygon)
		if label.Anchor.Distance(center) > 120 {
			t.Errorf("anchor for %s did not follow the exploded part: anchor=%+v center=%+v", id, label.Anchor, center)
		}
	}
}

func TestDuplicateNumbersRemainBoundToPartIDs(t *testing.T) {
	doc := loadGearbox(t)
	scene := BuildScene(doc, ModeExploded)
	labels := labelsByPart(scene)

	var fiveIDs []string
	var nineIDs []string
	for _, label := range scene.Labels {
		switch label.Number {
		case "5":
			fiveIDs = append(fiveIDs, label.PartID)
		case "9":
			nineIDs = append(nineIDs, label.PartID)
		}
	}
	if len(fiveIDs) != 3 {
		t.Fatalf("expected three labels numbered 5, got %v", fiveIDs)
	}
	if len(nineIDs) != 4 {
		t.Fatalf("expected four labels numbered 9, got %v", nineIDs)
	}
	for _, id := range append(fiveIDs, nineIDs...) {
		label := labels[id]
		if label.PartID != id {
			t.Fatalf("duplicate number changed owner: label says %s, looked up %s", label.PartID, id)
		}
		if !anchorBelongsToPart(label.Anchor, id, scene.Items) {
			t.Errorf("number %s leader landed on the wrong part instead of %s", label.Number, id)
		}
	}
	if labels["bearing-left"].Anchor == labels["bearing-right"].Anchor {
		t.Fatal("duplicate labels share an anchor, indicating number-based lookup")
	}
}

func TestDetailKeepsOnlySelectedCallouts(t *testing.T) {
	doc := loadGearbox(t)
	scene := BuildScene(doc, ModeDetail)
	if scene.ViewBox != RectFromCenter(doc.Detail.Center, doc.Detail.Width, doc.Detail.Height) {
		t.Fatalf("detail view box is wrong: %+v", scene.ViewBox)
	}
	if len(scene.Labels) != len(doc.Detail.Parts) {
		t.Fatalf("detail has %d labels, want %d", len(scene.Labels), len(doc.Detail.Parts))
	}
	seen := make(map[string]int)
	for _, label := range scene.Labels {
		seen[label.PartID]++
		if !anchorBelongsToPart(label.Anchor, label.PartID, scene.Items) {
			t.Errorf("detail label %s is not anchored to its part", label.PartID)
		}
	}
	for _, id := range doc.Detail.Parts {
		if seen[id] != 1 {
			t.Errorf("detail selected %s but produced %d labels", id, seen[id])
		}
	}
	if seen["bearing-left"] != 1 || seen["bearing-inner"] != 1 {
		t.Fatal("detail lost one of the duplicate-number bearings")
	}
}

func TestExplicitAnchorMovesWithPart(t *testing.T) {
	anchor := Vec2{-20, 5}
	doc := Document{
		Title: "anchor", Width: 400, Height: 300,
		Detail: Detail{Center: Vec2{200, 150}, Width: 200, Height: 150},
		Parts: []Part{{
			ID: "a", Number: "1", Center: Vec2{200, 150},
			Axis: Vec2{1, 0}, Explode: 60, Anchor: &anchor,
			Shape: Shape{Kind: "rect", Width: 40, Height: 30},
		}},
	}
	if err := doc.Validate(); err != nil {
		t.Fatal(err)
	}
	scene := BuildScene(&doc, ModeExploded)
	want := doc.Parts[0].ToWorld(anchor, true)
	got := scene.Labels[0].Anchor
	if got.Distance(want) > 1e-6 {
		t.Fatalf("explicit anchor was not transformed with owner: got %+v want %+v", got, want)
	}
}
