package repair

import (
	"fmt"
	"math"

	"roomcheck/internal/check"
	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

// MaxIterations caps the local-search budget.
const MaxIterations = 200

// MoveStep is the base translation probe length in metres.
const MoveStep = 0.05

// RotStepDeg is the rotation probe in degrees.
const RotStepDeg = 5

// Result describes what the repair pass did.
type Result struct {
	Success     bool              `json:"success"`
	Iterations  int               `json:"iterations"`
	RoomChanged bool              `json:"roomChanged"`
	Before      *check.Report     `json:"before"`
	After       *check.Report     `json:"after"`
	Moves       []Move            `json:"moves"`
	Unresolved  []check.Violation `json:"unresolved,omitempty"`
}

// Move records a single furniture adjustment.
type Move struct {
	FurnitureID string    `json:"furnitureId"`
	From        geom.Vec2 `json:"from"`
	To          geom.Vec2 `json:"to"`
	FromRot     float64   `json:"fromRotDeg"`
	ToRot       float64   `json:"toRotDeg"`
	Reason      string    `json:"reason"`
}

type candidate struct {
	center geom.Vec2
	rot    float64
	cost   float64
	reason string
}

// Run moves movable furniture until blocking conflicts disappear. The room
// polygon is never touched; RoomChanged is always false on success.
func Run(scene *layout.Scene, before *check.Report) *Result {
	originalFingerprint := check.Fingerprint(scene.Room.Polygon)
	res := &Result{Before: before}

	for iter := 0; iter < MaxIterations; iter++ {
		report := check.Run(scene)
		blocking := blockingViolations(report)
		if len(blocking) == 0 {
			res.Success = true
			res.Iterations = iter
			res.After = report
			res.RoomChanged = check.Fingerprint(scene.Room.Polygon) != originalFingerprint
			return res
		}
		move, ok := bestMove(scene, blocking)
		if !ok {
			res.Success = false
			res.Iterations = iter
			res.After = report
			res.Unresolved = blocking
			res.RoomChanged = check.Fingerprint(scene.Room.Polygon) != originalFingerprint
			return res
		}
		f := findFurniture(scene, move.furnitureID)
		res.Moves = append(res.Moves, Move{
			FurnitureID: f.ID,
			From:        f.Center,
			To:          move.center,
			FromRot:     f.RotDeg,
			ToRot:       move.rot,
			Reason:      move.reason,
		})
		f.Center = move.center
		f.RotDeg = move.rot
	}

	report := check.Run(scene)
	res.After = report
	res.Unresolved = blockingViolations(report)
	res.RoomChanged = check.Fingerprint(scene.Room.Polygon) != originalFingerprint
	return res
}

type chosen struct {
	furnitureID string
	center      geom.Vec2
	rot         float64
	cost        float64
	reason      string
}

func bestMove(scene *layout.Scene, violations []check.Violation) (chosen, bool) {
	bestCost := math.Inf(1)
	var best chosen
	for _, v := range violations {
		id := movableFurnitureID(v)
		if id == "" {
			continue
		}
		f := findFurniture(scene, id)
		if f == nil || f.Fixed {
			continue
		}
		for _, cand := range candidates(scene, f, v) {
			if !legal(scene, f, cand) {
				continue
			}
			probe := *f
			probe.Center = cand.center
			probe.RotDeg = cand.rot
			if targetConflictRemains(scene, probe, v) {
				continue
			}
			cand.cost = score(scene, f, cand, v)
			if cand.cost < bestCost {
				bestCost = cand.cost
				best = chosen{furnitureID: f.ID, center: cand.center, rot: cand.rot, cost: cand.cost, reason: string(v.Kind)}
			}
		}
	}
	return best, bestCost < math.Inf(1)
}

func candidates(scene *layout.Scene, f *layout.Furniture, v check.Violation) []candidate {
	var out []candidate
	seen := map[string]bool{}
	add := func(center geom.Vec2, rot float64) {
		if geom.Dist(center, f.Center) < geom.Eps && math.Abs(rot-f.RotDeg) < geom.Eps {
			return
		}
		key := fmt.Sprintf("%.3f:%.3f:%.1f", center.X, center.Y, geom.NormAngleDeg(rot))
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, candidate{center: center, rot: rot})
	}
	push := pushVector(scene, f, v)
	dist := push.Len()
	if dist > geom.Eps {
		step := math.Max(MoveStep, dist)
		dir := push.Norm()
		for _, scale := range []float64{1, 1.5, 2.5} {
			add(f.Center.Add(dir.Scale(step*scale)), f.RotDeg)
		}
	}
	ax, ay := f.OBB().Axes()
	for _, dir := range []geom.Vec2{ax, ax.Scale(-1), ay, ay.Scale(-1),
		geom.V(1, 0), geom.V(-1, 0), geom.V(0, 1), geom.V(0, -1)} {
		for _, mult := range []float64{1, 4, 12, 24} {
			add(f.Center.Add(dir.Scale(MoveStep*mult)), f.RotDeg)
		}
	}
	for _, dr := range []float64{-RotStepDeg, RotStepDeg, -RotStepDeg * 3, RotStepDeg * 3} {
		add(f.Center, f.RotDeg+dr)
	}
	return out
}

func pushVector(scene *layout.Scene, f *layout.Furniture, v check.Violation) geom.Vec2 {
	switch v.Kind {
	case check.KindFurnitureOverlap:
		other := findFurniture(scene, v.ItemB)
		if other == nil || other.ID == f.ID {
			other = findFurniture(scene, v.ItemA)
		}
		if other == nil {
			return geom.Vec2{}
		}
		return geom.Penetration(f.OBB().Polygon(), other.OBB().Polygon())
	case check.KindDoorSweep3D, check.KindDoorSweep2D:
		d := findDoor(scene, v.DoorID)
		if d == nil {
			return geom.Vec2{}
		}
		leaf := d.LeafOBB(v.AngleDeg)
		return geom.Penetration(f.OBB().Polygon(), leaf.Polygon())
	case check.KindOutsideRoom:
		if v.Point == nil {
			return geom.Vec2{}
		}
		room := scene.RoomPolygon()
		nearest := nearestBoundaryPoint(room, *v.Point)
		return nearest.Sub(*v.Point)
	default:
		return geom.Vec2{}
	}
}

func legal(scene *layout.Scene, f *layout.Furniture, c candidate) bool {
	probe := *f
	probe.Center = c.center
	probe.RotDeg = geom.NormAngleDeg(c.rot)
	poly := probe.OBB().Polygon()
	room := scene.RoomPolygon()
	for _, corner := range poly {
		if !room.Contains(corner) {
			return false
		}
	}
	for i := range scene.Furniture {
		other := &scene.Furniture[i]
		if other.ID == f.ID {
			continue
		}
		if geom.Intersects(poly, other.OBB().Polygon()) {
			return false
		}
	}
	return true
}

func score(scene *layout.Scene, f *layout.Furniture, c candidate, v check.Violation) float64 {
	probe := *f
	probe.Center = c.center
	probe.RotDeg = c.rot
	moveDist := geom.Dist(f.Center, c.center)
	rotDelta := math.Abs(geom.NormAngleDeg(c.rot) - geom.NormAngleDeg(f.RotDeg))
	cost := moveDist*10 + rotDelta*0.02
	if targetConflictRemains(scene, probe, v) {
		cost += 1000
	}
	cost += float64(conflictCount(scene, probe))
	return cost
}

// targetConflictRemains checks the specific violation against the moved copy.
func targetConflictRemains(scene *layout.Scene, probe layout.Furniture, v check.Violation) bool {
	poly := probe.OBB().Polygon()
	switch v.Kind {
	case check.KindFurnitureOverlap:
		other := findFurniture(scene, v.ItemB)
		if other == nil || other.ID == probe.ID {
			other = findFurniture(scene, v.ItemA)
		}
		return other != nil && geom.Intersects(poly, other.OBB().Polygon())
	case check.KindDoorSweep3D, check.KindDoorSweep2D:
		d := findDoor(scene, v.DoorID)
		if d == nil {
			return true
		}
		from, to := d.SweepAngles()
		steps := int(math.Ceil(math.Abs(to-from)/check.SampleStepDeg)) + 1
		zOverlap := d.LeafZSpan().Overlaps(probe.ZSpan())
		for k := 0; k <= steps; k++ {
			angle := from + float64(k)*(to-from)/float64(steps)
			if !geom.Intersects(d.LeafOBB(angle).Polygon(), poly) {
				continue
			}
			if (v.Kind == check.KindDoorSweep3D && zOverlap) ||
				(v.Kind == check.KindDoorSweep2D && !zOverlap) {
				return true
			}
		}
		return false
	case check.KindOutsideRoom:
		for _, corner := range poly {
			if !scene.RoomPolygon().Contains(corner) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

// conflictCount scores side effects on the rest of the layout.
func conflictCount(scene *layout.Scene, probe layout.Furniture) int {
	hypothetical := sceneWithProbe(scene, probe.ID, probe)
	report := check.Run(hypothetical)
	return report.BlockCount*100 + report.WarnCount*10
}

func sceneWithProbe(scene *layout.Scene, id string, probe layout.Furniture) *layout.Scene {
	copy := *scene
	copy.Furniture = append([]layout.Furniture(nil), scene.Furniture...)
	for i := range copy.Furniture {
		if copy.Furniture[i].ID == id {
			copy.Furniture[i] = probe
		}
	}
	return &copy
}

func blockingViolations(r *check.Report) []check.Violation {
	var out []check.Violation
	for _, v := range r.Violations {
		if v.Severity == check.SevBlock {
			out = append(out, v)
		}
	}
	return out
}

func movableFurnitureID(v check.Violation) string {
	switch v.Kind {
	case check.KindFurnitureOverlap:
		return v.ItemB
	case check.KindDoorSweep3D, check.KindDoorSweep2D, check.KindOutsideRoom:
		if v.ItemB != "" {
			return v.ItemB
		}
		return v.ItemA
	default:
		return ""
	}
}

func findFurniture(s *layout.Scene, id string) *layout.Furniture {
	for i := range s.Furniture {
		if s.Furniture[i].ID == id {
			return &s.Furniture[i]
		}
	}
	return nil
}

func findDoor(s *layout.Scene, id string) *layout.Door {
	for i := range s.Doors {
		if s.Doors[i].ID == id {
			return &s.Doors[i]
		}
	}
	return nil
}

func nearestBoundaryPoint(room geom.Polygon, p geom.Vec2) geom.Vec2 {
	best := math.Inf(1)
	var bestPoint geom.Vec2
	for _, e := range room.Edges() {
		ab := e[1].Sub(e[0])
		t := geom.Clamp(p.Sub(e[0]).Dot(ab)/ab.Dot(ab), 0, 1)
		q := e[0].Add(ab.Scale(t))
		if d := geom.Dist(p, q); d < best {
			best = d
			bestPoint = q
		}
	}
	return bestPoint
}
