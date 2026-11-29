package main

import (
	"fmt"
	"math"
	"sort"
)

// AnchorKind classifies scroll annotations.
type AnchorKind int

const (
	AnchorInscription AnchorKind = iota // 题跋 text column
	AnchorSeal                          // 印章 seal impression
	AnchorCrease                        // 折痕 crease line
)

// Anchor binds an annotation to the surface by parameters (U,V).
// After unwrapping, Pos holds the flattened UV position and Frame the
// local, conformalized placement frame (rotation + uniform scale), so
// seals are never sheared into ellipses.
type Anchor struct {
	Kind   AnchorKind
	Label  string
	U, V   float64 // anchor position on the surface
	Size   float64 // nominal size in surface units
	Order  int     // reading order index for inscriptions
	Chart  int     // owning UV chart after unwrap
	Pos    Vec2    // flattened UV position
	Angle  float64 // local frame rotation in the UV plane
	Scale  float64 // uniform local scale (area-preserving)
	Points []Vec2  // crease polylines: flattened vertices
}

// DefaultAnchors builds the annotation set of the demo scroll:
// inscription columns ordered right-to-left (traditional reading),
// seals near inscriptions, and two crease polylines crossing the sheet.
func DefaultAnchors() []*Anchor {
	anchors := []*Anchor{}
	// Inscription columns: reading order 0 is the rightmost column.
	for k := 0; k < 6; k++ {
		u := 0.82 - float64(k)*0.09
		anchors = append(anchors, &Anchor{
			Kind: AnchorInscription, Label: fmt.Sprintf("INSC-%02d", k),
			U: u, V: 0.30, Size: 1.6, Order: k,
		})
	}
	// Seals: square impressions that must stay square after unwrap.
	seals := []struct {
		label string
		u, v  float64
	}{
		{"SEAL-A", 0.86, 0.62}, {"SEAL-B", 0.595, 0.20},
		{"SEAL-C", 0.30, 0.70}, {"SEAL-D", 0.12, 0.40},
	}
	for _, s := range seals {
		anchors = append(anchors, &Anchor{
			Kind: AnchorSeal, Label: s.label, U: s.u, V: s.v, Size: 2.4,
		})
	}
	// Creases: polylines in (u,v) space, stored through anchor Points
	// after mapping; here they are generated in PlaceAnchors.
	anchors = append(anchors, &Anchor{
		Kind: AnchorCrease, Label: "CREASE-1", U: 0.44, V: 0.5, Size: 0,
	})
	anchors = append(anchors, &Anchor{
		Kind: AnchorCrease, Label: "CREASE-2", U: 0.68, V: 0.5, Size: 0,
	})
	return anchors
}

// PlaceAnchors maps every anchor into the flattened UV plane and
// computes a conformal local frame for seals and inscriptions.
func PlaceAnchors(fm *FlatMap, anchors []*Anchor) {
	for _, a := range anchors {
		if a.Kind == AnchorCrease {
			// Crease: vertical polyline across the sheet at fixed U.
			a.Points = nil
			const n = 24
			for k := 0; k <= n; k++ {
				v := 0.06 + 0.88*float64(k)/float64(n)
				wobble := 0.006 * math.Sin(float64(k)*1.7)
				a.Points = append(a.Points, fm.MapPoint(a.U+wobble, v))
			}
			a.Chart = fm.ChartOf(a.U)
			a.Pos = fm.MapPoint(a.U, a.V)
			continue
		}
		a.Chart = fm.ChartOf(a.U)
		a.Pos = fm.MapPoint(a.U, a.V)
		a.Angle, a.Scale = conformalFrame(fm, a.U, a.V)
	}
}

// conformalFrame computes the local Jacobian of the UV map at (u,v)
// and extracts, via polar decomposition, a pure rotation plus a single
// uniform scale. Rendering seals with this frame guarantees they stay
// square/circular and are never stretched into rectangles/ellipses.
func conformalFrame(fm *FlatMap, u, v float64) (angle, scale float64) {
	const h = 1e-4
	// Clamp finite differences away from the seam and borders.
	uu := math.Max(h, math.Min(1-h, u))
	vv := math.Max(h, math.Min(1-h, v))
	pu1 := fm.MapPoint(uu+h, vv)
	pu0 := fm.MapPoint(uu-h, vv)
	pv1 := fm.MapPoint(uu, vv+h)
	pv0 := fm.MapPoint(uu, vv-h)
	// J maps (du,dv) -> dUV.
	j00 := (pu1.X - pu0.X) / (2 * h)
	j01 := (pv1.X - pv0.X) / (2 * h)
	j10 := (pu1.Y - pu0.Y) / (2 * h)
	j11 := (pv1.Y - pv0.Y) / (2 * h)
	// Polar decomposition of 2x2 J: rotation angle from J^T J.
	// For J = R S, angle = atan2(j10 - j01, j00 + j11) when det > 0.
	angle = math.Atan2(j10-j01, j00+j11)
	det := j00*j11 - j01*j10
	if det < 0 {
		det = -det
	}
	// Uniform scale: geometric mean of the Jacobian singular values,
	// normalized by the surface area element so Scale is in UV units
	// per surface unit (1.0 means locally length-preserving).
	e, f, g := fm.Mesh.Surf.Metric(uu, vv)
	paramArea := math.Sqrt(math.Max(e*g-f*f, 1e-18))
	if paramArea < 1e-12 {
		paramArea = 1
	}
	scale = math.Sqrt(det / paramArea)
	if scale < 1e-9 || math.IsNaN(scale) {
		scale = 1
	}
	return angle, scale
}

// CheckTextOrder verifies that inscription columns keep the original
// reading order after unwrapping: on the original surface the columns
// are read right-to-left along u; in the UV plane they must appear in
// strictly matching x order within each chart, and chart 0 (lower u)
// continues chart 1 (higher u) without inversion.
func CheckTextOrder(anchors []*Anchor) []string {
	var insc []*Anchor
	for _, a := range anchors {
		if a.Kind == AnchorInscription {
			insc = append(insc, a)
		}
	}
	byU := append([]*Anchor(nil), insc...)
	sort.Slice(byU, func(i, j int) bool { return byU[i].U > byU[j].U })
	byX := append([]*Anchor(nil), insc...)
	sort.Slice(byX, func(i, j int) bool {
		if byX[i].Chart != byX[j].Chart {
			return byX[i].Chart > byX[j].Chart // chart 1 (higher u) read first
		}
		return byX[i].Pos.X > byX[j].Pos.X
	})
	lines := []string{"[order] inscription reading-order check (right-to-left):"}
	ok := true
	for k := range byU {
		match := byU[k] == byX[k]
		if !match {
			ok = false
		}
		lines = append(lines, fmt.Sprintf(
			"  rank %d: surface(u=%.2f)=%s  uv(x=%.2f,chart=%d)=%s  match=%v",
			k, byU[k].U, byU[k].Label, byX[k].Pos.X, byX[k].Chart, byX[k].Label, match))
	}
	if ok {
		lines = append(lines, "[order] PASS: unwrapped text order matches the original")
	} else {
		lines = append(lines, "[order] FAIL: order mismatch detected")
	}
	return lines
}
