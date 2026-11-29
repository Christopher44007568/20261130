package main

import (
	"flag"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// loadSchedule models changing load per pallet per lap: a heavy wave on
// laps 1-2, lighter mixed loads otherwise.
func loadSchedule(id, lap int) float64 {
	base := 120 + 60*float64((id*7)%5)
	switch {
	case lap == 1 && id%3 != 1:
		return 520 + 40*float64((id*5)%6)
	case lap == 2 && id%4 == 0:
		return 600 + 30*float64(id%5)
	case lap >= 3:
		return 150 + 90*float64((id*3+lap)%4)
	}
	return base
}

func main() {
	out := flag.String("out", "out", "output directory")
	frameT := flag.Float64("t", -1, "frame time in s (-1 = congestion peak)")
	dur := flag.Float64("dur", 90, "simulation duration s")
	nPallets := flag.Int("pallets", 14, "number of pallets")
	paused := flag.Bool("paused", true, "label the single frame as paused")
	flag.Parse()

	cfg := defaultConfig()
	cfg.Duration = *dur

	sim := NewSim(cfg, *nPallets, loadSchedule)
	sim.AdvanceTo(cfg.Duration)

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	ok := true
	ok = checkGuards(sim) && ok
	ok = checkPauseConsistency(cfg, *nPallets, sim) && ok

	// single frame at t (fresh sim -> proves paused frame matches timeline)
	t0, t1 := sim.CongestionWindow(12)
	t := *frameT
	if t < 0 {
		t = (t0 + t1) / 2
	}
	fs := NewSim(cfg, *nPallets, loadSchedule)
	fs.AdvanceTo(t)
	writePNG(filepath.Join(*out, "frame.png"), renderFrame(fs, *paused))

	// congestion replay gif
	g := renderReplay(sim, t0, t1, 0.25)
	w, err := os.Create(filepath.Join(*out, "replay.gif"))
	if err != nil {
		fail(err)
	}
	if err := gif.EncodeAll(w, g); err != nil {
		fail(err)
	}
	w.Close()

	// top view
	writePNG(filepath.Join(*out, "topview.png"), renderTopView(sim))

	fmt.Printf("loop length      : %.0f mm\n", sim.path.Total)
	fmt.Printf("simulated        : %.1f s (%d steps, dt=%.2f)\n", cfg.Duration, len(sim.Zones), cfg.Dt)
	fmt.Printf("congestion window: %.1f .. %.1f s\n", t0, t1)
	fmt.Printf("frame at t=%.2f s -> %s\n", t, filepath.Join(*out, "frame.png"))
	fmt.Printf("replay           -> %s\n", filepath.Join(*out, "replay.gif"))
	fmt.Printf("top view         -> %s\n", filepath.Join(*out, "topview.png"))
	if !ok {
		fmt.Println("CHECKS: FAIL")
		os.Exit(1)
	}
	fmt.Println("CHECKS: PASS")
}

// checkGuards verifies no pallet corner ever enters a turn guard.
func checkGuards(sim *Sim) bool {
	guards := sim.path.Guards(sim.guardOff())
	worst := math.Inf(1)
	bad := 0
	for _, snap := range sim.Snaps {
		for i := range snap.S {
			pt, ang := sim.path.At(snap.S[i])
			corners := rectRot(pt, ang, sim.cfg.PalletLen/2, sim.cfg.PalletWid/2)
			corners = append(corners, pt)
			for _, c := range corners {
				for _, g := range guards {
					if !g.InSpan(c) {
						continue
					}
					if d := g.Clearance(c); d < worst {
						worst = d
					}
					if g.Contains(c) {
						bad++
					}
				}
			}
		}
	}
	fmt.Printf("guard check      : %d violations (min clearance to guard: %.1f mm)\n", bad, worst)
	return bad == 0
}

// checkPauseConsistency re-simulates to grid and off-grid times and confirms
// positions match the recorded timeline.
func checkPauseConsistency(cfg Config, n int, sim *Sim) bool {
	maxErr := 0.0
	for _, t := range []float64{10, 25.5, 37.317, 52.05, 88.9} {
		if t > cfg.Duration {
			continue
		}
		fs := NewSim(cfg, n, loadSchedule)
		fs.AdvanceTo(t)
		got := fs.Snaps[len(fs.Snaps)-1]
		k := int(math.Round(t / cfg.Dt))
		if k >= len(sim.Snaps) {
			k = len(sim.Snaps) - 1
		}
		ref := sim.Snaps[k]
		tol := cfg.BeltSpeed * cfg.Dt // one step of slack for off-grid times
		for i := range got.S {
			d := math.Abs(got.S[i] - ref.S[i])
			if d > sim.path.Total/2 {
				d = sim.path.Total - d
			}
			if d > maxErr {
				maxErr = d
			}
			if d > tol {
				fmt.Printf("pause check      : FAIL t=%.3f pallet %d off by %.2f mm\n", t, i, d)
				return false
			}
		}
	}
	fmt.Printf("pause check      : max deviation vs timeline %.3f mm\n", maxErr)
	return true
}

func writePNG(path string, img *image.RGBA) {
	w, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer w.Close()
	if err := png.Encode(w, img); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
