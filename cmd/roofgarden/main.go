package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"rooftop-hydrology/internal/garden"
	"rooftop-hydrology/internal/render"
)

type report struct {
	GeneratedAt  string         `json:"generatedAt"`
	GridMetres   float64        `json:"gridMetres"`
	EventMinutes float64        `json:"eventMinutes"`
	Scenarios    []scenarioInfo `json:"scenarios"`
}

type scenarioInfo struct {
	Key         string  `json:"key"`
	Title       string  `json:"title"`
	RainMMH     float64 `json:"rainMmPerHour"`
	MaxDepthMM  float64 `json:"maxDepthMm"`
	WetAreaM2   float64 `json:"wetAreaM2"`
	OutflowM3   float64 `json:"outflowM3"`
	StoredM3    float64 `json:"storedM3"`
	BalanceErr  float64 `json:"balanceErrorM3"`
	Contained   bool    `json:"waterContainedByParapet"`
	ShadowClear bool    `json:"vegetationShadowClearOfDrains"`
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	flag.Parse()
	if err := run(*outDir); err != nil {
		fmt.Fprintln(os.Stderr, "roofgarden:", err)
		os.Exit(1)
	}
}

func run(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	layout := garden.DefaultLayout()
	field := garden.BuildField(layout)
	base := render.RenderPlanBase(layout, field)
	rep := report{
		GeneratedAt:  time.Now().Format(time.RFC3339),
		GridMetres:   garden.GridDX,
		EventMinutes: 35,
	}

	for _, scene := range render.Scenarios() {
		result := garden.Simulate(field, scene.RainMMH)
		wetArea := garden.WetAreaM2(field, result)
		plan := base
		if scene.RainMMH > 0 {
			plan = render.OverlayWater(base, layout, field, result, scene.RainMMH >= 100)
		}
		sheet, err := render.RenderSheet(plan, layout, field, result, scene, wetArea)
		if err != nil {
			return err
		}
		name := filepath.Join(outDir, scene.Key+".png")
		if err := writePNG(name, sheet); err != nil {
			return err
		}
		rep.Scenarios = append(rep.Scenarios, scenarioInfo{
			Key:         scene.Key,
			Title:       scene.Title,
			RainMMH:     scene.RainMMH,
			MaxDepthMM:  result.MaxDepthMM,
			WetAreaM2:   wetArea,
			OutflowM3:   result.OutflowL / 1000,
			StoredM3:    result.StoredL / 1000,
			BalanceErr:  result.BalanceErrL / 1000,
			Contained:   waterContained(field, result),
			ShadowClear: shadowClear(layout),
		})
		fmt.Printf("%-10s max=%6.1f mm  wet=%6.1f m2  -> %s\n", scene.Key, result.MaxDepthMM, wetArea, name)
	}
	if err := writeReport(outDir, rep); err != nil {
		return err
	}
	return nil
}

func writePNG(name string, img image.Image) error {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeReport(outDir string, rep report) error {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "report.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	var summary string
	for _, s := range rep.Scenarios {
		summary += fmt.Sprintf("%-10s rain=%6.1f mm/h  maxDepth=%6.1f mm  wet=%6.1f m2  outflow=%7.3f m3  contained=%v\n",
			s.Key, s.RainMMH, s.MaxDepthMM, s.WetAreaM2, s.OutflowM3, s.Contained)
	}
	return os.WriteFile(filepath.Join(outDir, "summary.txt"), []byte(summary), 0o644)
}

func waterContained(f *garden.Field, r garden.HydroResult) bool {
	for i, w := range r.Water {
		if !f.Inside[i] && w > 0 {
			return false
		}
	}
	return true
}

func shadowClear(l garden.Layout) bool {
	for y := 0.0; y < garden.WorldH; y += 0.05 {
		for x := 0.0; x < garden.WorldW; x += 0.05 {
			if l.DrainAt(x, y) && l.TreeShadowAt(x, y) {
				return false
			}
		}
	}
	return true
}
