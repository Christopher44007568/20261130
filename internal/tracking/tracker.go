// Package tracking fits a camera to detected planar markers and keeps the
// pose stable through short occlusions without accumulating frame-to-frame
// transforms.
package tracking

import (
	"errors"
	"image"
	"math"
	"sort"

	"tracker/internal/camera"
	"tracker/internal/geom"
	"tracker/internal/vision"
)

// Config controls tracking and shot-cut detection.
type Config struct {
	Layout               []WorldMarker
	Intrinsics           camera.Intrinsics
	CutHistogramDistance float64
	CutPixelDistance     float64
	AssociationRadius    float64
}

// DefaultConfig returns parameters tuned for 640x480 plates.
func DefaultConfig() Config {
	return Config{
		Layout:               DefaultLayout(),
		Intrinsics:           camera.DefaultIntrinsics(),
		CutHistogramDistance: 0.20,
		CutPixelDistance:     38,
		AssociationRadius:    31,
	}
}

// Observation is a marker's state in one rendered frame.
type Observation struct {
	ID       int
	Label    string
	Center   geom.Vec2
	Radius   float64
	Visible  bool
	Inlier   bool
	Residual float64
}

// Snapshot is the immutable result of processing one frame.
type Snapshot struct {
	Frame       int
	Shot        int
	Cut         bool
	Initialized bool
	H           geom.Mat3
	Pose        camera.Pose
	Markers     []Observation
	Candidates  []vision.MarkerCandidate
	Visible     int
	RMSE        float64
}

type state struct {
	frame       int
	shot        int
	initialized bool
	h           geom.Mat3
	velocity    geom.Mat3
	sinceFit    int
	prevSig     [64]float64
	hasSig      bool
	visible     []bool
	inlier      []bool
	radius      []float64
	residual    []float64
}

// Tracker owns all temporal state. A cut replaces that state atomically.
type Tracker struct {
	cfg   Config
	state state
}

// New creates a tracker with a defensive copy of the marker layout.
func New(cfg Config) (*Tracker, error) {
	if len(cfg.Layout) < 4 {
		return nil, errors.New("at least four world markers are required")
	}
	if cfg.AssociationRadius <= 0 {
		cfg.AssociationRadius = 31
	}
	if cfg.CutPixelDistance <= 0 {
		cfg.CutPixelDistance = 38
	}
	if cfg.CutHistogramDistance <= 0 {
		cfg.CutHistogramDistance = 0.20
	}
	cfg.Layout = append([]WorldMarker(nil), cfg.Layout...)
	n := len(cfg.Layout)
	return &Tracker{cfg: cfg, state: state{
		frame:    -1,
		visible:  make([]bool, n),
		inlier:   make([]bool, n),
		radius:   make([]float64, n),
		residual: make([]float64, n),
	}}, nil
}

// Process consumes one plate image and returns the fitted virtual camera.
func (t *Tracker) Process(img image.Image) Snapshot {
	t.state.frame++
	sig := imageSignature(img)
	candidates := vision.DetectMarkers(img)
	cut := false
	if t.state.hasSig {
		cut = histogramDistance(t.state.prevSig, sig) > t.cfg.CutHistogramDistance
	}
	if t.state.initialized && !cut && geometricBreak(t.cfg, t.state.h, candidates, t.cfg.CutPixelDistance) {
		cut = true
	}
	if cut {
		t.resetShot()
	}
	t.state.prevSig, t.state.hasSig = sig, true

	snap := Snapshot{Frame: t.state.frame, Shot: t.state.shot, Cut: cut}
	snap.Candidates = candidates
	if !t.state.initialized {
		// A failed initialization is not a new cut. Keep the current shot
		// alive and retry until enough markers become visible again.
		if t.initialize(candidates) {
			snap.Initialized = true
		}
	} else {
		t.update(candidates)
		snap.Initialized = true
	}
	if !snap.Initialized {
		return snap
	}
	snap.H = t.state.h
	pose, err := camera.FromHomography(t.state.h, t.cfg.Intrinsics)
	if err == nil {
		snap.Pose = pose
	}
	snap.Markers, snap.Visible, snap.RMSE = t.observations()
	return snap
}

func (t *Tracker) resetShot() {
	t.state = state{
		frame:    t.state.frame,
		shot:     t.state.shot + 1,
		prevSig:  t.state.prevSig,
		hasSig:   t.state.hasSig,
		visible:  make([]bool, len(t.cfg.Layout)),
		inlier:   make([]bool, len(t.cfg.Layout)),
		radius:   make([]float64, len(t.cfg.Layout)),
		residual: make([]float64, len(t.cfg.Layout)),
	}
}

func (t *Tracker) precisionH() geom.Mat3 {
	h := t.state.h
	if t.state.sinceFit > 0 {
		pred := h
		v := t.state.velocity
		for i := 0; i < t.state.sinceFit; i++ {
			pred = geom.Add(pred, v)
			v = v.Scale(0.92)
		}
		h = pred
	}
	if math.Abs(h[2][2]) > 1e-10 {
		h = h.Scale(1 / h[2][2])
	}
	return h
}

type match struct {
	marker int
	cand   int
	dist   float64
}

func (t *Tracker) initialize(cands []vision.MarkerCandidate) bool {
	if len(cands) < 4 {
		return false
	}
	chosen := append([]vision.MarkerCandidate(nil), cands...)
	sort.Slice(chosen, func(i, j int) bool { return chosen[i].Score > chosen[j].Score })
	if len(chosen) > len(t.cfg.Layout) {
		chosen = chosen[:len(t.cfg.Layout)]
	}

	var best *geom.Homography
	var bestCS []geom.Correspondence
	var bestMarkers []int
	forEachSubset(len(t.cfg.Layout), len(chosen), func(members []bool) {
		cs, markerForCS, ok := t.orderInitial(chosen, members)
		if !ok {
			return
		}
		fit, err := geom.FitHomographyRobust(cs, 4.8, 180)
		if err != nil || len(fit.Inliers) < len(cs)-1 || len(fit.Inliers) < 4 {
			return
		}
		if best == nil || len(fit.Inliers) > len(best.Inliers) ||
			(len(fit.Inliers) == len(best.Inliers) && fit.RMSE < best.RMSE) {
			copyFit := fit
			best = &copyFit
			bestCS = cs
			bestMarkers = markerForCS
		}
	})
	if best == nil {
		return false
	}
	t.state.initialized = true
	t.state.h = best.M
	t.state.velocity = geom.Mat3{}
	t.state.sinceFit = 0
	t.state.visible = make([]bool, len(t.cfg.Layout))
	t.state.inlier = make([]bool, len(t.cfg.Layout))
	t.state.radius = make([]float64, len(t.cfg.Layout))
	t.state.residual = make([]float64, len(t.cfg.Layout))
	for i := range bestCS {
		mi := bestMarkers[i]
		t.state.visible[mi] = true
		if i < len(best.InlierMask) && best.InlierMask[i] {
			t.state.inlier[mi] = true
			t.state.residual[mi] = geom.Distance(best.M.MulVec(bestCS[i].World), bestCS[i].Image)
			bestRadius := 12.0
			bestDistance := math.Inf(1)
			for _, c := range chosen {
				d := geom.Distance(bestCS[i].Image, geom.Vec2{X: float64(c.Center.X), Y: float64(c.Center.Y)})
				if d < bestDistance {
					bestDistance = d
					bestRadius = c.Radius
				}
			}
			t.state.radius[mi] = bestRadius
		}
	}
	return true
}

func (t *Tracker) orderInitial(chosen []vision.MarkerCandidate, members []bool) ([]geom.Correspondence, []int, bool) {
	sorted := append([]vision.MarkerCandidate(nil), chosen...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Center.Y != sorted[j].Center.Y {
			return sorted[i].Center.Y < sorted[j].Center.Y
		}
		return sorted[i].Center.X < sorted[j].Center.X
	})
	var cs []geom.Correspondence
	var markerForCS []int
	cursor := 0
	for _, row := range Rows(t.cfg.Layout) {
		var active []int
		for _, mi := range row {
			if members[mi] {
				active = append(active, mi)
			}
		}
		if len(active) == 0 {
			continue
		}
		if cursor+len(active) > len(sorted) {
			return nil, nil, false
		}
		part := append([]vision.MarkerCandidate(nil), sorted[cursor:cursor+len(active)]...)
		cursor += len(active)
		sort.Slice(part, func(i, j int) bool { return part[i].Center.X < part[j].Center.X })
		for i, mi := range active {
			m := t.cfg.Layout[mi]
			cs = append(cs, geom.Correspondence{
				World: m.World,
				Image: geom.Vec2{X: float64(part[i].Center.X), Y: float64(part[i].Center.Y)},
			})
			markerForCS = append(markerForCS, mi)
		}
	}
	return cs, markerForCS, cursor == len(sorted)
}

func forEachSubset(n, k int, fn func([]bool)) {
	if k < 0 || k > n {
		return
	}
	mask := make([]bool, n)
	var walk func(int, int)
	walk = func(pos, left int) {
		if left == 0 {
			fn(mask)
			return
		}
		if n-pos < left {
			return
		}
		for i := pos; i <= n-left; i++ {
			mask[i] = true
			walk(i+1, left-1)
			mask[i] = false
		}
	}
	walk(0, k)
}

func (t *Tracker) update(cands []vision.MarkerCandidate) {
	predH := t.precisionH()
	pred := make([]geom.Vec2, len(t.cfg.Layout))
	for i, m := range t.cfg.Layout {
		pred[i] = predH.MulVec(m.World)
	}
	matches := associate(pred, cands, t.cfg.AssociationRadius)
	matches = gateByMotion(matches)
	if len(matches) < 4 {
		t.state.sinceFit++
		t.state.visible = make([]bool, len(t.cfg.Layout))
		t.state.inlier = make([]bool, len(t.cfg.Layout))
		t.state.radius = make([]float64, len(t.cfg.Layout))
		t.state.residual = make([]float64, len(t.cfg.Layout))
		for _, m := range matches {
			t.state.visible[m.marker] = true
			t.state.radius[m.marker] = cands[m.cand].Radius
			t.state.residual[m.marker] = m.dist
		}
		return
	}

	cs := make([]geom.Correspondence, 0, len(matches))
	for _, m := range matches {
		cs = append(cs, geom.Correspondence{
			World: t.cfg.Layout[m.marker].World,
			Image: geom.Vec2{X: float64(cands[m.cand].Center.X), Y: float64(cands[m.cand].Center.Y)},
		})
	}
	// A partially occluded ring has a biased centroid. The previous pose is
	// already a strong prior, so keep the per-frame inlier gate tight and let
	// robust fitting discard that biased observation instead of bending the
	// whole camera.
	fit, err := geom.FitHomographyRobust(cs, 2.5, 180)
	if err != nil || len(fit.Inliers) < 4 {
		t.state.sinceFit++
		t.recordMatches(matches, cands, nil)
		return
	}
	oldH := t.state.h.Normalize()
	newH := fit.M.Normalize()
	delta := geom.Sub(newH, oldH)
	t.state.velocity = geom.Add(t.state.velocity.Scale(0.55), delta.Scale(0.45))
	t.state.h = newH
	t.state.sinceFit = 0
	t.recordMatches(matches, cands, fit.InlierMask)
}

func (t *Tracker) recordMatches(matches []match, cands []vision.MarkerCandidate, inliers []bool) {
	t.state.visible = make([]bool, len(t.cfg.Layout))
	t.state.inlier = make([]bool, len(t.cfg.Layout))
	t.state.radius = make([]float64, len(t.cfg.Layout))
	t.state.residual = make([]float64, len(t.cfg.Layout))
	for i, m := range matches {
		t.state.visible[m.marker] = true
		t.state.radius[m.marker] = cands[m.cand].Radius
		t.state.residual[m.marker] = m.dist
		if inliers != nil {
			t.state.inlier[m.marker] = inliers[i]
		}
	}
}

func associate(pred []geom.Vec2, cands []vision.MarkerCandidate, maxDist float64) []match {
	var pairs []match
	for mi, p := range pred {
		if math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			continue
		}
		for ci, c := range cands {
			d := geom.Distance(p, geom.Vec2{X: float64(c.Center.X), Y: float64(c.Center.Y)})
			if d <= maxDist {
				pairs = append(pairs, match{marker: mi, cand: ci, dist: d})
			}
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].dist < pairs[j].dist })
	usedM := make([]bool, len(pred))
	usedC := make([]bool, len(cands))
	out := make([]match, 0, len(pred))
	for _, p := range pairs {
		if usedM[p.marker] || usedC[p.cand] {
			continue
		}
		usedM[p.marker], usedC[p.cand] = true, true
		out = append(out, p)
	}
	return out
}

// gateByMotion rejects centroids that jumped relative to the rest of the
// constellation. This is what prevents a partially covered ring (whose
// visible crescent has a biased centroid) from bending the fitted camera.
func gateByMotion(matches []match) []match {
	if len(matches) < 6 {
		return matches
	}
	d := make([]float64, len(matches))
	for i, m := range matches {
		d[i] = m.dist
	}
	sort.Float64s(d)
	median := d[len(d)/2]
	limit := math.Max(3.0, median*2+1.0)
	out := make([]match, 0, len(matches))
	for _, m := range matches {
		if m.dist <= limit {
			out = append(out, m)
		}
	}
	if len(out) < 4 {
		return matches
	}
	return out
}

func (t *Tracker) observations() ([]Observation, int, float64) {
	h := t.precisionH()
	out := make([]Observation, len(t.cfg.Layout))
	visible := 0
	var sq float64
	for i, m := range t.cfg.Layout {
		p := h.MulVec(m.World)
		inlier := t.state.inlier[i]
		if inlier {
			visible++
			sq += t.state.residual[i] * t.state.residual[i]
		}
		radius := t.state.radius[i]
		if radius <= 0 {
			radius = 12
		}
		out[i] = Observation{
			ID:       m.ID,
			Label:    m.Label,
			Center:   p,
			Radius:   radius,
			Visible:  t.state.visible[i],
			Inlier:   inlier,
			Residual: t.state.residual[i],
		}
	}
	rmse := 0.0
	if visible > 0 {
		rmse = math.Sqrt(sq / float64(visible))
	}
	return out, visible, rmse
}
