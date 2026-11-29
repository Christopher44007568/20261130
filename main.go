package main

import (
	"fmt"
	"image/png"
	"os"
	"time"
)

// buildScene assembles the gallery: an enclosed hall (so reflected rays are
// always tested against walls), three exhibits with safety lines, and a
// freestanding partition that visibly blocks reflections.
func buildScene() *Scene {
	wallMat := Material{Color: V(0.74, 0.71, 0.67), Rough: 1}
	ceilMat := Material{Color: V(0.48, 0.48, 0.50), Rough: 1}
	partMat := Material{Color: V(0.55, 0.58, 0.62), Reflect: 0.06, Rough: 0.9}
	pedMat := Material{Color: V(0.80, 0.79, 0.77), Reflect: 0.05, Rough: 0.6}

	floor := Floor{MinX: -7, MaxX: 7, MinZ: -7, MaxZ: 9.5}

	// Roughness zones, first match wins: frosted anti-slip pads around the
	// exhibits, a polished mirror walkway, satin everywhere else.
	floor.Zones = []Zone{
		{MinX: -4.3, MaxX: -0.5, MinZ: -3.7, MaxZ: 0.1, Reflect: 0.45, Rough: 0.55},
		{MinX: 1.3, MaxX: 5.1, MinZ: -4.7, MaxZ: -0.9, Reflect: 0.45, Rough: 0.55},
		{MinX: -2.0, MaxX: 1.6, MinZ: -6.3, MaxZ: -2.7, Reflect: 0.45, Rough: 0.55},
		{MinX: -1.3, MaxX: 1.3, MinZ: -7, MaxZ: 9.5, Reflect: 0.85, Rough: 0.03},
	}

	// Safety lines: inner edge sits 1.0 m outside each exhibit footprint.
	floor.Lines = []SafetyLine{
		{MinX: -3.75, MaxX: -1.05, MinZ: -3.15, MaxZ: -0.45, Width: 0.22},
		{MinX: 1.80, MaxX: 4.60, MinZ: -4.20, MaxZ: -1.40, Width: 0.22},
		{MinX: -1.50, MaxX: 1.10, MinZ: -5.80, MaxZ: -3.20, Width: 0.22},
	}

	s := &Scene{Shapes: []Shape{floor}}

	// Room shell: back/left/right/front walls and ceiling.
	s.Shapes = append(s.Shapes,
		NewQuad(V(-7, 0, -7), V(14, 0, 0), V(0, 4.5, 0), wallMat),
		NewQuad(V(-7, 0, -7), V(0, 0, 16.5), V(0, 4.5, 0), wallMat),
		NewQuad(V(7, 0, -7), V(0, 0, 16.5), V(0, 4.5, 0), wallMat),
		NewQuad(V(-7, 0, 9.5), V(14, 0, 0), V(0, 4.5, 0), wallMat),
		NewQuad(V(-7, 4.5, -7), V(14, 0, 0), V(0, 0, 16.5), ceilMat),
		// Freestanding partition: reflections of exhibit B must stop here.
		NewQuad(V(0.6, 0, -0.6), V(1.6, 0, 0), V(0, 2.3, 0), partMat),
	)

	// Exhibit A: red glossy sphere on a pedestal.
	s.Shapes = append(s.Shapes,
		NewBox(V(-2.4, 0.55, -1.8), V(0.35, 0.55, 0.35), pedMat),
		Sphere{C: V(-2.4, 1.45, -1.8), R: 0.35,
			Mat: Material{Color: V(0.75, 0.12, 0.10), Reflect: 0.45, Rough: 0.1}},
	)
	// Exhibit B: gold cube on a pedestal; the partition sits between the
	// walkway and it, so its mirror image must be clipped by the partition.
	s.Shapes = append(s.Shapes,
		NewBox(V(3.2, 0.45, -2.8), V(0.40, 0.45, 0.40), pedMat),
		NewBox(V(3.2, 1.15, -2.8), V(0.28, 0.28, 0.28),
			Material{Color: V(0.85, 0.60, 0.15), Reflect: 0.75, Rough: 0.15}),
	)
	// Exhibit C: tall dark sculpture standing on the walkway.
	s.Shapes = append(s.Shapes,
		NewBox(V(-0.2, 1.0, -4.5), V(0.30, 1.00, 0.30),
			Material{Color: V(0.08, 0.22, 0.24), Reflect: 0.35, Rough: 0.3}),
	)

	s.Lights = []Light{
		{Pos: V(-3, 4.3, 0.5), Color: V(1.0, 0.95, 0.85), Intensity: 1.6},
		{Pos: V(3, 4.3, -1.5), Color: V(0.90, 0.93, 1.0), Intensity: 1.3},
		{Pos: V(0, 4.3, -5.5), Color: V(1.0, 0.90, 0.80), Intensity: 1.2},
		{Pos: V(0, 4.3, 6.5), Color: V(1.0, 0.97, 0.90), Intensity: 0.9},
	}
	return s
}

func main() {
	scene := buildScene()
	cam := NewCamera(V(0, 1.7, 8.0), V(0, 1.0, -2), 58, 16.0/9.0)

	jobs := []struct {
		name string
		mode RenderMode
	}{
		{"floor_no_reflection.png", ModeNone},
		{"floor_mirror.png", ModeMirror},
		{"floor_frosted.png", ModeFrosted},
	}
	for _, j := range jobs {
		rt := &Renderer{Scene: scene, Cam: cam, Mode: j.mode, Width: 800, Height: 450}
		start := time.Now()
		img := rt.Render()
		f, err := os.Create(j.name)
		if err != nil {
			fmt.Fprintln(os.Stderr, "create:", err)
			os.Exit(1)
		}
		if err := png.Encode(f, img); err != nil {
			fmt.Fprintln(os.Stderr, "encode:", err)
			os.Exit(1)
		}
		f.Close()
		fmt.Printf("%-24s %v\n", j.name, time.Since(start).Round(time.Millisecond))
	}
}
