package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "artifacts", "output root directory")
	n := flag.Int("samples", 1440, "angular samples per revolution")
	scale := flag.Float64("scale", 8, "deviation exaggeration for display only")
	flag.Parse()
	demoDir := filepath.Join(*out, "demo")
	prevDir := filepath.Join(*out, "preview")
	for _, d := range []string{demoDir, prevDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	samples := SampleClearance(*n)
	analysis := Analyze(samples)
	scaleErr, scaleOK := CheckScaleInvariance(samples, []float64{1, 2, 4, 8, 16, 64})
	report := buildReport(analysis, *scale, scaleErr, scaleOK)
	svgs := map[string]string{
		"nominal.svg":  renderNominal(),
		"shaft.svg":    renderPart("Drive shaft D40", false, shaftNominalR, shaftTol, shaftField, samples, *scale),
		"housing.svg":  renderPart("Housing bore D40", true, boreNominalR, boreTol, boreField, samples, *scale),
		"assembly.svg": renderAssembly(samples, analysis, *scale),
		"detail.svg":   renderDetail(samples, analysis, *scale),
	}
	for name, body := range svgs {
		if err := os.WriteFile(filepath.Join(demoDir, name), []byte(body), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	must := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}
	must(savePNG(filepath.Join(prevDir, "nominal.png"), rasterCircular("nominal", *scale)))
	must(savePNG(filepath.Join(prevDir, "shaft.png"), rasterCircular("shaft", *scale)))
	must(savePNG(filepath.Join(prevDir, "housing.png"), rasterCircular("housing", *scale)))
	must(savePNG(filepath.Join(prevDir, "assembly.png"), rasterCircular("assembly", *scale)))
	must(savePNG(filepath.Join(prevDir, "detail.png"), rasterDetail(samples, analysis, *scale)))
	must(writeCSV(filepath.Join(demoDir, "clearance.csv"), samples))
	must(writeJSON(filepath.Join(demoDir, "report.json"), report))
	must(writeIndex(demoDir, analysis, *scale))
	fmt.Printf("samples=%d clearance=[%.4f, %.4f] mm worst=%.2f deg interference=%d (%.1f%%)\n",
		analysis.Sampling, analysis.MinClearanceMM, analysis.MaxClearanceMM,
		analysis.WorstAngleDeg, analysis.InterferenceSamples, 100*analysis.InterferenceFraction)
	fmt.Printf("interference ranges: %v\n", analysis.InterferenceRanges)
	fmt.Printf("scale-invariant fit: %v (max err %.2e mm)\n", scaleOK, scaleErr)
	fmt.Println("wrote", demoDir, "and", prevDir)
}
