package main

// PipeSpec is the concentric multi-layer geometry of an insulated pipe run.
// Radii are strictly nested: 0 < MediumR < WallR < InsulR.
type PipeSpec struct {
	MediumR float64
	WallR   float64
	InsulR  float64
	Length  float64

	ValveStart float64
	ValveEnd   float64
	ValveGap   float64
}

func DefaultSpec() PipeSpec {
	return PipeSpec{
		MediumR:    30,
		WallR:      38,
		InsulR:     62,
		Length:     560,
		ValveStart: 250,
		ValveEnd:   330,
		ValveGap:   6,
	}
}

// InsulationSegments returns the x-intervals where insulation exists.
// Insulation always stops ValveGap short of the valve body so it can
// never penetrate the valve.
func (p PipeSpec) InsulationSegments() [][2]float64 {
	var segs [][2]float64
	candidates := [][2]float64{
		{0, p.ValveStart - p.ValveGap},
		{p.ValveEnd + p.ValveGap, p.Length},
	}
	for _, s := range candidates {
		if s[1] > s[0] {
			segs = append(segs, s)
		}
	}
	return segs
}

// InsulationClearOfValve verifies no insulation interval intersects the
// valve body interval.
func (p PipeSpec) InsulationClearOfValve() bool {
	for _, s := range p.InsulationSegments() {
		if s[0] < p.ValveEnd && s[1] > p.ValveStart {
			return false
		}
	}
	return true
}
