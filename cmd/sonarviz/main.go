package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"sonarviz/internal/demo"
	"sonarviz/internal/render"
	"sonarviz/internal/sonar"
)

type manifest struct {
	Input         string      `json:"input"`
	AngleUnit     string      `json:"angle_unit"`
	Stats         sonar.Stats `json:"stats"`
	Figures       []string    `json:"figures"`
	HullRadius    float64     `json:"hull_radius_m"`
	SliceThick    float64     `json:"slice_thickness_m"`
	CoordinateSys string      `json:"coordinate_system"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sonarviz:", err)
		os.Exit(1)
	}
}

func run() error {
	input := flag.String("input", "", "sonar CSV path; omit to run the deterministic demo")
	outputDir := flag.String("out", "out", "output directory for PNG figures")
	angleUnitText := flag.String("angle-unit", "auto", "CSV angle unit: auto, deg, or rad")
	minRange := flag.Float64("min-range", 0.25, "minimum valid slant range in metres")
	maxRange := flag.Float64("max-range", 250, "maximum valid slant range in metres")
	hullRadius := flag.Float64("hull-radius", 1.25, "radius of the sonar-track clutter mask in metres")
	hullConfidence := flag.Float64("hull-confidence", 0.55, "confidence below which track-corridor returns are masked")
	hullPlanarity := flag.Float64("hull-planarity", 0.72, "minimum local planarity retained inside the track corridor")
	sliceThickness := flag.Float64("slice-thickness", 0.9, "full thickness of each planar slice in metres")
	width := flag.Int("width", 1720, "output image width in pixels")
	height := flag.Int("height", 980, "output image height in pixels")
	flag.Parse()

	unit, err := sonar.ParseAngleUnit(*angleUnitText)
	if err != nil {
		return err
	}
	cfg := sonar.DefaultConfig()
	cfg.MinRange = *minRange
	cfg.MaxRange = *maxRange
	cfg.HullRadius = *hullRadius
	cfg.HullConfidence = *hullConfidence
	cfg.HullPlanarity = *hullPlanarity
	if cfg.MinRange < 0 || cfg.MaxRange <= cfg.MinRange {
		return fmt.Errorf("range limits must satisfy 0 <= min < max")
	}
	if cfg.HullRadius < 0 || cfg.HullConfidence < 0 || cfg.HullConfidence > 1 {
		return fmt.Errorf("hull radius/confidence are outside their valid range")
	}
	if cfg.HullPlanarity < 0 || cfg.HullPlanarity > 1 {
		return fmt.Errorf("hull planarity must be between 0 and 1")
	}
	if *sliceThickness <= 0 {
		return fmt.Errorf("slice thickness must be positive")
	}

	var samples []sonar.Sample
	source := "synthetic demo"
	if *input == "" {
		samples = demo.Samples()
	} else {
		source = *input
		if err := os.MkdirAll(*outputDir, 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
		var reader io.ReadCloser = os.Stdin
		if *input != "-" {
			reader, err = os.Open(*input)
			if err != nil {
				return fmt.Errorf("open input: %w", err)
			}
		}
		samples, err = sonar.ReadCSV(reader, unit)
		_ = reader.Close()
		if err != nil {
			return err
		}
	}

	points, track, stats := sonar.BuildPoints(samples, cfg)
	if stats.Kept == 0 {
		return fmt.Errorf("no points survived range and confidence filtering")
	}
	files, err := render.RenderAll(render.Dataset{Points: points, Track: track, Stats: stats}, *outputDir, render.Options{
		Width:          *width,
		Height:         *height,
		SliceThickness: *sliceThickness,
	})
	if err != nil {
		return err
	}
	if *input == "" {
		demoPath := filepath.Join(*outputDir, "demo_sonar.csv")
		if err := writeDemoCSV(demoPath, samples); err != nil {
			return err
		}
		files = append(files, demoPath)
	}
	manifestPath := filepath.Join(*outputDir, "manifest.json")
	m := manifest{
		Input:         source,
		AngleUnit:     string(unit),
		Stats:         stats,
		Figures:       files,
		HullRadius:    cfg.HullRadius,
		SliceThick:    *sliceThickness,
		CoordinateSys: "+x forward, +y port, +z up; heading rotates +x toward +y",
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(manifestPath, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	fmt.Printf("input=%s samples=%d plotted=%d weak=%d track_masked=%d\n",
		source, stats.Input, stats.Kept, stats.WeakEchoes, stats.HullRejected)
	for _, file := range files {
		fmt.Println(file)
	}
	fmt.Println(manifestPath)
	return nil
}

func writeDemoCSV(path string, samples []sonar.Sample) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(demo.CSVHeader()); err != nil {
		return err
	}
	for _, sample := range samples {
		if _, err := f.WriteString(demo.CSVRow(sample)); err != nil {
			return err
		}
	}
	return nil
}
