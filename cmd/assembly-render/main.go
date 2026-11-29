package main

import (
	"flag"
	"fmt"
	"os"

	"assemblyview/internal/assembly"
)

func main() {
	input := flag.String("in", "examples/gearbox.json", "assembly JSON input")
	output := flag.String("out", "out", "directory for SVG and layout report")
	flag.Parse()

	doc, err := assembly.Load(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "assembly-render:", err)
		os.Exit(1)
	}
	result, err := assembly.Export(doc, *output)
	if err != nil {
		fmt.Fprintln(os.Stderr, "assembly-render:", err)
		os.Exit(1)
	}

	fmt.Printf("%s\n", doc.Title)
	for _, mode := range []assembly.Mode{assembly.ModeAssembled, assembly.ModeExploded, assembly.ModeDetail} {
		scene := result.Scenes[mode]
		fmt.Printf("  %-9s %d labels, %d axes", mode, len(scene.Labels), len(scene.Axes))
		if len(scene.Warnings) > 0 {
			fmt.Printf(", %d layout warnings", len(scene.Warnings))
		}
		fmt.Println()
		for _, warning := range scene.Warnings {
			fmt.Fprintln(os.Stderr, "warning:", warning)
		}
	}
	fmt.Printf("wrote %d files to %s\n", len(result.Files), result.Directory)
}
