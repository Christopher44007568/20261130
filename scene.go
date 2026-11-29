package main

import (
	"fmt"
	"math/rand"
)

// DeviceClass describes a rendered device category (classification color).
type DeviceClass struct {
	Code  string // short id prefix
	Name  string // legend label
	Color RGBA   // classification color
	Glow  bool   // luminaire classes cast a highlight
}

var (
	clsPanel   = DeviceClass{"PL", "PANEL LIGHT", rgb(255, 214, 90), true}
	clsDown    = DeviceClass{"DL", "DOWNLIGHT", rgb(255, 168, 64), true}
	clsLinear  = DeviceClass{"LL", "LINEAR LIGHT", rgb(255, 196, 120), true}
	clsSupply  = DeviceClass{"SD", "SUPPLY DIFFUSER", rgb(86, 200, 255), false}
	clsSlot    = DeviceClass{"SL", "SLOT DIFFUSER", rgb(130, 170, 255), false}
	clsReturn  = DeviceClass{"RG", "RETURN GRILLE", rgb(96, 220, 168), false}
	clsSprink  = DeviceClass{"SP", "SPRINKLER", rgb(255, 96, 84), false}
	clsSmoke   = DeviceClass{"SM", "SMOKE DETECTOR", rgb(196, 138, 255), false}
	allClasses = []DeviceClass{clsPanel, clsDown, clsLinear, clsSupply, clsSlot, clsReturn, clsSprink, clsSmoke}
)

// Device is one ceiling element in world (plan) coordinates.
type Device struct {
	ID    string
	Class DeviceClass
	Pos   Vec2 // center, meters
	W, H  float64
	Rot90 bool // swap axes for linear elements
}

// Extent returns the world-space bounding box of the device.
func (d Device) Extent() Rect {
	w, h := d.W, d.H
	if d.Rot90 {
		w, h = h, w
	}
	return Rect{
		Vec2{d.Pos.X - w/2, d.Pos.Y - h/2},
		Vec2{d.Pos.X + w/2, d.Pos.Y + h/2},
	}
}

// Scene holds the ceiling geometry and all devices.
type Scene struct {
	Outline []Vec2 // ceiling boundary polygon
	Beams   [][2]Vec2
	Columns []Rect
	Devices []Device
	Dense   Rect // dense cluster zone (used for the local view)
}

// Bounds returns the world bounding box of the ceiling outline.
func (s *Scene) Bounds() Rect {
	b := Rect{s.Outline[0], s.Outline[0]}
	for _, p := range s.Outline {
		if p.X < b.Min.X {
			b.Min.X = p.X
		}
		if p.Y < b.Min.Y {
			b.Min.Y = p.Y
		}
		if p.X > b.Max.X {
			b.Max.X = p.X
		}
		if p.Y > b.Max.Y {
			b.Max.Y = p.Y
		}
	}
	return b
}

func (s *Scene) inside(p Vec2) bool {
	if !pointInPolygon(p, s.Outline) {
		return false
	}
	for _, c := range s.Columns {
		if c.Inflate(0.4).Contains(p) {
			return false
		}
	}
	return true
}

func (s *Scene) add(cls DeviceClass, x, y, w, h float64, rot bool) {
	if !s.inside(Vec2{x, y}) {
		return
	}
	id := fmt.Sprintf("%s-%03d", cls.Code, 1+countClass(s.Devices, cls.Code))
	s.Devices = append(s.Devices, Device{id, cls, Vec2{x, y}, w, h, rot})
}

func countClass(devs []Device, code string) int {
	n := 0
	for _, d := range devs {
		if d.Class.Code == code {
			n++
		}
	}
	return n
}

// buildScene creates a deterministic complex ceiling: an L-shaped hall
// with beams, columns and a dense zone where luminaires and vents
// interleave tightly (the occlusion stress case).
func buildScene() *Scene {
	s := &Scene{
		Outline: []Vec2{
			{0, 0}, {24, 0}, {24, 9}, {19.5, 9}, {19.5, 14}, {0, 14},
		},
		Beams: [][2]Vec2{
			{{0, 4.5}, {24, 4.5}},
			{{8, 0}, {8, 14}},
			{{16, 0}, {16, 9}},
			{{0, 11.5}, {19.5, 11.5}},
		},
		Columns: []Rect{
			{Vec2{7.7, 4.2}, Vec2{8.3, 4.8}},
			{Vec2{15.7, 4.2}, Vec2{16.3, 4.8}},
			{Vec2{7.7, 11.2}, Vec2{8.3, 11.8}},
		},
		Dense: Rect{Vec2{9.2, 5.4}, Vec2{15.2, 8.6}},
	}
	rng := rand.New(rand.NewSource(20261130))

	// Regular panel-light / supply-diffuser grid over the main hall.
	for x := 1.6; x < 23.4; x += 2.4 {
		for y := 1.4; y < 13.2; y += 2.4 {
			jx := (rng.Float64() - 0.5) * 0.12
			jy := (rng.Float64() - 0.5) * 0.12
			s.add(clsPanel, x+jx, y+jy, 0.6, 0.6, false)
			s.add(clsSupply, x+1.2-jx, y+1.2+jy, 0.6, 0.6, false)
		}
	}
	// Downlights along the top and bottom corridors.
	for x := 1.0; x < 23.0; x += 1.5 {
		s.add(clsDown, x, 0.7, 0.18, 0.18, false)
	}
	for x := 0.9; x < 19.0; x += 1.5 {
		s.add(clsDown, x, 13.3, 0.18, 0.18, false)
	}
	// Linear lights following two beams, slot diffusers along the left wall.
	for x := 2.0; x < 22.0; x += 2.6 {
		s.add(clsLinear, x, 4.5, 1.8, 0.15, false)
	}
	for y := 1.2; y < 13.0; y += 2.2 {
		s.add(clsSlot, 0.35, y, 1.6, 0.12, true)
	}
	// Return grilles near the right wall and hall corners.
	for y := 1.5; y < 8.5; y += 2.8 {
		s.add(clsReturn, 23.2, y, 0.9, 0.45, false)
	}
	s.add(clsReturn, 2.0, 12.6, 0.9, 0.45, false)
	s.add(clsReturn, 18.6, 12.6, 0.9, 0.45, false)

	// Dense cluster: tight interleaved luminaires and vents.
	d := s.Dense
	for x := d.Min.X + 0.45; x < d.Max.X-0.2; x += 0.75 {
		for y := d.Min.Y + 0.4; y < d.Max.Y-0.2; y += 0.75 {
			if int((x-d.Min.X)/0.75+y)%2 == 0 {
				s.add(clsDown, x, y, 0.18, 0.18, false)
			} else {
				s.add(clsSupply, x, y, 0.45, 0.45, false)
			}
		}
	}
	// Sprinklers and smoke detectors scattered on a coarse grid.
	for x := 2.2; x < 23.0; x += 3.6 {
		for y := 2.0; y < 13.0; y += 3.6 {
			s.add(clsSprink, x+0.6, y, 0.15, 0.15, false)
			s.add(clsSmoke, x, y+1.8, 0.15, 0.15, false)
		}
	}
	return s
}
