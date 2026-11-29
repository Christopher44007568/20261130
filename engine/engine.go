// Package engine turns a validated schedule into animation frames.
//
// The engine enforces three invariants required by the construction
// animation:
//
//   - A component appears only when its schedule sequence is reached, so
//     appearance order always matches the progress table.
//   - Once installed, a component stays installed for every later frame;
//     completed work never disappears.
//   - Components that have not been installed never cast shadows.
//
// Filters narrow the displayed subset but they do not advance or delay
// installation: sequence N means exactly the first N scheduled components
// are installed, regardless of which of them pass the filters.
package engine

import (
	"fmt"

	"siteanim/schedule"
)

// Frame is one renderable animation step.
type Frame struct {
	// Step counts from zero (empty site) to TotalSteps (complete model).
	Step int
	// Installed is the number of schedule components installed so far.
	Installed int
	// Visible lists components that are both installed and pass the filters.
	Visible []schedule.Component
	// ShadowCasters are the visible components eligible to cast a shadow.
	ShadowCasters []schedule.Component
}

// Engine drives playback of one schedule with one fixed filter set.
type Engine struct {
	sched   *schedule.Schedule
	filters schedule.Filters

	step   int
	active map[string]bool
}

// New constructs an engine and validates the referenced filter values.
func New(s *schedule.Schedule, f schedule.Filters) (*Engine, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if err := validateFilters(s, f); err != nil {
		return nil, err
	}
	return &Engine{
		sched:   s,
		filters: f,
		active:  make(map[string]bool),
	}, nil
}

func validateFilters(s *schedule.Schedule, f schedule.Filters) error {
	known := map[string]map[string]bool{
		"floor": {}, "type": {}, "batch": {},
	}
	for _, c := range s.Components {
		known["floor"][c.Floor] = true
		known["type"][c.Type] = true
		known["batch"][c.Batch] = true
	}
	for _, v := range f.Floors {
		if !known["floor"][v] {
			return fmt.Errorf("unknown floor filter %q", v)
		}
	}
	for _, v := range f.Types {
		if !known["type"][v] {
			return fmt.Errorf("unknown type filter %q", v)
		}
	}
	for _, v := range f.Batches {
		if !known["batch"][v] {
			return fmt.Errorf("unknown batch filter %q", v)
		}
	}
	return nil
}

// TotalSteps is the number of installation steps, equal to component count.
func (e *Engine) TotalSteps() int { return len(e.sched.Components) }

// Step returns the current step number.
func (e *Engine) Step() int { return e.step }

// JumpTo advances (or rewinds) to step n, installing exactly the first n
// schedule components. The visible set of every later frame is a superset
// of earlier ones once the same filters are applied.
func (e *Engine) JumpTo(n int) (Frame, error) {
	if n < 0 || n > e.TotalSteps() {
		return Frame{}, fmt.Errorf("step %d out of range [0,%d]", n, e.TotalSteps())
	}
	e.step = n
	e.active = make(map[string]bool, n)
	for _, c := range e.sched.Components[:n] {
		e.active[c.ID] = true
	}
	return e.frame(), nil
}

// Next installs the next scheduled component. It returns io.EOF-like false
// when the animation is complete.
func (e *Engine) Next() (Frame, bool) {
	if e.step >= e.TotalSteps() {
		return Frame{}, false
	}
	c := e.sched.Components[e.step]
	e.active[c.ID] = true
	e.step++
	return e.frame(), true
}

// IsInstalled reports installation state for an arbitrary component ID.
func (e *Engine) IsInstalled(id string) bool { return e.active[id] }

func (e *Engine) frame() Frame {
	f := Frame{Step: e.step, Installed: e.step}
	for _, c := range e.sched.Components[:e.step] {
		if !e.filters.Matches(c) {
			continue
		}
		f.Visible = append(f.Visible, c)
		// Only installed, displayed geometry casts shadows.
		f.ShadowCasters = append(f.ShadowCasters, c)
	}
	return f
}

// PhaseEndFrames returns the frame captured at the end of each of the four
// construction phases, used for the four thumbnail renders.
func (e *Engine) PhaseEndFrames() []Frame {
	ends := e.sched.PhaseEndSequence()
	frames := make([]Frame, 0, 4)
	for _, p := range schedule.Phases() {
		f, err := e.JumpTo(ends[p])
		if err != nil {
			panic(err) // schedule validation guarantees these sequences exist
		}
		frames = append(frames, f)
	}
	return frames
}

// ReplayAll rebuilds every frame from zero to completion and returns them
// in order. It never mutates persistent state beyond leaving the engine at
// the final step.
func (e *Engine) ReplayAll() []Frame {
	frames := make([]Frame, 0, e.TotalSteps()+1)
	f, _ := e.JumpTo(0)
	frames = append(frames, f)
	for range e.sched.Components {
		f, ok := e.Next()
		if !ok {
			break
		}
		frames = append(frames, f)
	}
	return frames
}
