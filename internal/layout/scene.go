package layout

import (
	"encoding/json"
	"fmt"
	"os"

	"roomcheck/internal/geom"
)

// Scene is the input description of a room and its furnishings.
type Scene struct {
	Name      string      `json:"name"`
	Room      Room        `json:"room"`
	Doors     []Door      `json:"doors"`
	Furniture []Furniture `json:"furniture"`
	Routes    []Route     `json:"routes,omitempty"`
}

// Room is a single closed floor polygon (outer contour only).
type Room struct {
	Polygon []geom.Vec2 `json:"polygon"`
	Height  float64     `json:"height"`
}

// Door describes a hinged leaf. ClosedAngle/OpenAngle are absolute world
// angles in degrees. SwingCCW selects the rotation direction of the sweep;
// the sweep magnitude is the absolute difference between the two angles and
// must not exceed 180 degrees.
type Door struct {
	ID          string    `json:"id"`
	Hinge       geom.Vec2 `json:"hinge"`
	Width       float64   `json:"width"`
	Thickness   float64   `json:"thickness"`
	Height      float64   `json:"height"`
	ClosedAngle float64   `json:"closedAngle"`
	OpenAngle   float64   `json:"openAngle"`
	SwingCCW    *bool     `json:"swingCCW,omitempty"`
	Required    float64   `json:"requiredOpenAngle,omitempty"`
}

// Furniture is a rectangular foot-print with vertical extent.
type Furniture struct {
	ID     string    `json:"id"`
	Center geom.Vec2 `json:"center"`
	Width  float64   `json:"width"`
	Depth  float64   `json:"depth"`
	Height float64   `json:"height"`
	RotDeg float64   `json:"rotDeg"`
	ClearZ float64   `json:"floorClearance,omitempty"`
	Fixed  bool      `json:"fixed,omitempty"`
}

// Route is a circulation path whose required clear disk width must hold.
type Route struct {
	ID        string      `json:"id"`
	Points    []geom.Vec2 `json:"points"`
	RequiredW float64     `json:"requiredWidth"`
}

// OBB returns the oriented bounding rectangle of the furniture.
func (f Furniture) OBB() geom.OBB {
	return geom.NewOBB(f.Center, f.Width, f.Depth, f.RotDeg)
}

// ZSpan returns the occupied vertical interval (floor clearance is excluded).
func (f Furniture) ZSpan() geom.ZSpan {
	return geom.ZSpan{Min: f.ClearZ, Max: f.ClearZ + f.Height}
}

// LoadScene parses a scene JSON file.
func LoadScene(path string) (*Scene, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Scene
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("parse scene: %w", err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// Validate checks structural assumptions of the scene.
func (s *Scene) Validate() error {
	if len(s.Room.Polygon) < 3 {
		return fmt.Errorf("room polygon needs at least 3 vertices")
	}
	if s.Room.Height <= 0 {
		return fmt.Errorf("room height must be positive")
	}
	ids := map[string]bool{}
	for i := range s.Doors {
		d := &s.Doors[i]
		if d.ID == "" {
			return fmt.Errorf("door %d missing id", i)
		}
		if ids[d.ID] {
			return fmt.Errorf("duplicate door id %q", d.ID)
		}
		ids[d.ID] = true
		if d.Width <= 0 || d.Thickness <= 0 || d.Height <= 0 {
			return fmt.Errorf("door %q dimensions must be positive", d.ID)
		}
		if d.Required < 0 || d.Required > 180 {
			return fmt.Errorf("door %q required angle outside [0,180]", d.ID)
		}
	}
	fids := map[string]bool{}
	for i := range s.Furniture {
		f := &s.Furniture[i]
		if f.ID == "" {
			return fmt.Errorf("furniture %d missing id", i)
		}
		if fids[f.ID] {
			return fmt.Errorf("duplicate furniture id %q", f.ID)
		}
		fids[f.ID] = true
		if f.Width <= 0 || f.Depth <= 0 || f.Height <= 0 {
			return fmt.Errorf("furniture %q dimensions must be positive", f.ID)
		}
	}
	for i, r := range s.Routes {
		if len(r.Points) < 2 {
			return fmt.Errorf("route %d needs at least 2 points", i)
		}
		if r.RequiredW <= 0 {
			return fmt.Errorf("route %q required width must be positive", r.ID)
		}
	}
	return nil
}

// RoomPolygon returns the room contour as a geom.Polygon.
func (s *Scene) RoomPolygon() geom.Polygon {
	return geom.Polygon(s.Room.Polygon)
}
