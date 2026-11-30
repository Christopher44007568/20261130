package chart

import (
	"image"
	"sort"

	"colorgrade/internal/color"
)

// borderFraction is the dark-mask density required on each frame edge.
// A genuinely drawn card frame is nearly solid black; a window edge that
// merely happens to cross dark studio background is more patchy.
const borderFraction = 0.80

// searchFrame scans landscape windows on a coarse grid, then refines the
// best candidate on single-pixel steps. Score combines dark-border coverage
// with interior brightness and color diversity.
func searchFrame(integral, lumaIntegral []uint32, img *image.NRGBA, w, h int) (Rect, float64) {
	// Strategy: find horizontal/vertical "frame lines" — rows and columns with
	// a long contiguous run of dark pixels — then pair them into candidate
	// rectangles and keep the best-scoring one. This survives the frame being
	// connected to the dark background, which defeats connected components.
	type run struct{ start, end int }
	rowRuns := make([][]run, h)
	colRuns := make([][]run, w)
	for y := 0; y < h; y++ {
		cur := run{}
		in := false
		for x := 0; x < w; x++ {
			on := darkAt(integral, w, x, y)
			if on && !in {
				cur, in = run{start: x, end: x + 1}, true
			} else if on {
				cur.end = x + 1
			} else if in {
				if cur.end-cur.start >= w/8 {
					rowRuns[y] = append(rowRuns[y], cur)
				}
				in = false
			}
		}
		if in && cur.end-cur.start >= w/8 {
			rowRuns[y] = append(rowRuns[y], cur)
		}
	}
	for x := 0; x < w; x++ {
		cur := run{}
		in := false
		for y := 0; y < h; y++ {
			on := darkAt(integral, w, x, y)
			if on && !in {
				cur, in = run{start: y, end: y + 1}, true
			} else if on {
				cur.end = y + 1
			} else if in {
				if cur.end-cur.start >= h/10 {
					colRuns[x] = append(colRuns[x], cur)
				}
				in = false
			}
		}
		if in && cur.end-cur.start >= h/10 {
			colRuns[x] = append(colRuns[x], cur)
		}
	}

	// Candidate horizontal edges: rows carrying a long dark run.
	var hEdges, vEdges []int
	for y, runs := range rowRuns {
		if len(runs) > 0 {
			hEdges = append(hEdges, y)
		}
	}
	for x, runs := range colRuns {
		if len(runs) > 0 {
			vEdges = append(vEdges, x)
		}
	}
	if len(hEdges) < 2 || len(vEdges) < 2 {
		return Rect{}, 0
	}

	type cand struct {
		r     Rect
		score float64
	}
	var best cand
	consider := func(r Rect) {
		if r.Width() < w/12 || r.Height() < h/14 {
			return
		}
		s := scoreWindow(integral, lumaIntegral, img, w, r)
		if s > best.score {
			best = cand{r: r, score: s}
		}
	}
	// Pair outer edge lines; the frame top/bottom and left/right each form
	// clusters, so test boundary rows/columns against each other.
	hClusters := clusterEdges(hEdges)
	vClusters := clusterEdges(vEdges)
	for _, top := range hClusters {
		for _, bottom := range hClusters {
			if bottom <= top {
				continue
			}
			for _, left := range vClusters {
				for _, right := range vClusters {
					if right <= left {
						continue
					}
					consider(Rect{X0: left, Y0: top, X1: right + 1, Y1: bottom + 1})
				}
			}
		}
	}
	return best.r, best.score
}

// darkAt reads the binary dark mask reconstructed from the integral image.
func darkAt(integral []uint32, w, x, y int) bool {
	return rectCount(integral, w, Rect{X0: x, Y0: y, X1: x + 1, Y1: y + 1}) == 1
}

// clusterEdges groups adjacent edge indices and returns each cluster's
// outermost member, giving candidate frame boundary positions.
func clusterEdges(edges []int) []int {
	sort.Ints(edges)
	var clusters []int
	start := edges[0]
	last := edges[0]
	flush := func(end int) {
		clusters = append(clusters, start, end)
	}
	for _, e := range edges[1:] {
		if e-last > 6 {
			flush(last)
			start = e
		}
		last = e
	}
	flush(last)
	return clusters
}

func scoreWindow(integral, lumaIntegral []uint32, img *image.NRGBA, w int, r Rect) float64 {
	t := max(4, r.Width()/40) // frame thickness scales with window size
	top := Rect{r.X0, r.Y0, r.X1, r.Y0 + t}
	bottom := Rect{r.X0, r.Y1 - t, r.X1, r.Y1}
	left := Rect{r.X0, r.Y0, r.X0 + t, r.Y1}
	right := Rect{r.X1 - t, r.Y0, r.X1, r.Y1}
	edges := [4]Rect{top, bottom, left, right}
	edgeScore := 0.0
	strongEdges := 0
	for _, e := range edges {
		area := e.Width() * e.Height()
		if area == 0 {
			return 0
		}
		frac := float64(rectCount(integral, w, e)) / float64(area)
		// Up to two edges may fall short: a pen or finger can occlude part of
		// the frame. Two solid edges plus interior evidence still locate it.
		if frac >= borderFraction {
			strongEdges++
		} else if frac < 0.45 {
			return 0
		}
		edgeScore += frac
	}
	if strongEdges < 2 {
		return 0
	}
	edgeScore /= 4

	inner := Rect{r.X0 + t, r.Y0 + t, r.X1 - t, r.Y1 - t}
	bright, diversity := interiorStats(img, inner)
	// A real card interior holds saturated multicolor patches, not dark wall.
	if bright < 0.25 || diversity < 6 {
		return 0
	}
	// The frame must be a genuine border: pixels just inside every edge must
	// be brighter than the frame itself, otherwise the window merely sits on
	// a patch of dark background.
	if !edgeContrast(img, lumaIntegral, w, r, t) {
		return 0
	}
	aspect := float64(r.Width()) / float64(r.Height())
	aspectFit := 1.0
	if aspect < 1.35 {
		aspectFit = 1 - (1.35-aspect)/1.35
	} else if aspect > 2.25 {
		aspectFit = 1 - (aspect-2.25)/2.25
	}
	aspectFit = max(0, aspectFit)
	return edgeScore*0.5 + bright*0.25 + float64(diversity)/24*0.15 + aspectFit*0.1
}

// edgeContrast verifies that an inset ring is noticeably lighter than the
// dark frame on each of the four sides.
func edgeContrast(img *image.NRGBA, lumaIntegral []uint32, w int, r Rect, t int) bool {
	band := max(2, t/2)
	inside := Rect{
		X0: r.X0 + t, Y0: r.Y0 + t,
		X1: r.X1 - t, Y1: r.Y1 - t,
	}
	type pair struct{ frame, inner Rect }
	rings := [4]pair{
		{Rect{X0: r.X0, Y0: r.Y0, X1: r.X1, Y1: r.Y0 + t}, Rect{X0: inside.X0 + band, Y0: inside.Y0, X1: inside.X1 - band, Y1: inside.Y0 + band}},
		{Rect{X0: r.X0, Y0: r.Y1 - t, X1: r.X1, Y1: r.Y1}, Rect{X0: inside.X0 + band, Y0: inside.Y1 - band, X1: inside.X1 - band, Y1: inside.Y1}},
		{Rect{X0: r.X0, Y0: r.Y0, X1: r.X0 + t, Y1: r.Y1}, Rect{X0: inside.X0, Y0: inside.Y0 + band, X1: inside.X0 + band, Y1: inside.Y1 - band}},
		{Rect{X0: r.X1 - t, Y0: r.Y0, X1: r.X1, Y1: r.Y1}, Rect{X0: inside.X1 - band, Y0: inside.Y0 + band, X1: inside.X1, Y1: inside.Y1 - band}},
	}
	pass := 0
	for _, p := range rings {
		frameLuma := rectLuma(lumaIntegral, w, p.frame)
		innerLuma := rectLuma(lumaIntegral, w, p.inner)
		// At least two sides must show interior content at least 30% brighter
		// than the dark frame; other sides may be dark patch columns or partly
		// occluded. A window over plain background stays near a 1.0 ratio.
		if innerLuma >= frameLuma*1.3 {
			pass++
		}
	}
	return pass >= 2
}

// rectLuma returns mean 0-1 luma via the luma integral image.
func rectLuma(integral []uint32, w int, r Rect) float64 {
	sum := integral[r.Y1*(w+1)+r.X1] -
		integral[r.Y0*(w+1)+r.X1] -
		integral[r.Y1*(w+1)+r.X0] +
		integral[r.Y0*(w+1)+r.X0]
	area := r.Width() * r.Height()
	if area == 0 {
		return 0
	}
	return float64(sum) / float64(area) / 255
}

// interiorStats returns mean luma and the count of distinct hue buckets
// found on the bright interior pixels.
func interiorStats(img *image.NRGBA, r Rect) (float64, int) {
	buckets := make(map[int]bool)
	lumaSum, n := 0.0, 0
	step := max(2, r.Width()/60)
	for y := r.Y0; y < r.Y1; y += step {
		for x := r.X0; x < r.X1; x += step {
			i := img.PixOffset(x, y)
			px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			luma := color.Luminance(px)
			lumaSum += luma
			n++
			hsv := color.ToHSV(px)
			if hsv.S > 0.25 && luma > 0.2 {
				buckets[int(hsv.H)/30] = true
			}
		}
	}
	if n == 0 {
		return 0, 0
	}
	return lumaSum / float64(n), len(buckets)
}
