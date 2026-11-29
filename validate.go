package main

import "math"

// ErrKind classifies a geometry/topology inconsistency between the imported
// river geometry and the terrain it is overlaid on.
type ErrKind int

const (
	// ErrBackflow: the polyline runs uphill, so rendered flow arrows
	// appear to pour back upstream ("倒灌").
	ErrBackflow ErrKind = iota
	// ErrRidgeCross: the straight line between consecutive vertices
	// crosses terrain higher than both endpoints, i.e. a ridge.
	ErrRidgeCross
)

func (k ErrKind) String() string {
	if k == ErrBackflow {
		return "backflow"
	}
	return "ridge-cross"
}

// SegError pinpoints one detected inconsistency.
type SegError struct {
	SegID int
	Kind  ErrKind
	At    [2]int
}

// ObservedNet holds the "imported" geometry: same topology as the extracted
// network, but vertex positions/directions may have been corrupted, e.g. by a
// bad digitization pass.
type ObservedNet struct {
	Net   *Network
	Cells map[int][][2]int // segment id -> observed polyline
}

// NewObservedNet starts from the correct extracted geometry.
func NewObservedNet(net *Network) *ObservedNet {
	o := &ObservedNet{Net: net, Cells: make(map[int][][2]int)}
	for _, s := range net.Segs {
		cp := make([][2]int, len(s.Cells))
		copy(cp, s.Cells)
		o.Cells[s.ID] = cp
	}
	return o
}

// InjectErrors simulates a flawed import: some segments get digitized in
// reverse (flow appears to run uphill) and some get a lateral offset that
// pushes the line across a ridge. Topology (ids, confluence links) is kept.
// Each corrupted segment is distinct, and reversal targets reaches with a
// real elevation drop so the backflow is unambiguous.
func (o *ObservedNet) InjectErrors(dem *DEM, seed uint64, nReverse, nOffset int) {
	r := &xorshift{s: seed*2654435761 + 1}
	var cands []int
	for _, s := range o.Net.Segs {
		if len(o.Cells[s.ID]) >= 10 {
			cands = append(cands, s.ID)
		}
	}
	for i := len(cands) - 1; i > 0; i-- { // Fisher-Yates shuffle
		j := int(r.next() % uint64(i+1))
		cands[i], cands[j] = cands[j], cands[i]
	}
	span := func(id int) float64 {
		c := o.Cells[id]
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range c {
			e := dem.At(p[0], p[1])
			if e < lo {
				lo = e
			}
			if e > hi {
				hi = e
			}
		}
		return hi - lo
	}
	used := 0
	for i := 0; i < nReverse && used < len(cands); i++ {
		id := cands[used]
		if span(id) < 3 {
			nReverse++ // flat reach: try the next candidate
			used++
			i--
			continue
		}
		used++
		c := o.Cells[id]
		for a, b := 0, len(c)-1; a < b; a, b = a+1, b-1 {
			c[a], c[b] = c[b], c[a]
		}
	}
	// Offset corruption: retry directions until the displaced reach actually
	// crosses a ridge, so the injected error is detectable by construction.
	injected := 0
	for attempt := 0; injected < nOffset && attempt < 60 && used < len(cands); attempt++ {
		id := cands[used]
		c := o.Cells[id]
		ox := 6 + int(r.next()%9)
		oy := 6 + int(r.next()%9)
		if r.next()%2 == 0 {
			ox = -ox
		}
		if r.next()%2 == 0 {
			oy = -oy
		}
		backup := make([][2]int, len(c))
		copy(backup, c)
		lo := len(c) / 4
		hi := len(c) * 3 / 4
		for k := lo; k < hi; k++ {
			nx := clamp(c[k][0]+ox, 1, o.Net.W-2)
			ny := clamp(c[k][1]+oy, 1, o.Net.H-2)
			c[k] = [2]int{nx, ny}
		}
		if crossesRidge(dem, c, 3.0) {
			injected++
			used++
			continue
		}
		copy(c, backup)
		if attempt%8 == 7 {
			used++ // give up on this reach, try the next candidate
		}
	}
}

// crossesRidge reports whether any consecutive pair of the polyline has
// terrain between them rising more than margin above both endpoints.
func crossesRidge(dem *DEM, cells [][2]int, margin float64) bool {
	for i := 0; i+1 < len(cells); i++ {
		a, b := cells[i], cells[i+1]
		ea, eb := dem.At(a[0], a[1]), dem.At(b[0], b[1])
		if linePeak(dem, a, b) > math.Max(ea, eb)+margin {
			return true
		}
	}
	return false
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Validate checks every observed polyline against the DEM and reports
// backflow steps and ridge crossings.
func (o *ObservedNet) Validate(dem *DEM, filled []float64) []SegError {
	const (
		uphillTol   = 0.5 // meters of rise that counts as flowing uphill
		ridgeMargin = 3.0 // meters above both endpoints that counts as a ridge
	)
	var errs []SegError
	for _, s := range o.Net.Segs {
		cells := o.Cells[s.ID]
		for i := 0; i+1 < len(cells); i++ {
			a, b := cells[i], cells[i+1]
			ia, ib := a[1]*dem.W+a[0], b[1]*dem.W+b[0]
			if filled[ib] > filled[ia]+uphillTol {
				errs = append(errs, SegError{s.ID, ErrBackflow, b})
			}
			ea, eb := dem.At(a[0], a[1]), dem.At(b[0], b[1])
			if linePeak(dem, a, b) > math.Max(ea, eb)+ridgeMargin {
				errs = append(errs, SegError{s.ID, ErrRidgeCross, b})
			}
		}
	}
	return errs
}

// linePeak samples the terrain along the segment a->b and returns the highest
// elevation found.
func linePeak(dem *DEM, a, b [2]int) float64 {
	steps := abs(b[0] - a[0])
	if d := abs(b[1] - a[1]); d > steps {
		steps = d
	}
	if steps == 0 {
		return dem.At(a[0], a[1])
	}
	peak := math.Inf(-1)
	for s := 0; s <= steps; s++ {
		t := float64(s) / float64(steps)
		x := int(math.Round(float64(a[0]) + t*float64(b[0]-a[0])))
		y := int(math.Round(float64(a[1]) + t*float64(b[1]-a[1])))
		if e := dem.At(x, y); e > peak {
			peak = e
		}
	}
	return peak
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
