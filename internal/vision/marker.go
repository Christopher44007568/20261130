// Package vision implements standard-library-only marker detection.
package vision

import (
	"image"
	"math"
	"sort"
)

// MarkerCandidate is one detected concentric-ring target.
type MarkerCandidate struct {
	Center     image.Point
	Radius     float64
	Score      float64
	BrightArea int
}

type component struct {
	area               int
	minX, minY         int
	maxX, maxY         int
	sumX, sumY, weight float64
}

// DetectMarkers finds white concentric-ring targets. It uses adaptive luma
// thresholding and connected components, then merges components that belong
// to the same concentric target. No fixed marker position is assumed.
func DetectMarkers(src image.Image) []MarkerCandidate {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return nil
	}
	luma := make([]uint8, w*h)
	hist := [256]int{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			l := int((299*int(r>>8) + 587*int(g>>8) + 114*int(bl>>8)) / 1000)
			luma[y*w+x] = uint8(l)
			hist[l]++
		}
	}
	threshold := otsu(hist, w*h)
	if threshold < 145 {
		threshold = 145
	}
	if threshold > 205 {
		threshold = 205
	}

	bright := make([]bool, w*h)
	for i, v := range luma {
		bright[i] = int(v) >= threshold
	}
	comps := connectedComponents(bright, w, h)
	sort.Slice(comps, func(i, j int) bool { return comps[i].area > comps[j].area })
	if len(comps) > 180 {
		comps = comps[:180]
	}

	parent := make([]int, len(comps))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	union := func(a, c int) {
		ra, rc := find(a), find(c)
		if ra != rc {
			parent[rc] = ra
		}
	}
	for i := range comps {
		ci := comps[i]
		cx, cy := ci.sumX/ci.weight, ci.sumY/ci.weight
		for j := i + 1; j < len(comps); j++ {
			cj := comps[j]
			jx, jy := cj.sumX/cj.weight, cj.sumY/cj.weight
			if math.Hypot(cx-jx, cy-jy) <= 11 {
				union(i, j)
			}
		}
	}
	groups := map[int][]component{}
	for i, c := range comps {
		groups[find(i)] = append(groups[find(i)], c)
	}

	var out []MarkerCandidate
	for _, group := range groups {
		cand, ok := makeCandidate(group)
		if ok {
			out = append(out, cand)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func makeCandidate(group []component) (MarkerCandidate, bool) {
	var area int
	var sumX, sumY, weight float64
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	for _, c := range group {
		area += c.area
		sumX += c.sumX
		sumY += c.sumY
		weight += c.weight
		minX = min(minX, c.minX)
		minY = min(minY, c.minY)
		maxX = max(maxX, c.maxX)
		maxY = max(maxY, c.maxY)
	}
	if weight <= 0 || area < 12 || area > 2000 {
		return MarkerCandidate{}, false
	}
	bw, bh := maxX-minX+1, maxY-minY+1
	if bw < 7 || bh < 7 || bw > 64 || bh > 64 {
		return MarkerCandidate{}, false
	}
	aspect := float64(bw) / float64(bh)
	if aspect < 0.4 || aspect > 2.5 {
		return MarkerCandidate{}, false
	}
	// A ring target contains several components. A single flat white patch
	// is much less likely to be a usable tracking marker.
	if len(group) < 2 && area < 70 {
		return MarkerCandidate{}, false
	}
	score := float64(area) + float64(min(bw, bh))*3
	if min(bw, bh) < 14 {
		score *= 0.7
	}
	return MarkerCandidate{
		// The bounding box is symmetric for a complete concentric target.
		// Pixel centroid is intentionally not used: spokes and reflections
		// are asymmetric and would bias the fitted camera.
		Center:     image.Pt((minX+maxX)/2, (minY+maxY)/2),
		Radius:     float64(max(bw, bh)) * 0.5,
		Score:      score,
		BrightArea: area,
	}, true
}

func connectedComponents(mask []bool, w, h int) []component {
	seen := make([]bool, len(mask))
	var out []component
	queue := make([]int, 0, 64)
	for start := range mask {
		if !mask[start] || seen[start] {
			continue
		}
		seen[start] = true
		queue = queue[:0]
		queue = append(queue, start)
		c := component{minX: w, minY: h, maxX: -1, maxY: -1}
		for head := 0; head < len(queue); head++ {
			p := queue[head]
			x, y := p%w, p/w
			c.area++
			c.sumX += float64(x)
			c.sumY += float64(y)
			c.weight++
			c.minX, c.maxX = min(c.minX, x), max(c.maxX, x)
			c.minY, c.maxY = min(c.minY, y), max(c.maxY, y)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					nx, ny := x+dx, y+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					ni := ny*w + nx
					if mask[ni] && !seen[ni] {
						seen[ni] = true
						queue = append(queue, ni)
					}
				}
			}
		}
		out = append(out, c)
	}
	return out
}

func otsu(hist [256]int, total int) int {
	var sum int
	for i, n := range hist {
		sum += i * n
	}
	var sumB, wB int
	best, bestVar := 0, -1.0
	for t := 0; t < 256; t++ {
		wB += hist[t]
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}
		sumB += t * hist[t]
		mB := float64(sumB) / float64(wB)
		mF := float64(sum-sumB) / float64(wF)
		d := mB - mF
		v := float64(wB) * float64(wF) * d * d
		if v > bestVar {
			bestVar, best = v, t
		}
	}
	return best
}
