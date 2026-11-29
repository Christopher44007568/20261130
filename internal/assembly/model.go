package assembly

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
)

// Vec2 is a point or direction in the drawing plane. Y grows downwards.
type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (v Vec2) Add(o Vec2) Vec2    { return Vec2{v.X + o.X, v.Y + o.Y} }
func (v Vec2) Sub(o Vec2) Vec2    { return Vec2{v.X - o.X, v.Y - o.Y} }
func (v Vec2) Mul(s float64) Vec2 { return Vec2{v.X * s, v.Y * s} }
func (v Vec2) Dot(o Vec2) float64 { return v.X*o.X + v.Y*o.Y }
func (v Vec2) Len() float64       { return math.Hypot(v.X, v.Y) }
func (v Vec2) IsZero() bool       { return math.Abs(v.X) < 1e-9 && math.Abs(v.Y) < 1e-9 }
func (v Vec2) Normalize() Vec2 {
	n := v.Len()
	if n < 1e-9 {
		return Vec2{}
	}
	return Vec2{v.X / n, v.Y / n}
}

func (v Vec2) Rotate(degrees float64) Vec2 {
	r := degrees * math.Pi / 180
	c, s := math.Cos(r), math.Sin(r)
	return Vec2{v.X*c - v.Y*s, v.X*s + v.Y*c}
}

func (v Vec2) Distance(o Vec2) float64 { return v.Sub(o).Len() }

// Part is one rigid component. Number is intentionally not unique: repeated
// hardware numbers are common in assembly drawings. ID is the stable owner key.
type Part struct {
	ID       string    `json:"id"`
	Number   string    `json:"number"`
	Name     string    `json:"name"`
	Center   Vec2      `json:"center"`
	Rotation float64   `json:"rotation,omitempty"`
	Axis     Vec2      `json:"axis,omitempty"`
	Explode  float64   `json:"explode,omitempty"`
	Anchor   *Vec2     `json:"anchor,omitempty"`
	Z        int       `json:"z,omitempty"`
	Shape    Shape     `json:"shape"`
	Label    LabelSpec `json:"label,omitempty"`
}

type Shape struct {
	Kind       string  `json:"kind"`
	Points     []Vec2  `json:"points,omitempty"`
	Width      float64 `json:"width,omitempty"`
	Height     float64 `json:"height,omitempty"`
	Radius     float64 `json:"radius,omitempty"`
	Teeth      int     `json:"teeth,omitempty"`
	ToothDepth float64 `json:"tooth_depth,omitempty"`
	Fill       string  `json:"fill,omitempty"`
	Stroke     string  `json:"stroke,omitempty"`
	LineWidth  float64 `json:"line_width,omitempty"`
}

type LabelSpec struct {
	Text   string  `json:"text,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

// AssemblyAxis is an attachment/alignment axis between two parts. Endpoints
// are local coordinates, so the axis follows each part during an explosion.
type AssemblyAxis struct {
	ID        string `json:"id"`
	Label     string `json:"label,omitempty"`
	FromPart  string `json:"from_part"`
	ToPart    string `json:"to_part"`
	FromLocal *Vec2  `json:"from_local,omitempty"`
	ToLocal   *Vec2  `json:"to_local,omitempty"`
	Color     string `json:"color,omitempty"`
}

type Detail struct {
	Center Vec2     `json:"center"`
	Width  float64  `json:"width"`
	Height float64  `json:"height"`
	Parts  []string `json:"parts,omitempty"`
}

type Document struct {
	Title      string         `json:"title"`
	TitleEN    string         `json:"title_en,omitempty"`
	Width      float64        `json:"width"`
	Height     float64        `json:"height"`
	Background string         `json:"background,omitempty"`
	Parts      []Part         `json:"parts"`
	Axes       []AssemblyAxis `json:"axes,omitempty"`
	Detail     Detail         `json:"detail"`
}

func Load(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read assembly: %w", err)
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode assembly: %w", err)
	}
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	return &doc, nil
}

func (d *Document) Validate() error {
	if d.Width <= 0 || d.Height <= 0 {
		return fmt.Errorf("drawing width and height must be positive")
	}
	if len(d.Parts) == 0 {
		return fmt.Errorf("assembly has no parts")
	}
	ids := make(map[string]bool, len(d.Parts))
	for i := range d.Parts {
		p := &d.Parts[i]
		p.ID = strings.TrimSpace(p.ID)
		if p.ID == "" {
			return fmt.Errorf("part %d has empty id", i)
		}
		if ids[p.ID] {
			return fmt.Errorf("duplicate part id %q", p.ID)
		}
		ids[p.ID] = true
		if p.Number == "" {
			p.Number = p.ID
		}
		if p.Name == "" {
			p.Name = p.Number
		}
		if p.Explode != 0 && p.Axis.IsZero() {
			return fmt.Errorf("part %q has explode distance but no local axis", p.ID)
		}
		if err := p.Shape.validate(p.ID); err != nil {
			return err
		}
	}
	for i := range d.Axes {
		a := &d.Axes[i]
		if a.ID == "" {
			a.ID = fmt.Sprintf("axis-%d", i+1)
		}
		if !ids[a.FromPart] || !ids[a.ToPart] {
			return fmt.Errorf("axis %q references an unknown part", a.ID)
		}
	}
	if d.Detail.Width <= 0 || d.Detail.Height <= 0 {
		return fmt.Errorf("detail width and height must be positive")
	}
	for _, id := range d.Detail.Parts {
		if !ids[id] {
			return fmt.Errorf("detail references unknown part %q", id)
		}
	}
	return nil
}

func (s Shape) validate(partID string) error {
	switch strings.ToLower(s.Kind) {
	case "polygon":
		if len(s.Points) < 3 {
			return fmt.Errorf("part %q polygon needs at least three points", partID)
		}
	case "rect":
		if s.Width <= 0 || s.Height <= 0 {
			return fmt.Errorf("part %q rect needs positive width and height", partID)
		}
	case "circle":
		if s.Radius <= 0 {
			return fmt.Errorf("part %q circle needs a positive radius", partID)
		}
	case "gear":
		if s.Radius <= 0 || s.Teeth < 3 {
			return fmt.Errorf("part %q gear needs a radius and at least three teeth", partID)
		}
	default:
		return fmt.Errorf("part %q has unknown shape kind %q", partID, s.Kind)
	}
	return nil
}
