package main

import (
	"fmt"
	"math"
	"sort"
)

// Port has a fixed identity and exact connector location. Routes are never
// snapped to a nearest port; reroute candidates can only move interior waypoints.
type Port struct {
	ID       string
	Position Vec3
	Axis     Vec3 // traversal direction through the connector
}

type RouteRequest struct {
	Cable       string
	From        Port
	To          Port
	Via         []Vec3
	Config      PathConfig
	CableRadius float64
	Clearance   float64
	MaxLength   float64
	MaxReroutes int
}

type RouteResult struct {
	Path              *CablePath
	Collisions        CollisionReport
	RerouteSteps      int
	InitialCollisions int
	OriginalVia       []Vec3
	FinalVia          []Vec3
	PortsLocked       bool
	LengthLimit       float64
}

type candidateScore struct {
	valid      bool
	structural bool
	violation  float64
	length     float64
	radius     float64
	shift      float64
	route      *RouteResult
	anchors    []Vec3
	via        []Vec3
}

func (r RouteRequest) withDefaults() RouteRequest {
	r.Config = r.Config.withDefaults()
	if r.CableRadius <= 0 {
		r.CableRadius = 0.007
	}
	if r.Clearance <= 0 {
		r.Clearance = 0.002
	}
	if r.MaxLength <= 0 {
		r.MaxLength = 1.6
	}
	if r.MaxReroutes <= 0 {
		r.MaxReroutes = 8
	}
	return r
}

func makeAnchors(req RouteRequest, via []Vec3) []Vec3 {
	lead := req.Config.EndpointLead
	anchors := make([]Vec3, 0, len(via)+4)
	anchors = append(anchors, req.From.Position)
	anchors = append(anchors, req.From.Position.Add(req.From.Axis.Normalize().Mul(lead)))
	for _, p := range via {
		anchors = append(anchors, p)
	}
	anchors = append(anchors, req.To.Position.Sub(req.To.Axis.Normalize().Mul(lead)))
	anchors = append(anchors, req.To.Position)
	return anchors
}

// SolveRoute builds a route from the exact named ports, validates connector
// approach, and performs deterministic local waypoint search when the initial
// route collides or violates curvature/length constraints.
func SolveRoute(req RouteRequest, capsules []Capsule, boxes []Box) (*RouteResult, error) {
	req = req.withDefaults()
	if req.From.ID == "" || req.To.ID == "" {
		return nil, fmt.Errorf("both port IDs are required")
	}
	if req.From.ID == req.To.ID {
		return nil, fmt.Errorf("from and to identify the same port %q", req.From.ID)
	}
	if req.From.Axis.Len() < 1e-9 || req.To.Axis.Len() < 1e-9 {
		return nil, fmt.Errorf("port axes must be non-zero")
	}
	if len(req.Via) == 0 {
		return nil, fmt.Errorf("at least one interior waypoint is required")
	}

	original := append([]Vec3(nil), req.Via...)
	current := append([]Vec3(nil), req.Via...)
	best := evaluateCandidate(req, current, capsules, boxes, original)
	if !best.structural {
		return nil, fmt.Errorf("initial route is structurally invalid: %w", bestRouteError(req, current))
	}
	initialCollisions := best.route.Collisions.Collisions
	steps := 0
	for step := 0; step < req.MaxReroutes && !best.valid; step++ {
		next, ok := searchBetterCandidate(req, current, best, capsules, boxes, original)
		if !ok {
			break
		}
		current = next.via
		best = next
		steps++
	}
	if !best.structural {
		return nil, fmt.Errorf("reroute failed to keep a valid connector path")
	}
	if !best.valid {
		return nil, fmt.Errorf("reroute failed: %d collision(s), minimum R %.1f mm, length %.3f m (limit %.3f m)",
			best.route.Collisions.Collisions, best.route.Path.MinRadius*1000,
			best.route.Path.Length, req.MaxLength)
	}
	best.route.RerouteSteps = steps
	best.route.InitialCollisions = initialCollisions
	best.route.FinalVia = append([]Vec3(nil), current...)
	return best.route, nil
}

func bestRouteError(req RouteRequest, via []Vec3) error {
	anchors := makeAnchors(req, via)
	_, err := BuildRoundedPath(anchors, req.Config)
	return err
}

func evaluateCandidate(req RouteRequest, via []Vec3, capsules []Capsule, boxes []Box, original []Vec3) candidateScore {
	anchors := makeAnchors(req, via)
	path, err := BuildRoundedPath(anchors, req.Config)
	if err != nil {
		return candidateScore{structural: false, violation: math.Inf(1), via: append([]Vec3(nil), via...)}
	}
	report := CheckCollisions(path, req.CableRadius, capsules, boxes, req.Clearance)
	result := &RouteResult{
		Path: path, Collisions: report, PortsLocked: true,
		LengthLimit: req.MaxLength,
		OriginalVia: append([]Vec3(nil), original...),
		FinalVia:    append([]Vec3(nil), via...),
	}
	violation := report.Penetration
	structural := true
	if err := ValidateConnectorLock(path, req.From, req.To, req.Config); err != nil {
		structural = false
		violation += 1
	}
	if path.MinRadius+1e-9 < req.Config.MinBendRadius {
		violation += (req.Config.MinBendRadius - path.MinRadius) * 10000
	}
	if path.Length > req.MaxLength {
		violation += (path.Length - req.MaxLength) * 1000
	}
	shift := 0.0
	for i := range via {
		shift += via[i].Distance(original[i])
	}
	return candidateScore{
		valid:      structural && report.Collisions == 0 && path.MinRadius+1e-9 >= req.Config.MinBendRadius && path.Length <= req.MaxLength,
		structural: structural,
		violation:  violation,
		length:     path.Length,
		radius:     path.MinRadius,
		shift:      shift,
		route:      result,
		anchors:    anchors,
		via:        append([]Vec3(nil), via...),
	}
}

func searchBetterCandidate(req RouteRequest, current []Vec3, base candidateScore, capsules []Capsule, boxes []Box, original []Vec3) (candidateScore, bool) {
	offsets := []float64{0.02, 0.04, 0.06, 0.08, 0.10, 0.12}
	directions := []Vec3{
		V(1, 0, 0), V(-1, 0, 0),
		V(0, 1, 0), V(0, -1, 0),
		V(0, 0, 1), V(0, 0, -1),
		V(1, 1, 0).Normalize(), V(1, -1, 0).Normalize(),
		V(-1, 1, 0).Normalize(), V(-1, -1, 0).Normalize(),
		V(1, 0, 1).Normalize(), V(-1, 0, 1).Normalize(),
		V(0, 1, 1).Normalize(), V(0, -1, 1).Normalize(),
	}
	var candidates []candidateScore
	for vi := range current {
		for _, dir := range directions {
			for _, off := range offsets {
				trial := append([]Vec3(nil), current...)
				trial[vi] = trial[vi].Add(dir.Mul(off))
				c := evaluateCandidate(req, trial, capsules, boxes, original)
				if !c.structural {
					continue
				}
				if scoreBetter(c, base) {
					candidates = append(candidates, c)
				}
			}
		}
	}
	if len(candidates) == 0 {
		return candidateScore{}, false
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if !nearlyEqual(a.violation, b.violation) {
			return a.violation < b.violation
		}
		if a.valid != b.valid {
			return a.valid
		}
		if !nearlyEqual(a.radius, b.radius) {
			return a.radius > b.radius
		}
		if !nearlyEqual(a.length, b.length) {
			return a.length < b.length
		}
		return a.shift < b.shift
	})
	return candidates[0], true
}

func scoreBetter(c, base candidateScore) bool {
	if c.valid != base.valid {
		return c.valid
	}
	if !nearlyEqual(c.violation, base.violation) {
		return c.violation < base.violation-1e-12
	}
	if !nearlyEqual(c.radius, base.radius) {
		return c.radius > base.radius
	}
	if !nearlyEqual(c.length, base.length) {
		return c.length < base.length
	}
	return c.shift < base.shift-1e-12
}

func nearlyEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

// ValidateConnectorLock enforces exact port coordinates, axial tangents near
// both connectors, and monotonic advance away from/towards each connector. This
// rejects reverse-bent ("hairpin") approaches and endpoint substitutions.
func ValidateConnectorLock(path *CablePath, from, to Port, cfg PathConfig) error {
	cfg = cfg.withDefaults()
	if path == nil || len(path.Samples) < 2 {
		return fmt.Errorf("empty path")
	}
	first := path.Samples[0]
	last := path.Samples[len(path.Samples)-1]
	if first.P.Distance(from.Position) > 1e-9 {
		return fmt.Errorf("start moved from port %s", from.ID)
	}
	if last.P.Distance(to.Position) > 1e-9 {
		return fmt.Errorf("end moved from port %s", to.ID)
	}
	fromDir := from.Axis.Normalize()
	toDir := to.Axis.Normalize()
	cosLimit := math.Cos(cfg.MaxConnectorAngle)

	startAdvance := -1.0
	for _, s := range path.Samples {
		if s.S > cfg.NearConnectorZone {
			break
		}
		if s.T.Dot(fromDir) < cosLimit {
			return fmt.Errorf("reverse bend near %s at s=%.4f", from.ID, s.S)
		}
		advance := s.P.Sub(from.Position).Dot(fromDir)
		if advance+1e-9 < startAdvance {
			return fmt.Errorf("non-monotonic advance near %s", from.ID)
		}
		startAdvance = advance
	}
	endAdvance := 0.0
	for i := len(path.Samples) - 1; i >= 0; i-- {
		s := path.Samples[i]
		if path.Length-s.S > cfg.NearConnectorZone {
			break
		}
		if s.T.Dot(toDir) < cosLimit {
			return fmt.Errorf("reverse bend near %s at s=%.4f", to.ID, s.S)
		}
		remaining := to.Position.Sub(s.P).Dot(toDir)
		if remaining+1e-9 < endAdvance {
			return fmt.Errorf("non-monotonic advance near %s", to.ID)
		}
		endAdvance = remaining
	}
	return nil
}
