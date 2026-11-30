package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"roomcheck/internal/check"
	"roomcheck/internal/layout"
	"roomcheck/internal/render"
	"roomcheck/internal/repair"
)

func main() {
	scenePath := flag.String("scene", "", "path to scene JSON (required)")
	outDir := flag.String("out", "out", "output directory")
	noRepair := flag.Bool("no-repair", false, "only check, do not move furniture")
	asciiCells := flag.Float64("ascii-cell", 0.25, "metres per ASCII cell")
	flag.Parse()

	if *scenePath == "" {
		fmt.Fprintln(os.Stderr, "missing required -scene")
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*scenePath, *outDir, *noRepair, *asciiCells); err != nil {
		fmt.Fprintf(os.Stderr, "roomcheck: %v\n", err)
		os.Exit(1)
	}
}

func run(scenePath, outDir string, noRepair bool, asciiCell float64) error {
	scene, err := layout.LoadScene(scenePath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	before := check.Run(scene)
	highlight := collectHighlight(before)

	if err := writeTopView(filepath.Join(outDir, "topview-before.svg"), scene, before, highlight); err != nil {
		return err
	}
	if err := writeDoorZooms(outDir, "", scene, before); err != nil {
		return err
	}
	if err := writeASCII(filepath.Join(outDir, "plan-before.txt"), scene, before, asciiCell); err != nil {
		return err
	}

	var repairResult *repair.Result
	if !noRepair {
		repairResult = repair.Run(scene, before)
		after := repairResult.After
		afterHighlight := collectHighlight(after)
		if err := writeTopView(filepath.Join(outDir, "topview-after.svg"), scene, after, afterHighlight); err != nil {
			return err
		}
		if err := writeASCII(filepath.Join(outDir, "plan-after.txt"), scene, after, asciiCell); err != nil {
			return err
		}
		if err := writeDoorZooms(outDir, "after-", scene, after); err != nil {
			return err
		}
	}

	if err := writeJSON(filepath.Join(outDir, "report.json"), scene, before, repairResult); err != nil {
		return err
	}
	if err := writeHTML(filepath.Join(outDir, "index.html"), scene, before, repairResult); err != nil {
		return err
	}

	printSummary(before, repairResult)
	return nil
}

func writeTopView(path string, scene *layout.Scene, rep *check.Report, highlight map[string]bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	render.TopView(f, scene, rep, render.Options{
		ShowSweep:  true,
		ShowRoutes: true,
		Highlight:  highlight,
		Title:      scene.Name,
	})
	return nil
}

func writeDoorZooms(dir, prefix string, scene *layout.Scene, rep *check.Report) error {
	for i := range scene.Doors {
		id := scene.Doors[i].ID
		path := filepath.Join(dir, prefix+"door-"+id+".svg")
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		render.DoorZoom(f, scene, id, rep)
		f.Close()
	}
	return nil
}

func writeASCII(path string, scene *layout.Scene, rep *check.Report, cell float64) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	render.ASCII(f, scene, rep, cell)
	return nil
}

func writeJSON(path string, scene *layout.Scene, before *check.Report, rr *repair.Result) error {
	payload := map[string]any{
		"scene":  scene,
		"before": before,
	}
	if rr != nil {
		payload["repair"] = rr
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func collectHighlight(rep *check.Report) map[string]bool {
	hl := map[string]bool{}
	for _, v := range rep.Violations {
		if v.ItemA != "" {
			hl[v.ItemA] = true
		}
		if v.ItemB != "" {
			hl[v.ItemB] = true
		}
		if v.DoorID != "" {
			hl[v.DoorID] = true
		}
	}
	return hl
}

func printSummary(before *check.Report, rr *repair.Result) {
	fmt.Printf("check: %d blocking, %d warnings\n", before.BlockCount, before.WarnCount)
	if rr == nil {
		return
	}
	status := "FAILED"
	if rr.Success {
		status = "OK"
	}
	fmt.Printf("repair: %s after %d iteration(s), %d move(s), room contour changed: %t\n",
		status, rr.Iterations, len(rr.Moves), rr.RoomChanged)
	if rr.After != nil {
		fmt.Printf("after:  %d blocking, %d warnings\n", rr.After.BlockCount, rr.After.WarnCount)
	}
}
