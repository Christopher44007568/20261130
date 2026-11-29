package assembly

import (
	"fmt"
	"sort"
)

type labelWork struct {
	part       *Part
	item       SceneItem
	candidates []labelCandidate
	chosen     int
}

func layoutLabels(parts []*Part, items []SceneItem, axes []SceneAxis, viewBox Rect, exploded bool) ([]SceneLabel, []string) {
	bounds := labelBounds(viewBox)
	itemsByID := make(map[string]SceneItem, len(items))
	for _, item := range items {
		itemsByID[item.PartID] = item
	}

	work := make([]*labelWork, 0, len(parts))
	var warnings []string
	for _, p := range parts {
		item, ok := itemsByID[p.ID]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("label for %s omitted: part is outside the view", p.ID))
			continue
		}
		w, h := labelSize(p)
		wc := &labelWork{
			part: p, item: item,
		}
		wc.candidates = generateCandidates(p, item.Polygon, exploded, w, h, bounds)
		if len(wc.candidates) == 0 {
			center := item.Polygon[0]
			box := RectFromCenter(center, w, h)
			wc.candidates = []labelCandidate{{
				Box: box, Anchor: polygonCentroid(item.Polygon),
				Port: box.NearestPoint(polygonCentroid(item.Polygon)),
			}}
		}
		work = append(work, wc)
	}

	placement := append([]*labelWork(nil), work...)
	sort.SliceStable(placement, func(i, j int) bool {
		ai := RectFromPoints(placement[i].item.Polygon)
		aj := RectFromPoints(placement[j].item.Polygon)
		return ai.W*ai.H > aj.W*aj.H
	})

	placed := make(map[string]Rect, len(work))
	for _, wc := range placement {
		best, _ := findCandidate(wc.candidates, wc.part, placed, items, axes, bounds)
		wc.chosen = best
		placed[wc.part.ID] = wc.candidates[best].Box
	}

	// Iterative relaxation lets early labels move after later labels claim the
	// good lanes. It is deterministic and cheap for drawing-sized assemblies.
	for pass := 0; pass < 12; pass++ {
		changed := false
		for _, wc := range placement {
			others := make(map[string]Rect, len(placed)-1)
			for id, box := range placed {
				if id != wc.part.ID {
					others[id] = box
				}
			}
			current := wc.candidates[wc.chosen]
			currentScore := scoreCandidate(current, wc.part, others, items, axes, bounds)
			best, _ := findCandidate(wc.candidates, wc.part, others, items, axes, bounds)
			candidate := wc.candidates[best]
			if scoreCandidate(candidate, wc.part, others, items, axes, bounds) < currentScore-1e-6 {
				wc.chosen = best
				placed[wc.part.ID] = candidate.Box
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	labels := make([]SceneLabel, 0, len(work))
	for _, wc := range work {
		c := wc.candidates[wc.chosen]
		labels = append(labels, SceneLabel{
			PartID: wc.part.ID, Number: wc.part.Number, Text: labelText(wc.part),
			Name: wc.part.Name, Box: c.Box, Anchor: c.Anchor, Port: c.Port,
			Leader: []Vec2{c.Anchor, c.Port}, Candidate: wc.chosen,
			OwnerBounds: RectFromPoints(wc.item.Polygon),
		})
	}
	warnings = append(warnings, lintLabels(labels, items, axes, bounds)...)
	return labels, warnings
}

func labelBounds(viewBox Rect) Rect {
	top := 58.0
	side := 18.0
	bottom := 18.0
	if viewBox.H < 240 {
		top = 8
	}
	r := Rect{
		X: viewBox.X + side,
		Y: viewBox.Y + top,
		W: viewBox.W - 2*side,
		H: viewBox.H - top - bottom,
	}
	if r.W <= 40 || r.H <= 40 {
		return viewBox
	}
	return r
}

func lintLabels(labels []SceneLabel, items []SceneItem, axes []SceneAxis, bounds Rect) []string {
	var warnings []string
	for i, label := range labels {
		if !bounds.ContainsRect(label.Box) {
			warnings = append(warnings, fmt.Sprintf("label %s falls outside the safe label area", label.PartID))
		}
		for _, item := range items {
			if label.Box.Expand(1).IntersectsPolygon(item.Polygon) {
				warnings = append(warnings, fmt.Sprintf("label %s overlaps part %s", label.PartID, item.PartID))
			}
		}
		for _, axis := range axes {
			if label.Box.IntersectsSegment(axis.A, axis.B) {
				warnings = append(warnings, fmt.Sprintf("label %s overlaps axis %s", label.PartID, axis.ID))
			}
		}
		for j := 0; j < i; j++ {
			if label.Box.Expand(2).Overlaps(labels[j].Box) {
				warnings = append(warnings, fmt.Sprintf("labels %s and %s overlap", labels[j].PartID, label.PartID))
			}
		}
		if !anchorBelongsToPart(label.Anchor, label.PartID, items) {
			warnings = append(warnings, fmt.Sprintf("leader anchor %s does not touch its owner part", label.PartID))
		}
	}
	return warnings
}

func anchorBelongsToPart(anchor Vec2, partID string, items []SceneItem) bool {
	for _, item := range items {
		if item.PartID != partID {
			continue
		}
		if pointInPolygon(anchor, item.Polygon) {
			return true
		}
		for i := range item.Polygon {
			if pointSegmentDistance(anchor, item.Polygon[i], item.Polygon[(i+1)%len(item.Polygon)]) < 0.05 {
				return true
			}
		}
	}
	return false
}
