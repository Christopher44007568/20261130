package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// seasonScale maps a season name to a discharge multiplier. Only the water
// surface width responds to it; channel topology is fixed.
var seasonScale = map[string]float64{
	"dry":    0.55,
	"normal": 1.0,
	"wet":    1.6,
}

func main() {
	out := flag.String("out", "out", "output directory for PNG views")
	season := flag.String("season", "normal", "dry | normal | wet (affects water width only)")
	seed := flag.Uint64("seed", 20261130, "terrain random seed")
	size := flag.Int("size", 256, "DEM grid size (square)")
	threshold := flag.Float64("threshold", 120, "flow accumulation threshold (cells) for channel heads")
	flag.Parse()
	scale, ok := seasonScale[*season]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown season %q (want dry|normal|wet)\n", *season)
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dem := GenerateDEM(*size, *size, *seed)
	filled := PriorityFill(dem)
	dir := FlowDir(filled, dem.W, dem.H)
	acc := FlowAccum(filled, dir, dem.W, dem.H)
	net := ExtractNetwork(dir, acc, dem.W, dem.H, *threshold)
	fmt.Printf("terrain %dx%d, %d reaches extracted\n", dem.W, dem.H, len(net.Segs))
	obs := NewObservedNet(net)
	obs.InjectErrors(dem, *seed, 3, 3)
	errs := obs.Validate(dem, filled)
	backflow, ridge := 0, 0
	for _, e := range errs {
		if e.Kind == ErrBackflow {
			backflow++
		} else {
			ridge++
		}
	}
	fmt.Printf("validation: %d issues (%d backflow, %d ridge-crossing) in %d reaches\n",
		len(errs), backflow, ridge, countBadReaches(errs))
	views := []struct {
		name string
		v    *View
	}{
		{"overview", RenderOverview(dem, obs, scale, 3)},
		{"confluence", RenderConfluence(dem, obs, scale, 64, 10)},
		{"errors", RenderErrors(dem, obs, errs, 3)},
	}
	for _, vw := range views {
		path := filepath.Join(*out, vw.name+".png")
		if err := vw.v.Save(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}

func countBadReaches(errs []SegError) int {
	seen := make(map[int]bool)
	for _, e := range errs {
		seen[e.SegID] = true
	}
	return len(seen)
}
