package check

import (
	"fmt"
	"math"

	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

// Kind enumerates the conflict categories reported by the checker.
type Kind string

const (
	KindFurnitureOverlap Kind = "furniture_overlap"
	KindDoorSweep2D      Kind = "door_sweep_2d"
	KindDoorSweep3D      Kind = "door_sweep_3d"
	KindRouteClearance   Kind = "route_clearance"
	KindOutsideRoom      Kind = "furniture_outside_room"
	KindDoorSwingOutside Kind = "door_swing_outside_room"
)

// Severity ranks how strongly a conflict blocks acceptance.
type Severity string

const (
	SevBlock Severity = "block"
	SevWarn  Severity = "warn"
)

// Violation describes one detected conflict.
type Violation struct {
	Kind     Kind       `json:"kind"`
	Severity Severity   `json:"severity"`
	DoorID   string     `json:"doorId,omitempty"`
	ItemA    string     `json:"itemA,omitempty"`
	ItemB    string     `json:"itemB,omitempty"`
	AngleDeg float64    `json:"angleDeg,omitempty"`
	Measured float64    `json:"measured,omitempty"`
	Required float64    `json:"required,omitempty"`
	Point    *geom.Vec2 `json:"point,omitempty"`
	Detail   string     `json:"detail,omitempty"`
}

// Report bundles all findings plus summary counters.
type Report struct {
	Violations      []Violation   `json:"violations"`
	RouteResults    []RouteResult `json:"routeResults"`
	BlockCount      int           `json:"blockCount"`
	WarnCount       int           `json:"warnCount"`
	RoomFingerprint string        `json:"roomFingerprint"`
}

// RouteResult records the worst clearance observed along a route.
type RouteResult struct {
	RouteID       string    `json:"routeId"`
	RequiredWidth float64   `json:"requiredWidth"`
	WorstWidth    float64   `json:"worstWidth"`
	WorstAt       geom.Vec2 `json:"worstAt"`
	Pass          bool      `json:"pass"`
}

// SampleStepDeg is the angular resolution of the door sweep sampling.
const SampleStepDeg = 0.5

// Run executes every check against the scene.
func Run(s *layout.Scene) *Report {
	r := &Report{RoomFingerprint: Fingerprint(s.Room.Polygon)}
	r.Violations = append(r.Violations, checkFurnitureBounds(s)...)
	r.Violations = append(r.Violations, checkFurniturePairs(s)...)
	r.Violations = append(r.Violations, checkDoors(s)...)
	r.RouteResults, r.Violations = checkRoutes(s, r.Violations)
	for _, v := range r.Violations {
		switch v.Severity {
		case SevBlock:
			r.BlockCount++
		case SevWarn:
			r.WarnCount++
		}
	}
	return r
}

// Pass reports whether no blocking violations remain.
func (r *Report) Pass() bool { return r.BlockCount == 0 }

func checkFurnitureBounds(s *layout.Scene) []Violation {
	room := s.RoomPolygon()
	var out []Violation
	for i := range s.Furniture {
		f := &s.Furniture[i]
		poly := f.OBB().Polygon()
		for _, c := range poly {
			if !room.Contains(c) {
				out = append(out, Violation{
					Kind:     KindOutsideRoom,
					Severity: SevBlock,
					ItemA:    f.ID,
					Point:    &c,
					Detail:   "furniture corner crosses the room outer contour",
				})
				break
			}
		}
	}
	return out
}

func checkFurniturePairs(s *layout.Scene) []Violation {
	var out []Violation
	for i := 0; i < len(s.Furniture); i++ {
		for j := i + 1; j < len(s.Furniture); j++ {
			a, b := s.Furniture[i], s.Furniture[j]
			if geom.Intersects(a.OBB().Polygon(), b.OBB().Polygon()) {
				out = append(out, Violation{
					Kind:     KindFurnitureOverlap,
					Severity: SevBlock,
					ItemA:    a.ID,
					ItemB:    b.ID,
					Detail:   "2D foot-prints overlap",
				})
			}
		}
	}
	return out
}

func checkDoors(s *layout.Scene) []Violation {
	room := s.RoomPolygon()
	var out []Violation
	for i := range s.Doors {
		d := &s.Doors[i]
		out = append(out, checkDoorInsideRoom(room, d)...)
		out = append(out, checkDoorSweep(s, d)...)
	}
	return out
}

func checkDoorInsideRoom(room geom.Polygon, d *layout.Door) []Violation {
	from, to := d.SweepAngles()
	steps := int(math.Ceil(math.Abs(to-from)/SampleStepDeg)) + 1
	for k := 1; k <= steps; k++ {
		angle := from + float64(k)*(to-from)/float64(steps)
		leaf := d.CenterlineOBB(angle)
		for _, c := range leaf.Corners() {
			if !room.Contains(c) && room.BoundaryDistance(c) > d.Thickness {
				return []Violation{{
					Kind:     KindDoorSwingOutside,
					Severity: SevBlock,
					DoorID:   d.ID,
					AngleDeg: round1(angle),
					Point:    &c,
					Detail:   "door leaf swings outside the room contour",
				}}
			}
		}
	}
	return nil
}

func checkDoorSweep(s *layout.Scene, d *layout.Door) []Violation {
	from, to := d.SweepAngles()
	target := d.TargetAngle()
	stop := target
	if d.SwingCounterClockwise() {
		stop = math.Min(to, target)
	} else {
		stop = math.Max(to, target)
	}
	steps := int(math.Ceil(math.Abs(stop-from)/SampleStepDeg)) + 1
	var out []Violation
	reported2D := map[string]bool{}
	reported3D := map[string]bool{}
	for k := 0; k <= steps; k++ {
		angle := from + float64(k)*(stop-from)/float64(steps)
		leaf := d.LeafOBB(angle)
		leafPoly := leaf.Polygon()
		leafZ := d.LeafZSpan()
		for i := range s.Furniture {
			f := &s.Furniture[i]
			if !geom.Intersects(leafPoly, f.OBB().Polygon()) {
				continue
			}
			if !leafZ.Overlaps(f.ZSpan()) {
				if !reported2D[f.ID] {
					reported2D[f.ID] = true
					out = append(out, Violation{
						Kind:     KindDoorSweep2D,
						Severity: SevWarn,
						DoorID:   d.ID,
						ItemA:    d.ID,
						ItemB:    f.ID,
						AngleDeg: round1(angle),
						Detail:   fmt.Sprintf("plan clash but vertical spans do not overlap (clearance %.2fm)", f.ClearZ),
					})
				}
				continue
			}
			if !reported3D[f.ID] {
				reported3D[f.ID] = true
				out = append(out, Violation{
					Kind:     KindDoorSweep3D,
					Severity: SevBlock,
					DoorID:   d.ID,
					ItemA:    d.ID,
					ItemB:    f.ID,
					AngleDeg: round1(angle),
					Detail:   "door leaf sweeps through furniture volume",
				})
			}
		}
	}
	return out
}

func checkRoutes(s *layout.Scene, existing []Violation) ([]RouteResult, []Violation) {
	results := make([]RouteResult, 0, len(s.Routes))
	out := existing
	for ri := range s.Routes {
		route := &s.Routes[ri]
		samples := sampleRoute(route.Points, 0.1)
		res := RouteResult{RouteID: route.ID, RequiredWidth: route.RequiredW, WorstWidth: math.Inf(1)}
		for _, p := range samples {
			w := routePointWidth(s, p)
			if w < res.WorstWidth {
				res.WorstWidth = w
				res.WorstAt = p
			}
		}
		res.WorstWidth = round3(res.WorstWidth)
		res.Pass = res.WorstWidth >= route.RequiredW-geom.Eps
		if !res.Pass {
			pt := res.WorstAt
			out = append(out, Violation{
				Kind:     KindRouteClearance,
				Severity: SevBlock,
				ItemA:    route.ID,
				Measured: res.WorstWidth,
				Required: route.RequiredW,
				Point:    &pt,
				Detail:   "clear disk diameter along route is below requirement",
			})
		}
		results = append(results, res)
	}
	return results, out
}

func routePointWidth(s *layout.Scene, p geom.Vec2) float64 {
	best := math.Inf(1)
	for i := range s.Furniture {
		best = math.Min(best, geom.DiskClearance(p, s.Furniture[i].OBB()))
	}
	for i := range s.Doors {
		d := &s.Doors[i]
		sector := d.SweepSector()
		best = math.Min(best, sector.PointDistance(p))
	}
	return 2 * best
}

func sampleRoute(points []geom.Vec2, step float64) []geom.Vec2 {
	var out []geom.Vec2
	for i := 0; i+1 < len(points); i++ {
		a, b := points[i], points[i+1]
		length := geom.Dist(a, b)
		n := int(math.Ceil(length / step))
		for k := 0; k < n; k++ {
			out = append(out, a.Add(b.Sub(a).Scale(float64(k)/float64(n))))
		}
	}
	out = append(out, points[len(points)-1])
	return out
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
