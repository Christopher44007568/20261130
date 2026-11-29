package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	spec := DefaultSpec()
	if !spec.InsulationClearOfValve() {
		fmt.Fprintln(os.Stderr, "geometry error: insulation penetrates valve")
		os.Exit(1)
	}
	outDir := "out"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	views := map[string]*Canvas{
		"section.svg":      renderSection(spec),
		"longitudinal.svg": renderLongitudinal(spec),
		"joint.svg":        renderJoint(spec),
	}
	for name, c := range views {
		path := filepath.Join(outDir, name)
		if err := os.WriteFile(path, []byte(c.String()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
