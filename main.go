package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	metadataPath := flag.String("metadata", "metadata/A014_C003.json", "authoritative clip metadata")
	outputDir := flag.String("out", "artifacts", "directory for PNGs and render manifest")
	flag.Parse()

	clip, err := LoadClip(*metadataPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "slateboard:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*outputDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "slateboard:", err)
		os.Exit(1)
	}
	manifest, err := RenderSet(clip, *outputDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "slateboard:", err)
		os.Exit(1)
	}
	if err := WriteManifest(filepath.Join(*outputDir, "render_manifest.json"), manifest); err != nil {
		fmt.Fprintln(os.Stderr, "slateboard:", err)
		os.Exit(1)
	}

	for _, render := range manifest.Renders {
		fmt.Printf("%s  %-10s  TC %s  frame %06d  shot %s\n",
			render.File, render.State, render.Timecode, render.FrameNumber, render.Shot)
	}
}
