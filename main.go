package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type RouteSummary struct {
	Cable             string  `json:"cable"`
	Collisions        int     `json:"collisions"`
	FromPort          string  `json:"from_port"`
	ToPort            string  `json:"to_port"`
	LengthM           float64 `json:"length_m"`
	MinBendM          float64 `json:"min_bend_m"`
	ActualMinRadiusM  float64 `json:"actual_min_radius_m"`
	MinClearanceM     float64 `json:"min_clearance_m"`
	RerouteSteps      int     `json:"reroute_steps"`
	Triangles         int     `json:"triangles"`
	Vertices          int     `json:"vertices"`
	Waypoints         int     `json:"waypoints"`
	EndpointLocked    bool    `json:"endpoint_locked"`
	CollisionBodies   int     `json:"collision_bodies"`
	CrossSections     int     `json:"cross_sections"`
	LengthLimitM      float64 `json:"length_limit_m"`
	InitialCollisions int     `json:"initial_collisions"`
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	quiet := flag.Bool("quiet", false, "suppress generation summary")
	flag.Parse()

	scene := demoScene()
	req := demoRequest(scene)
	result, err := SolveRoute(req, scene.Capsules, scene.Boxes)
	if err != nil {
		fatalf("route solve failed: %v", err)
	}
	mesh := BuildTubeMesh(result.Path, req.CableRadius, 0.005, 24)
	if len(mesh.Vertices) == 0 || len(mesh.Triangles) == 0 {
		fatalf("mesh generation produced no geometry")
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatalf("create output directory: %v", err)
	}

	objPath := filepath.Join(*outDir, "cable-route.obj")
	if err := writeFile(objPath, func(f *os.File) error {
		return WriteOBJ(f, result.Path, mesh)
	}); err != nil {
		fatalf("write OBJ: %v", err)
	}
	svgPath := filepath.Join(*outDir, "cable-route.svg")
	if err := writeFile(svgPath, func(f *os.File) error {
		bw := bufio.NewWriter(f)
		if err := RenderSVG(bw, scene, req, result, mesh); err != nil {
			return err
		}
		return bw.Flush()
	}); err != nil {
		fatalf("write SVG: %v", err)
	}

	summary := RouteSummary{
		Cable:             scene.Name,
		Collisions:        result.Collisions.Collisions,
		FromPort:          req.From.ID,
		ToPort:            req.To.ID,
		LengthM:           result.Path.Length,
		MinBendM:          req.Config.MinBendRadius,
		ActualMinRadiusM:  result.Path.MinRadius,
		MinClearanceM:     result.Collisions.MinClearance,
		RerouteSteps:      result.RerouteSteps,
		Triangles:         len(mesh.Triangles),
		Vertices:          len(mesh.Vertices),
		Waypoints:         len(result.FinalVia),
		EndpointLocked:    result.PortsLocked,
		CollisionBodies:   len(scene.Capsules) + len(scene.Boxes),
		CrossSections:     4,
		LengthLimitM:      req.MaxLength,
		InitialCollisions: result.InitialCollisions,
	}
	jsonPath := filepath.Join(*outDir, "cable-route.json")
	if err := writeFile(jsonPath, func(f *os.File) error {
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		return enc.Encode(summary)
	}); err != nil {
		fatalf("write JSON: %v", err)
	}

	if !*quiet {
		fmt.Printf("%s: %.3f m, Rmin=%.1f mm, clearance=%.2f mm, collisions=%d, reroute=%d\n",
			scene.Name, summary.LengthM, summary.ActualMinRadiusM*1000,
			summary.MinClearanceM*1000, summary.Collisions, summary.RerouteSteps)
		fmt.Printf("wrote %s, %s, %s (%d vertices, %d triangles)\n",
			objPath, svgPath, jsonPath, summary.Vertices, summary.Triangles)
	}
}

func writeFile(path string, fn func(*os.File) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
		}
	}()
	if err := fn(f); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
