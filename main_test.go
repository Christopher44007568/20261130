package main

import "testing"

func runSim(t *testing.T) *Sim {
	cfg := defaultConfig()
	cfg.Duration = 30
	sim := NewSim(cfg, 13, loadSchedule)
	sim.AdvanceTo(cfg.Duration)
	return sim
}

// Pallets must never penetrate a turn guard, across the whole run.
func TestGuardsNeverViolated(t *testing.T) {
	sim := runSim(t)
	guards := sim.path.Guards(sim.guardOff())
	for _, snap := range sim.Snaps {
		for i := range snap.S {
			pt, ang := sim.path.At(snap.S[i])
			corners := append(rectRot(pt, ang, sim.cfg.PalletLen/2, sim.cfg.PalletWid/2), pt)
			for _, c := range corners {
				for _, g := range guards {
					if g.Contains(c) {
						t.Fatalf("t=%.2f pallet %d corner %v inside guard", snap.T, i, c)
					}
				}
			}
		}
	}
}

// A paused render at any time must match the recorded timeline.
func TestPauseConsistency(t *testing.T) {
	cfg := defaultConfig()
	cfg.Duration = 30
	sim := NewSim(cfg, 13, loadSchedule)
	sim.AdvanceTo(cfg.Duration)
	for _, tt := range []float64{5, 12.34, 27.05} {
		fs := NewSim(cfg, 13, loadSchedule)
		fs.AdvanceTo(tt)
		got := fs.Snaps[len(fs.Snaps)-1]
		k := int(tt / cfg.Dt)
		ref := sim.Snaps[k]
		tol := cfg.BeltSpeed * cfg.Dt
		for i := range got.S {
			d := got.S[i] - ref.S[i]
			if d < 0 {
				d = -d
			}
			if d > sim.path.Total/2 {
				d = sim.path.Total - d
			}
			if d > tol {
				t.Fatalf("t=%.3f pallet %d off timeline by %.2f mm", tt, i, d)
			}
		}
	}
}

// The run must produce at least one congested zone so the replay and
// heatmap have something to show.
func TestCongestionOccurs(t *testing.T) {
	sim := runSim(t)
	n := 0
	for _, zs := range sim.Zones {
		for _, z := range zs {
			if sim.Congested(z) {
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no congestion detected in 30 s run")
	}
}

// Pallets must never overtake: gap ahead stays above the minimum.
func TestNoOvertake(t *testing.T) {
	sim := runSim(t)
	for _, snap := range sim.Snaps {
		for i := range snap.S {
			j := (i + 1) % len(snap.S)
			d := snap.S[j] - snap.S[i]
			if d <= 0 {
				d += sim.path.Total
			}
			if gap := d - sim.cfg.PalletLen; gap < sim.cfg.MinGap-1e-6 {
				t.Fatalf("t=%.2f pallet %d gap %.2f below min", snap.T, i, gap)
			}
		}
	}
}
