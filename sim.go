package main

import "math"

// Config holds the conveyor and simulation parameters (mm, s, kg).
type Config struct {
	X0, Y0, X1, Y1 float64 // layout rectangle
	Radius         float64 // turn radius
	BeltSpeed      float64 // free-flow belt speed mm/s
	PalletLen      float64 // pallet footprint along the path
	PalletWid      float64 // pallet width across the path
	MinGap         float64 // minimum clearance between pallets
	Zones          int     // number of occupancy zones along the loop
	Dt             float64 // integration step
	Duration       float64 // total simulated time
	Alpha          float64 // load-sensitivity of zone speed
	RefLoad        float64 // reference load (kg) for a fully loaded zone
	LoadStationS   float64 // arc position of the loading station
	WorkStationS   float64 // arc position of the processing station
	WorkHold       float64 // seconds a loaded pallet is held at the station
	WorkMinLoad    float64 // min load (kg) that triggers a station hold
}

func defaultConfig() Config {
	return Config{
		X0: 120, Y0: 120, X1: 1080, Y1: 600,
		Radius: 90, BeltSpeed: 120, PalletLen: 90, PalletWid: 70,
		MinGap: 26, Zones: 24, Dt: 0.05, Duration: 90,
		Alpha: 1.5, RefLoad: 900, LoadStationS: 0,
		WorkStationS: 1900, WorkHold: 2.4, WorkMinLoad: 400,
	}
}

// Pallet is one carrier on the loop.
type Pallet struct {
	ID        int
	S         float64 // arc position of the pallet centre
	Load      float64 // current load kg
	Speed     float64 // current speed mm/s (for display)
	laps      int
	prevS     float64
	heldLap   int     // lap for which the station hold was applied
	holdUntil float64 // sim time until which the pallet is held
}

// Snapshot is the full state at one instant.
type Snapshot struct {
	T     float64
	S     []float64 // pallet positions
	Load  []float64 // pallet loads
	Speed []float64 // pallet speeds
}

// ZoneStat is one zone's state at one step.
type ZoneStat struct {
	Occ   float64 // occupancy 0..1 (pallet length in zone / zone length)
	Speed float64 // mean pallet speed in zone, mm/s
}

// Sim is a deterministic fixed-step conveyor simulation.
type Sim struct {
	cfg     Config
	path    *Path
	pallets []*Pallet
	t       float64
	steps   int
	// history
	Snaps []Snapshot
	Zones [][]ZoneStat // Zones[step][zone]
	// load schedule: load assigned at the loading station per (pallet, lap)
	loadSeq func(id, lap int) float64
}

// NewSim builds the loop and places pallets evenly with initial loads.
func NewSim(cfg Config, nPallets int, loadSeq func(id, lap int) float64) *Sim {
	p := roundedRect(cfg.X0, cfg.Y0, cfg.X1, cfg.Y1, cfg.Radius)
	s := &Sim{cfg: cfg, path: p, loadSeq: loadSeq}
	pitch := p.Total / float64(nPallets)
	for i := 0; i < nPallets; i++ {
		s.pallets = append(s.pallets, &Pallet{
			ID: i, S: float64(i) * pitch, Load: loadSeq(i, 0), heldLap: -1,
		})
	}
	s.record()
	return s
}

// guardOff is the clearance beyond the turn arc where the guard begins:
// half pallet width plus a safety margin.
func (s *Sim) guardOff() float64 { return s.cfg.PalletWid/2 + 12 }

// zoneOf returns the zone index for arc position s.
func (s *Sim) zoneOf(pos float64) int {
	z := int(pos / s.path.Total * float64(s.cfg.Zones))
	if z >= s.cfg.Zones {
		z = s.cfg.Zones - 1
	}
	return z
}

// zoneLoads sums pallet loads whose centre is in each zone.
func (s *Sim) zoneLoads() []float64 {
	loads := make([]float64, s.cfg.Zones)
	for _, pl := range s.pallets {
		loads[s.zoneOf(pl.S)] += pl.Load
	}
	return loads
}

// zoneSpeed returns the belt speed in a zone given its current load.
func (s *Sim) zoneSpeed(load float64) float64 {
	f := 1 / (1 + s.cfg.Alpha*load/s.cfg.RefLoad)
	if f < 0.35 {
		f = 0.35
	}
	return s.cfg.BeltSpeed * f
}

// gapAhead returns the free distance from pallet i to the next pallet ahead,
// measured centre-to-centre along the loop minus one pallet length.
func (s *Sim) gapAhead(i int) float64 {
	n := len(s.pallets)
	a := s.pallets[i]
	b := s.pallets[(i+1)%n]
	d := b.S - a.S
	if d <= 0 {
		d += s.path.Total
	}
	return d - s.cfg.PalletLen
}

// step advances the simulation by dt (last step may be shorter).
func (s *Sim) advance(dt float64) {
	loads := s.zoneLoads()
	stationZone := s.zoneOf(s.cfg.WorkStationS)
	for _, pl := range s.pallets {
		inStation := s.zoneOf(pl.S) == stationZone
		if inStation && pl.Load >= s.cfg.WorkMinLoad && pl.heldLap != pl.laps {
			pl.heldLap = pl.laps
			pl.holdUntil = s.t + s.cfg.WorkHold
		}
	}
	// desired moves, then resolve blocking from front to back
	type move struct{ want, max float64 }
	moves := make([]move, len(s.pallets))
	for i, pl := range s.pallets {
		v := s.zoneSpeed(loads[s.zoneOf(pl.S)])
		if s.t < pl.holdUntil {
			v = 0
		}
		moves[i] = move{want: v * dt, max: math.Max(0, s.gapAhead(i)-s.cfg.MinGap)}
	}
	// iterate a few times so queues settle within the step
	adv := make([]float64, len(s.pallets))
	for iter := 0; iter < 3; iter++ {
		for i := range s.pallets {
			room := moves[i].max - adv[i]
			if room < 0 {
				room = 0
			}
			target := moves[i].want
			if target > room {
				target = room
			}
			adv[i] = target
		}
	}
	for i, pl := range s.pallets {
		pl.prevS = pl.S
		pl.S += adv[i]
		v := adv[i] / dt
		pl.Speed = v
		// loading station: crossing s=0 (wrap) starts a new lap with new load
		if pl.S >= s.path.Total {
			pl.S -= s.path.Total
			pl.laps++
			pl.Load = s.loadSeq(pl.ID, pl.laps)
		}
	}
	s.t += dt
	s.steps++
	s.record()
}

// record stores the snapshot and zone statistics for the current step.
func (s *Sim) record() {
	snap := Snapshot{T: s.t, S: make([]float64, len(s.pallets)),
		Load: make([]float64, len(s.pallets)), Speed: make([]float64, len(s.pallets))}
	for i, pl := range s.pallets {
		snap.S[i], snap.Load[i], snap.Speed[i] = pl.S, pl.Load, pl.Speed
	}
	s.Snaps = append(s.Snaps, snap)

	zs := make([]ZoneStat, s.cfg.Zones)
	zoneLen := s.path.Total / float64(s.cfg.Zones)
	for z := 0; z < s.cfg.Zones; z++ {
		n := 0
		sp := 0.0
		for _, pl := range s.pallets {
			if s.zoneOf(pl.S) == z {
				n++
				sp += pl.Speed
			}
		}
		occ := float64(n) * s.cfg.PalletLen / zoneLen
		if occ > 1 {
			occ = 1
		}
		if n > 0 {
			sp /= float64(n)
		}
		zs[z] = ZoneStat{Occ: occ, Speed: sp}
	}
	s.Zones = append(s.Zones, zs)
}

// AdvanceTo advances the sim to exactly time t using uniform Dt steps plus
// one final shorter step, so a paused render lands exactly on the timeline.
func (s *Sim) AdvanceTo(t float64) {
	for s.t < t-1e-9 {
		dt := s.cfg.Dt
		if s.t+dt > t {
			dt = t - s.t
		}
		s.advance(dt)
	}
}

// Congested reports whether a zone stat counts as congestion: high occupancy
// and speed well below free-flow.
func (s *Sim) Congested(zs ZoneStat) bool {
	return zs.Occ > 0.55 && zs.Speed < 0.45*s.cfg.BeltSpeed
}

// CongestionWindow returns the start/end of the window with the most
// congested zone-steps, used for the replay animation.
func (s *Sim) CongestionWindow(win float64) (float64, float64) {
	wsteps := int(win / s.cfg.Dt)
	if wsteps < 1 {
		wsteps = 1
	}
	best, bestScore := 0, -1
	for i := 0; i+wsteps <= len(s.Zones); i++ {
		score := 0
		for j := i; j < i+wsteps; j++ {
			for _, zs := range s.Zones[j] {
				if s.Congested(zs) {
					score++
				}
			}
		}
		if score > bestScore {
			bestScore, best = score, i
		}
	}
	t0 := float64(best) * s.cfg.Dt
	return t0, t0 + float64(wsteps)*s.cfg.Dt
}
