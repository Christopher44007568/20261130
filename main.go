package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "artifacts/solar-study.png", "output PNG path")
	flag.Parse()

	img, err := buildStudy()
	if err != nil {
		fmt.Fprintf(os.Stderr, "solar study: %v\n", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output directory: %v\n", err)
		os.Exit(1)
	}
	if err := writePNG(*out, img); err != nil {
		fmt.Fprintf(os.Stderr, "write PNG: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%dx%d)\n", *out, img.W, img.H)
}
