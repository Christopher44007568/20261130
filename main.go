package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	svgPath := flag.String("out", "artifacts/workspace.svg", "SVG output path")
	reportPath := flag.String("report", "artifacts/workspace-report.json", "JSON report output path")
	samples := flag.Int("samples", 30000, "deterministic joint-space samples")
	step := flag.Float64("step", 0.75, "maximum joint interpolation step in degrees")
	flag.Parse()

	if *samples < 100 {
		fmt.Fprintln(os.Stderr, "samples must be at least 100")
		os.Exit(2)
	}
	if *step <= 0 || *step > 5 {
		fmt.Fprintln(os.Stderr, "step must be between 0 and 5 degrees")
		os.Exit(2)
	}

	scene := DefaultScene()
	report := BuildReport(scene, *samples, *step)
	svg, err := RenderWorkspace(report, scene)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render workspace: %v\n", err)
		os.Exit(1)
	}
	if err := writeFile(*svgPath, svg); err != nil {
		fmt.Fprintf(os.Stderr, "write SVG: %v\n", err)
		os.Exit(1)
	}
	if err := writeReport(*reportPath, report); err != nil {
		fmt.Fprintf(os.Stderr, "write report: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf(
		"%s: %.0f cm² safe envelope, %d/%d samples safe, %d/%d targets reachable\n",
		report.Scenario,
		report.Envelope.Area,
		report.Envelope.SafeSampleCount,
		report.Envelope.SampleCount,
		report.ReachableCount,
		len(report.Targets),
	)
	fmt.Printf("wrote %s and %s\n", *svgPath, *reportPath)
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func writeReport(path string, report Report) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return WriteReport(path, report)
}
