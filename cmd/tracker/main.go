package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"tracker/internal/render"
	"tracker/internal/tracking"
)

func main() {
	inDir := flag.String("input", "artifacts/plate", "directory containing plate image frames")
	outDir := flag.String("out", "artifacts", "artifact output directory")
	generate := flag.Bool("generate", false, "regenerate the deterministic demo plate sequence")
	frames := flag.Int("frames", 100, "number of generated frames when -generate is used")
	flag.Parse()

	if err := run(*inDir, *outDir, *generate, *frames); err != nil {
		fmt.Fprintln(os.Stderr, "tracker:", err)
		os.Exit(1)
	}
}

func run(inDir, outDir string, generate bool, frameCount int) error {
	paths, err := listFrames(inDir)
	if generate || err != nil || len(paths) == 0 {
		if err := generateDemo(inDir, frameCount); err != nil {
			return fmt.Errorf("generate plate: %w", err)
		}
		paths, err = listFrames(inDir)
		if err != nil {
			return err
		}
	}
	for _, sub := range []string{"plate", "wireframe", "composite"} {
		if err := os.MkdirAll(filepath.Join(outDir, sub), 0o755); err != nil {
			return err
		}
		outSub := filepath.Join(outDir, sub)
		if sub == "plate" && sameDir(inDir, outSub) {
			continue
		}
		if err := clearPNGs(outSub); err != nil {
			return err
		}
	}

	tracker, err := tracking.New(tracking.DefaultConfig())
	if err != nil {
		return err
	}
	for i, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		img, _, err := image.Decode(f)
		_ = f.Close()
		if err != nil {
			return fmt.Errorf("decode %s: %w", path, err)
		}
		snap := tracker.Process(img)
		base := fmt.Sprintf("frame_%03d.png", i)
		if err := writePNG(filepath.Join(outDir, "plate", base), render.PlateCopy(img)); err != nil {
			return err
		}
		if err := writePNG(filepath.Join(outDir, "wireframe", base), render.Wireframe(img, snap)); err != nil {
			return err
		}
		if err := writePNG(filepath.Join(outDir, "composite", base), render.Composite(img, snap)); err != nil {
			return err
		}
		fmt.Printf("frame %03d shot=%d visible=%d inliers=%d rmse=%.2f cut=%v\n",
			snap.Frame, snap.Shot, len(snap.Candidates), snap.Visible, snap.RMSE, snap.Cut)
	}
	return nil
}

func listFrames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}

func clearPNGs(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".png") {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return pngEncode(f, img)
}

func sameDir(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	return errA == nil && errB == nil && filepath.Clean(aa) == filepath.Clean(bb)
}
