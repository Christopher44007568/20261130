// Package schedule loads and validates construction progress tables.
//
// The progress table is the single source of truth for the animation:
// every component has a sequence number, and a component may only appear
// once its sequence has been reached.
package schedule

import (
	"errors"
	"fmt"
	"io"
)

// Phase is one of the four canonical construction stages.
type Phase string

const (
	PhaseFoundation     Phase = "FOUNDATION"
	PhaseSubstructure   Phase = "SUBSTRUCTURE"
	PhaseSuperstructure Phase = "SUPERSTRUCTURE"
	PhaseTopping        Phase = "TOPPING"
)

// Phases returns the four stages in chronological order.
func Phases() []Phase {
	return []Phase{PhaseFoundation, PhaseSubstructure, PhaseSuperstructure, PhaseTopping}
}

// Component is one scheduled, drawable building element.
type Component struct {
	ID       string
	Type     string
	Floor    string
	Batch    string
	Phase    Phase
	Sequence int

	// Isometric world coordinates, expressed in grid units.
	// X runs east, Y runs north, Z is vertical.
	X, Y, Z float64
	// DX, DY, DZ are the component dimensions along each axis.
	DX, DY, DZ float64
}

// Filters restrict which components are shown. Empty values mean no limit.
type Filters struct {
	Floors  []string
	Types   []string
	Batches []string
}

// Schedule is an ordered table of components.
type Schedule struct {
	Components []Component
}

var validPhases = map[Phase]bool{
	PhaseFoundation:     true,
	PhaseSubstructure:   true,
	PhaseSuperstructure: true,
	PhaseTopping:        true,
}

// Validate checks ordering, identifiers, geometry and phase consistency.
func (s *Schedule) Validate() error {
	if len(s.Components) == 0 {
		return errors.New("schedule contains no components")
	}
	seenID := make(map[string]bool, len(s.Components))
	seenSeq := make(map[int]bool, len(s.Components))
	for i, c := range s.Components {
		if c.ID == "" {
			return fmt.Errorf("component #%d has empty ID", i)
		}
		if seenID[c.ID] {
			return fmt.Errorf("duplicate component ID %q", c.ID)
		}
		seenID[c.ID] = true
		if c.Sequence <= 0 {
			return fmt.Errorf("component %q has non-positive sequence %d", c.ID, c.Sequence)
		}
		if seenSeq[c.Sequence] {
			return fmt.Errorf("component %q reuses sequence %d", c.ID, c.Sequence)
		}
		seenSeq[c.Sequence] = true
		if !validPhases[c.Phase] {
			return fmt.Errorf("component %q has unknown phase %q", c.ID, c.Phase)
		}
		if c.Floor == "" || c.Type == "" || c.Batch == "" {
			return fmt.Errorf("component %q must define floor, type and batch", c.ID)
		}
		if c.DX <= 0 || c.DY <= 0 || c.DZ <= 0 {
			return fmt.Errorf("component %q has non-positive dimensions", c.ID)
		}
	}
	// Sequences must be contiguous 1..N so every frame step is meaningful.
	for seq := 1; seq <= len(s.Components); seq++ {
		if !seenSeq[seq] {
			return fmt.Errorf("schedule is not contiguous: sequence %d missing", seq)
		}
	}
	if !s.phasesOrdered() {
		return errors.New("phases are not ordered FOUNDATION < SUBSTRUCTURE < SUPERSTRUCTURE < TOPPING")
	}
	return nil
}

func phaseRank(p Phase) int {
	for i, p2 := range Phases() {
		if p == p2 {
			return i
		}
	}
	return -1
}

// phasesOrdered verifies phases never move backwards as sequence grows.
func (s *Schedule) phasesOrdered() bool {
	prev := -1
	for _, c := range s.Components {
		rank := phaseRank(c.Phase)
		if rank < prev {
			return false
		}
		prev = rank
	}
	return true
}

// PhaseEndSequence returns the last sequence number belonging to each phase.
func (s *Schedule) PhaseEndSequence() map[Phase]int {
	ends := make(map[Phase]int, 4)
	for _, c := range s.Components {
		if c.Sequence > ends[c.Phase] {
			ends[c.Phase] = c.Sequence
		}
	}
	return ends
}

// Matches reports whether a component passes the active filters.
func (f Filters) Matches(c Component) bool {
	return contains(f.Floors, c.Floor) &&
		contains(f.Types, c.Type) &&
		contains(f.Batches, c.Batch)
}

func contains(list []string, v string) bool {
	if len(list) == 0 {
		return true
	}
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// ReadAndValidate consumes a reader using the supplied parser and validates it.
func ReadAndValidate(r io.Reader, parse func(io.Reader) (*Schedule, error)) (*Schedule, error) {
	s, err := parse(r)
	if err != nil {
		return nil, err
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}
