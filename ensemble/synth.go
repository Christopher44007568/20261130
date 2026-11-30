package ensemble

import (
	"math"
	"math/rand"
	"time"

	"ensglobe/geo"
)

// SynthConfig controls the deterministic storm-ensemble generator.
type SynthConfig struct {
	Members   int
	Steps     int
	Step      time.Duration
	BaseStart geo.LatLon
	Seed      int64
}

// DefaultSynth returns a realistic-looking cyclone setup spanning the Pacific.
func DefaultSynth() SynthConfig {
	return SynthConfig{
		Members:   16,
		Steps:     16,
		Step:      6 * time.Hour,
		BaseStart: geo.LatLon{Lat: 14, Lon: 132},
		Seed:      20261130,
	}
}

// Generate builds members with staggered issue times and mixed cadences to
// exercise the time-alignment path. Two deliberately extreme members become
// the preserved but de-emphasized outliers.
func Generate(cfg SynthConfig) ([]Member, time.Time) {
	rng := rand.New(rand.NewSource(cfg.Seed))
	t0 := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	members := make([]Member, cfg.Members)
	for m := 0; m < cfg.Members; m++ {
		// Members arrive at different issue times and report on different grids.
		issue := time.Duration((m%3)-1) * 3 * time.Hour
		cadence := cfg.Step
		if m%4 == 1 {
			cadence = 3 * time.Hour
		}
		length := cfg.Steps
		if m%5 == 2 {
			length -= 2
		}
		samples := make([]Sample, 0, length)
		phase := rng.Float64() * 2 * math.Pi
		bend := (rng.Float64() - 0.5) * 0.22
		drift := (rng.Float64() - 0.5) * 0.012
		outlier := m == cfg.Members-1 || m == cfg.Members-2
		for k := 0; k < length; k++ {
			t := t0.Add(issue).Add(time.Duration(k) * cadence)
			p := basePoint(cfg.BaseStart, k)
			// Smooth member-specific meander plus accumulated divergence.
			grow := float64(k) / float64(cfg.Steps)
			dLat := 1.3*math.Sin(phase+0.55*float64(k))*grow + drift*float64(k*k)*0.25
			dLon := -1.7*math.Cos(phase+0.4*float64(k))*grow + bend*float64(k)*1.4
			if outlier {
				sign := 1.0
				if m == cfg.Members-2 {
					sign = -1
				}
				dLat += sign * (4.2 + 2.0*grow)
				dLon -= sign * 2.6 * grow
			}
			samples = append(samples, Sample{
				Time: t,
				Pos:  geo.LatLon{Lat: p.Lat + dLat, Lon: wrapLon(p.Lon + dLon)},
			})
		}
		members[m] = Member{ID: m, Samples: samples}
	}
	return members, t0
}

// basePoint is the deterministic control track: a recurving Pacific storm.
func basePoint(start geo.LatLon, k int) geo.LatLon {
	f := float64(k)
	lat := start.Lat + 0.85*f + 0.10*f*f
	lon := start.Lon + 4.1*f - 0.20*f*f
	return geo.LatLon{Lat: lat, Lon: wrapLon(lon)}
}

func wrapLon(lon float64) float64 {
	for lon > 180 {
		lon -= 360
	}
	for lon < -180 {
		lon += 360
	}
	return lon
}
