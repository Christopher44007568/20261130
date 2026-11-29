package assembly

import "math"

type axisLabelCandidate struct {
	Center Vec2
	Box    Rect
	Order  int
}

func layoutAxisLabels(axes []SceneAxis, items []SceneItem, labels []SceneLabel, viewBox Rect) {
	bounds := labelBounds(viewBox)
	placed := make([]Rect, 0, len(axes))
	for i := range axes {
		axis := &axes[i]
		if axis.Label == "" {
			continue
		}
		w := axisLabelWidth(axis.Label)
		h := 14.0
		candidates := axisLabelCandidates(*axis, w, h)
		best, bestScore := -1, math.Inf(1)
		for j, candidate := range candidates {
			score := scoreAxisLabel(candidate, items, labels, axes, placed, bounds)
			if score < bestScore {
				best, bestScore = j, score
			}
		}
		if best < 0 {
			mid := axis.A.Add(axis.B).Mul(0.5)
			axis.LabelPos = mid
			axis.LabelBox = RectFromCenter(mid, w, h)
			placed = append(placed, axis.LabelBox)
			continue
		}
		axis.LabelPos = candidates[best].Center
		axis.LabelBox = candidates[best].Box
		placed = append(placed, axis.LabelBox)
	}
}

func axisLabelWidth(s string) float64 {
	w := 12.0
	for _, r := range s {
		if r < 128 {
			w += 6.4
		} else {
			w += 10
		}
	}
	return w
}

func axisLabelCandidates(axis SceneAxis, w, h float64) []axisLabelCandidate {
	dir := axis.B.Sub(axis.A)
	length := dir.Len()
	if length < 1e-9 {
		return nil
	}
	dir = dir.Mul(1 / length)
	normal := Vec2{-dir.Y, dir.X}
	extent := math.Abs(normal.X)*w/2 + math.Abs(normal.Y)*h/2
	offsets := []float64{
		extent + 5, -(extent + 5),
		extent + 17, -(extent + 17),
		extent + 32, -(extent + 32),
	}
	positions := []float64{
		0.05, 0.08, 0.12, 0.18, 0.24, 0.30, 0.36, 0.42, 0.50,
		0.58, 0.64, 0.70, 0.76, 0.82, 0.88, 0.92, 0.95,
	}
	out := make([]axisLabelCandidate, 0, len(offsets)*len(positions))
	order := 0
	for _, t := range positions {
		base := axis.A.Add(dir.Mul(length * t))
		for _, offset := range offsets {
			center := base.Add(normal.Mul(offset))
			out = append(out, axisLabelCandidate{
				Center: center,
				Box:    RectFromCenter(center, w, h),
				Order:  order,
			})
			order++
		}
	}
	return out
}

func scoreAxisLabel(c axisLabelCandidate, items []SceneItem, labels []SceneLabel, axes []SceneAxis, placed []Rect, bounds Rect) float64 {
	const (
		outsidePenalty    = 1e12
		partPenalty       = 2.0e8
		labelPenalty      = 3.0e8
		axisLinePenalty   = 3.5e7
		otherLabelPenalty = 4.0e8
	)
	score := 0.0
	if !bounds.ContainsRect(c.Box) {
		score += outsidePenalty
	}
	for _, item := range items {
		if c.Box.IntersectsPolygon(item.Polygon) {
			score += partPenalty
		}
	}
	for _, partLabel := range labels {
		if c.Box.Expand(2).Overlaps(partLabel.Box) {
			score += labelPenalty
		}
	}
	for _, line := range axes {
		if c.Box.IntersectsSegment(line.A, line.B) {
			score += axisLinePenalty
		}
	}
	for _, box := range placed {
		if c.Box.Expand(4).Overlaps(box) {
			score += otherLabelPenalty
		}
	}
	score += float64(c.Order) * 0.01
	return score
}
