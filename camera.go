package main

import (
	"encoding/json"
	"math"
	"os"
)

// Camera is a simple pinhole camera. Eye is the camera center in world
// coordinates, Target is the look-at point and Up is the world-up hint.
// FOVV is the vertical field of view in degrees. Changing color modes
// never touches a Camera, so projected point positions stay identical.
type Camera struct {
	Eye    [3]float64 `json:"eye"`
	Target [3]float64 `json:"target"`
	Up     [3]float64 `json:"up"`
	FOVV   float64    `json:"fov_v_deg"`
	Width  int        `json:"width_px"`
	Height int        `json:"height_px"`
}

type cameraFrame struct {
	origin [3]float64
	fwd    [3]float64
	right  [3]float64
	up     [3]float64
	focal  float64
}

func sub(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

func dot(a, b [3]float64) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func normalize(v [3]float64) [3]float64 {
	length := math.Sqrt(dot(v, v))
	if length == 0 {
		return v
	}
	inv := 1 / length
	return [3]float64{v[0] * inv, v[1] * inv, v[2] * inv}
}

func (c Camera) frame() cameraFrame {
	fwd := normalize(sub(c.Target, c.Eye))
	right := normalize(cross(fwd, c.Up))
	up := cross(right, fwd)
	focal := float64(c.Height) / (2 * math.Tan(c.FOVV*math.Pi/360))
	return cameraFrame{origin: c.Eye, fwd: fwd, right: right, up: up, focal: focal}
}

// Projected is a point transformed into screen space. Depth is distance
// along the camera forward axis (larger means farther away).
type Projected struct {
	Idx   int
	X     float64
	Y     float64
	Depth float64
}

// Project transforms a point into pixel coordinates. The boolean is false
// when the point is behind the camera or falls outside the image plane.
func (c Camera) Project(p Point) (Projected, bool) {
	frame := c.frame()
	rel := sub([3]float64{p.X, p.Y, p.Z}, frame.origin)
	depth := dot(rel, frame.fwd)
	if depth <= 1e-6 {
		return Projected{}, false
	}
	x := float64(c.Width)/2 + frame.focal*dot(rel, frame.right)/depth
	y := float64(c.Height)/2 - frame.focal*dot(rel, frame.up)/depth
	if x < 0 || x >= float64(c.Width) || y < 0 || y >= float64(c.Height) {
		return Projected{}, false
	}
	return Projected{X: x, Y: y, Depth: depth}, true
}

// SaveCamera writes camera parameters as indented JSON.
func SaveCamera(path string, c Camera) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// LoadCamera reads camera parameters previously written by SaveCamera.
func LoadCamera(path string) (Camera, error) {
	var c Camera
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	return c, nil
}
