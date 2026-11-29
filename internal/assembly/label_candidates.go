package assembly

import "math"

type labelCandidate struct {
	Box    Rect
	Anchor Vec2
	Port   Vec2
	Order  int
}

func generateCandidates(p *Part, poly []Vec2, exploded bool, boxW, boxH float64, bounds Rect) []labelCandidate {
	origin := polygonCentroid(poly)
	dirs := 24
	rings := 11
	out := make([]labelCandidate, 0, dirs*rings)
	order := 0
	for ring := 0; ring < rings; ring++ {
		gap := 15 + float64(ring)*31
		for d := 0; d < dirs; d++ {
			a := 2 * math.Pi * float64(d) / float64(dirs)
			dir := Vec2{math.Cos(a), math.Sin(a)}
			edgeDist, ok := rayPolygon(origin, dir, poly)
			if !ok {
				edgeDist = 0
			}
			support := math.Abs(dir.X)*boxW/2 + math.Abs(dir.Y)*boxH/2
			center := origin.Add(dir.Mul(edgeDist + gap + support))
			box := RectFromCenter(center, boxW, boxH)
			anchor := origin.Add(dir.Mul(edgeDist))
			if p.Anchor != nil {
				anchor = p.ToWorld(*p.Anchor, exploded)
			} else if !ok {
				anchor = closestPointOnPolygon(center, poly)
			}
			port := box.NearestPoint(anchor)
			out = append(out, labelCandidate{
				Box: box, Anchor: anchor, Port: port, Order: order,
			})
			order++
		}
	}
	// Edge lanes are a fallback for parts near the crop boundary. They keep
	// callouts usable when radial rings would all leave the view box.
	for d := 0; d < dirs; d++ {
		a := 2 * math.Pi * float64(d) / float64(dirs)
		dir := Vec2{math.Cos(a), math.Sin(a)}
		center := bounds.Center().Add(dir.Mul(math.Max(bounds.W, bounds.H) * 0.48))
		box := RectFromCenter(center, boxW, boxH)
		if !bounds.Expand(-4).ContainsRect(box) {
			continue
		}
		anchor := polygonCentroid(poly)
		if p.Anchor != nil {
			anchor = p.ToWorld(*p.Anchor, exploded)
		}
		port := box.NearestPoint(anchor)
		out = append(out, labelCandidate{
			Box: box, Anchor: anchor, Port: port, Order: order,
		})
		order++
	}
	return out
}

func scoreCandidate(c labelCandidate, p *Part, placed map[string]Rect, items []SceneItem, axes []SceneAxis, bounds Rect) float64 {
	const (
		outsidePenalty = 1e12
		partPenalty    = 2.5e8
		axisPenalty    = 1.2e8
		labelPenalty   = 3.0e8
		anchorPenalty  = 4.0e8
		leaderPart     = 2.0e6
		leaderAxis     = 3.0e5
		leaderLabel    = 7.0e5
	)
	score := 0.0
	if !bounds.ContainsRect(c.Box) {
		score += outsidePenalty
	}
	if c.Box.Contains(c.Anchor) {
		score += anchorPenalty
	}
	nearBox := c.Box.Expand(2)
	for _, item := range items {
		if nearBox.IntersectsPolygon(item.Polygon) {
			score += partPenalty
		}
		if item.PartID != p.ID && segmentIntersectsPolygon(c.Anchor, c.Port, item.Polygon) {
			score += leaderPart
		}
	}
	for _, axis := range axes {
		if c.Box.IntersectsSegment(axis.A, axis.B) {
			score += axisPenalty
		}
		if _, _, ok := segmentIntersection(c.Anchor, c.Port, axis.A, axis.B); ok {
			score += leaderAxis
		}
	}
	for _, other := range placed {
		if c.Box.Expand(4).Overlaps(other) {
			score += labelPenalty
		}
		if other.IntersectsSegment(c.Anchor, c.Port) {
			score += leaderLabel
		}
	}
	length := c.Anchor.Distance(c.Port)
	score += length * 2
	score += float64(c.Order) * 0.001
	return score
}

func findCandidate(candidates []labelCandidate, p *Part, placed map[string]Rect, items []SceneItem, axes []SceneAxis, bounds Rect) (int, float64) {
	best, bestScore := -1, math.Inf(1)
	for i, c := range candidates {
		s := scoreCandidate(c, p, placed, items, axes, bounds)
		if s < bestScore {
			best, bestScore = i, s
		}
	}
	if best < 0 {
		return 0, bestScore
	}
	return best, bestScore
}
