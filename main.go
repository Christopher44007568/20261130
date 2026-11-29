package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	exportDir := flag.String("export", "", "write the three report PNGs to this directory and exit")
	addr := flag.String("addr", defaultAddr(), "HTTP listen address")
	flag.Parse()

	scene := DefaultScene()
	if *exportDir != "" {
		if err := exportReports(scene, *exportDir); err != nil {
			log.Fatal(err)
		}
		return
	}

	server := NewServer(scene)
	log.Printf("Sightfield listening on http://localhost%s", displayPort(*addr))
	if err := http.ListenAndServe(*addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}

func defaultAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func displayPort(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return addr
	}
	return addr
}

type exportSummary struct {
	Scene       string       `json:"scene"`
	Threshold   float64      `json:"threshold"`
	Views       []exportView `json:"views"`
	Description string       `json:"description"`
}

type exportView struct {
	Mode  string        `json:"mode"`
	File  string        `json:"file"`
	Stats StatsResponse `json:"stats"`
}

func exportReports(scene Scene, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := map[ViewMode]string{
		ViewSingle: "single_sensor.png",
		ViewMulti:  "multi_point.png",
		ViewBlind:  "blind_spots.png",
	}
	summary := exportSummary{
		Scene: scene.Describe(), Threshold: 0.30,
		Description: "Rectangular view frustums, finite-height wall occlusion, and max-quality floor heat.",
	}
	for _, mode := range []ViewMode{ViewSingle, ViewMulti, ViewBlind} {
		report := BuildReport(scene, scene.Sensors, mode, 0.30, 0)
		path := filepath.Join(dir, files[mode])
		if err := report.Render().PNG(path); err != nil {
			return err
		}
		summary.Views = append(summary.Views, exportView{
			Mode: mode.Key(), File: files[mode],
			Stats: statsResponse(report),
		})
		log.Printf("wrote %s", path)
	}
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "coverage_report.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("exported 3 views to %s\n", dir)
	return nil
}
