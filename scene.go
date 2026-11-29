package main

import "math"

type ObstacleKind string

const (
	ObstacleCircle    ObstacleKind = "circle"
	ObstacleRectangle ObstacleKind = "rectangle"
)

type Obstacle struct {
	Kind         ObstacleKind `json:"kind"`
	Name         string       `json:"name"`
	Center       Point        `json:"center,omitempty"`
	Radius       float64      `json:"radius,omitempty"`
	Bounds       Rect         `json:"bounds,omitempty"`
	HazardRadius float64      `json:"hazardRadius,omitempty"`
	HazardBounds Rect         `json:"hazardBounds,omitempty"`
}

type ObstacleReport struct {
	Kind         ObstacleKind `json:"kind"`
	Name         string       `json:"name"`
	Center       *Point       `json:"center,omitempty"`
	Radius       *float64     `json:"radius,omitempty"`
	Bounds       *Rect        `json:"bounds,omitempty"`
	HazardRadius *float64     `json:"hazardRadius,omitempty"`
	HazardBounds *Rect        `json:"hazardBounds,omitempty"`
}

type TargetSpec struct {
	Name      string  `json:"name"`
	Position  Point   `json:"position"`
	Tolerance float64 `json:"tolerance"`
	Label     string  `json:"label"`
}

type Scene struct {
	Name           string
	Units          string
	Base           Point
	LinkLengths    []float64
	LinkRadius     float64
	PoseLimits     [][2]float64
	CurrentPoseDeg []float64
	Fence          Rect
	FenceClearance float64
	Obstacles      []Obstacle
	Targets        []TargetSpec
	World          Rect
}

func DefaultScene() Scene {
	return Scene{
		Name:  "Assembly cell A-17",
		Units: "cm",
		Base:  Point{120, 54},
		LinkLengths: []float64{
			36,
			30,
			18,
		},
		LinkRadius: 1.6,
		PoseLimits: [][2]float64{
			{-170, 170},
			{-155, 155},
			{-175, 175},
		},
		CurrentPoseDeg: []float64{95, 65, -40},
		Fence:          Rect{Min: Point{24, 14}, Max: Point{236, 146}},
		FenceClearance: 2.8,
		Obstacles: []Obstacle{
			{
				Kind:         ObstacleCircle,
				Name:         "press column",
				Center:       Point{158, 96},
				Radius:       8,
				HazardRadius: 13.5,
			},
			{
				Kind:         ObstacleRectangle,
				Name:         "tool cabinet",
				Bounds:       Rect{Min: Point{85, 57}, Max: Point{99, 83}},
				HazardBounds: Rect{Min: Point{80.5, 52.5}, Max: Point{103.5, 87.5}},
			},
		},
		Targets: []TargetSpec{
			{Name: "pick", Position: Point{72, 112}, Tolerance: 1.2, Label: "Pick station"},
			{Name: "dock", Position: Point{207, 134}, Tolerance: 1.2, Label: "Dock station"},
		},
		World: Rect{Min: Point{0, 0}, Max: Point{260, 160}},
	}
}

func (s Scene) MaxReach() float64 {
	total := 0.0
	for _, link := range s.LinkLengths {
		total += link
	}
	return total
}

func (s Scene) SafeFenceBounds() Rect {
	return s.Fence.Inset(s.FenceClearance)
}

func (s Scene) hazardCircle(o Obstacle) (Point, float64) {
	if o.HazardRadius > 0 {
		return o.Center, o.HazardRadius
	}
	return o.Center, o.Radius
}

func (s Scene) hazardRect(o Obstacle) Rect {
	if o.HazardBounds.Width() > 0 && o.HazardBounds.Height() > 0 {
		return o.HazardBounds
	}
	return o.Bounds
}

func (s Scene) PoseReport(pose []float64) PoseReport {
	joints := ForwardKinematics(s.Base, s.LinkLengths, pose)
	safe, reason := s.PoseClearance(pose)
	clearance := s.minClearance(joints)
	return PoseReport{
		PoseDeg:   append([]float64(nil), pose...),
		Joints:    joints,
		End:       joints[len(joints)-1],
		Safe:      safe,
		Reason:    reason,
		Clearance: clearance,
	}
}

func (s Scene) PoseClearance(pose []float64) (bool, string) {
	joints := ForwardKinematics(s.Base, s.LinkLengths, pose)
	safeFence := s.SafeFenceBounds()
	for _, p := range joints {
		if !safeFence.Contains(p) {
			return false, "joint chain crosses the safety fence"
		}
	}
	for i := 0; i+1 < len(joints); i++ {
		a, b := joints[i], joints[i+1]
		for _, o := range s.Obstacles {
			switch o.Kind {
			case ObstacleCircle:
				c, r := s.hazardCircle(o)
				if pointSegmentDistance(c, a, b) < r+s.LinkRadius {
					return false, "link intersects " + o.Name + " danger zone"
				}
			case ObstacleRectangle:
				if segmentRectDistance(a, b, s.hazardRect(o)) < s.LinkRadius {
					return false, "link intersects " + o.Name + " danger zone"
				}
			}
		}
	}
	return true, "link chain clear of fence and danger zones"
}

func (s Scene) PointClearance(p Point) (bool, string) {
	if !s.SafeFenceBounds().Contains(p) {
		return false, "outside safety fence"
	}
	for _, o := range s.Obstacles {
		switch o.Kind {
		case ObstacleCircle:
			c, r := s.hazardCircle(o)
			if p.Distance(c) < r+s.LinkRadius {
				return false, o.Name + " collision"
			}
		case ObstacleRectangle:
			if s.hazardRect(o).Expanded(s.LinkRadius).Contains(p) {
				return false, o.Name + " collision"
			}
		}
	}
	return true, "clear"
}

func (s Scene) minClearance(joints []Point) float64 {
	best := math.Inf(1)
	bounds := s.SafeFenceBounds()
	for _, p := range joints {
		best = math.Min(best, math.Min(
			math.Min(p.X-bounds.Min.X, bounds.Max.X-p.X),
			math.Min(p.Y-bounds.Min.Y, bounds.Max.Y-p.Y),
		))
	}
	for i := 0; i+1 < len(joints); i++ {
		for _, o := range s.Obstacles {
			switch o.Kind {
			case ObstacleCircle:
				c, r := s.hazardCircle(o)
				best = math.Min(best, math.Max(0, pointSegmentDistance(c, joints[i], joints[i+1])-r))
			case ObstacleRectangle:
				best = math.Min(best, segmentRectDistance(joints[i], joints[i+1], s.hazardRect(o)))
			}
		}
	}
	return best
}

func (s Scene) EnvelopeBounds() Rect {
	return Rect{
		Min: Point{
			s.Base.X - s.MaxReach(),
			s.Base.Y - s.MaxReach(),
		},
		Max: Point{
			s.Base.X + s.MaxReach(),
			s.Base.Y + s.MaxReach(),
		},
	}
}
