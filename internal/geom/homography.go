package geom

import (
	"errors"
	"math"
	"math/rand"
)

// Correspondence maps a point on the tracked plane to an image point.
type Correspondence struct {
	World Vec2
	Image Vec2
}

// Homography is a fitted plane-to-image transform and its quality metrics.
type Homography struct {
	M          Mat3
	Inliers    []int
	InlierMask []bool
	RMSE       float64
}

// FitHomography computes a least-squares DLT from correspondences.
func FitHomography(cs []Correspondence) (Mat3, error) {
	if len(cs) < 4 {
		return Mat3{}, errors.New("at least four correspondences are required")
	}
	tw, _ := normalizer(cs, true)
	ti, _ := normalizer(cs, false)
	tiInv, err := ti.Inverse()
	if err != nil {
		return Mat3{}, err
	}

	// Eight unknown coefficients with h33 fixed to one. Normalising both
	// spaces before this step keeps the normal equations well conditioned.
	var ata [8][8]float64
	var atb [8]float64
	addEquation := func(row [8]float64, rhs float64) {
		for i := 0; i < 8; i++ {
			atb[i] += row[i] * rhs
			for j := 0; j < 8; j++ {
				ata[i][j] += row[i] * row[j]
			}
		}
	}
	for _, c := range cs {
		w := tw.MulVec(c.World)
		p := ti.MulVec(c.Image)
		addEquation([8]float64{w.X, w.Y, 1, 0, 0, 0, -p.X * w.X, -p.X * w.Y}, p.X)
		addEquation([8]float64{0, 0, 0, w.X, w.Y, 1, -p.Y * w.X, -p.Y * w.Y}, p.Y)
	}
	hn, err := solve8(ata, atb)
	if err != nil {
		return Mat3{}, err
	}
	norm := Mat3{
		{hn[0], hn[1], hn[2]},
		{hn[3], hn[4], hn[5]},
		{hn[6], hn[7], 1},
	}
	// p = Ti^-1 * Hn * Tw * x.
	return tiInv.Mul(norm).Mul(tw).Normalize(), nil
}

// FitHomographyRobust rejects isolated bad detections while fitting.
func FitHomographyRobust(cs []Correspondence, threshold float64, iterations int) (Homography, error) {
	if len(cs) < 4 {
		return Homography{}, errors.New("at least four correspondences are required")
	}
	threshold = math.Max(threshold, 0.25)
	if iterations < 32 {
		iterations = 32
	}
	rng := rand.New(rand.NewSource(int64(7919 + len(cs)*101)))
	best := Homography{InlierMask: make([]bool, len(cs))}
	bestCount := 0
	bestCost := math.Inf(1)

	for iter := 0; iter < iterations; iter++ {
		idx := rng.Perm(len(cs))[:4]
		sample := []Correspondence{cs[idx[0]], cs[idx[1]], cs[idx[2]], cs[idx[3]]}
		h, err := FitHomography(sample)
		if err != nil {
			continue
		}
		mask := make([]bool, len(cs))
		count := 0
		cost := 0.0
		for i, c := range cs {
			e := Distance(h.MulVec(c.World), c.Image)
			if e <= threshold {
				mask[i] = true
				count++
				cost += e * e
			}
		}
		if count > bestCount || (count == bestCount && cost < bestCost) {
			bestCount, bestCost, best.InlierMask = count, cost, mask
		}
	}
	if bestCount < 4 {
		return Homography{}, errors.New("homography has fewer than four inliers")
	}
	inliers := make([]Correspondence, 0, bestCount)
	for i, ok := range best.InlierMask {
		if ok {
			inliers = append(inliers, cs[i])
		}
	}
	h, err := FitHomography(inliers)
	if err != nil {
		return Homography{}, err
	}
	// Reclassify after the re-fit. This is a single deterministic refinement;
	// there is no accumulating temporal transform.
	mask := make([]bool, len(cs))
	var sq float64
	count := 0
	for i, c := range cs {
		e := Distance(h.MulVec(c.World), c.Image)
		if e <= threshold {
			mask[i] = true
			count++
			sq += e * e
		}
	}
	if count < 4 {
		return Homography{}, errors.New("refined homography has fewer than four inliers")
	}
	inliers = inliers[:0]
	for i, ok := range mask {
		if ok {
			inliers = append(inliers, cs[i])
		}
	}
	h, err = FitHomography(inliers)
	if err != nil {
		return Homography{}, err
	}
	sq = 0
	for i, ok := range mask {
		if ok {
			e := Distance(h.MulVec(cs[i].World), cs[i].Image)
			sq += e * e
		}
	}
	return Homography{
		M:          h,
		Inliers:    indexSlice(mask),
		InlierMask: mask,
		RMSE:       math.Sqrt(sq / float64(count)),
	}, nil
}

func normalizer(cs []Correspondence, world bool) (Mat3, float64) {
	var cx, cy float64
	for _, c := range cs {
		p := c.Image
		if world {
			p = c.World
		}
		cx += p.X
		cy += p.Y
	}
	cx /= float64(len(cs))
	cy /= float64(len(cs))
	var mean float64
	for _, c := range cs {
		p := c.Image
		if world {
			p = c.World
		}
		mean += math.Hypot(p.X-cx, p.Y-cy)
	}
	mean /= float64(len(cs))
	s := math.Sqrt2 / math.Max(mean, 1e-12)
	m := Mat3{{s, 0, -s * cx}, {0, s, -s * cy}, {0, 0, 1}}
	return m, s
}

func solve8(a [8][8]float64, b [8]float64) ([8]float64, error) {
	var out [8]float64
	for col := 0; col < 8; col++ {
		pivot := col
		for r := col + 1; r < 8; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return out, errors.New("singular normal equations")
		}
		a[col], a[pivot] = a[pivot], a[col]
		b[col], b[pivot] = b[pivot], b[col]
		inv := 1 / a[col][col]
		for c := col; c < 8; c++ {
			a[col][c] *= inv
		}
		b[col] *= inv
		for r := 0; r < 8; r++ {
			if r == col || a[r][col] == 0 {
				continue
			}
			f := a[r][col]
			for c := col; c < 8; c++ {
				a[r][c] -= f * a[col][c]
			}
			b[r] -= f * b[col]
		}
	}
	return b, nil
}

func indexSlice(mask []bool) []int {
	idx := make([]int, 0, len(mask))
	for i, ok := range mask {
		if ok {
			idx = append(idx, i)
		}
	}
	return idx
}
