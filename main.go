package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	start := time.Now()
	if err := os.MkdirAll("artifacts", 0o755); err != nil {
		log.Fatal(err)
	}
	solver := newSurfaceSolver()

	log.Print("solving shared surface fields")
	fields := newFieldGrid(1600, 800, 0, 0, 1, 1, true, solver)

	log.Print("rendering physical maps")
	if err := savePNG("artifacts/patina_thickness.png", renderPatinaMap(fields)); err != nil {
		log.Fatal(err)
	}
	if err := savePNG("artifacts/base_metal.png", renderBaseMetal(fields)); err != nil {
		log.Fatal(err)
	}
	if err := savePNG("artifacts/humidity_mask.png", renderHumidityMap(fields)); err != nil {
		log.Fatal(err)
	}
	if err := savePNG("artifacts/panorama.png", renderPanorama(fields)); err != nil {
		log.Fatal(err)
	}

	log.Print("classifying material zones")
	stats := materialStatistics(fields)
	if err := writeCoverage("artifacts/coverage.txt", stats, fields.W*fields.H); err != nil {
		log.Fatal(err)
	}
	if err := savePNG("artifacts/material_zones.png", composeMaterialSheet(fields, stats)); err != nil {
		log.Fatal(err)
	}
	for _, s := range stats {
		fmt.Printf("%-22s %5.1f%%\n", s.label, 100*float64(s.count)/float64(fields.W*fields.H))
	}

	log.Print("solving the inscription close-up at render resolution")
	closeup := newFieldGrid(1200, 900, 0.270, 0.285, 0.552, 0.720, false, solver)
	if err := savePNG("artifacts/closeup.png", renderCloseup(closeup)); err != nil {
		log.Fatal(err)
	}
	closeup = nil

	log.Print("rendering 24-frame turntable")
	if err := writeTurntable(fields); err != nil {
		log.Fatal(err)
	}
	log.Printf("complete in %s", time.Since(start).Round(time.Millisecond))
}
