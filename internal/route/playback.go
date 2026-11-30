package route

import "math"

// Playback owns the single simulation clock used by the route cursor and the
// four rendered frames. Advance is a no-op while paused.
type Playback struct {
	track   *Track
	time    float64
	playing bool
}

func NewPlayback(track *Track) *Playback {
	return &Playback{track: track, playing: true}
}

func (p *Playback) Time() float64        { return p.time }
func (p *Playback) Playing() bool        { return p.playing }
func (p *Playback) Duration() float64    { return p.track.Duration() }
func (p *Playback) State() State         { return p.track.AtTime(p.time) }
func (p *Playback) Play()                { p.playing = true }
func (p *Playback) Pause()               { p.playing = false }
func (p *Playback) Toggle()              { p.playing = !p.playing }
func (p *Playback) Seek(seconds float64) { p.time = wrapTime(seconds, p.track.Duration()) }

func (p *Playback) Advance(dt float64) {
	if !p.playing || dt <= 0 {
		return
	}
	p.time = wrapTime(p.time+dt, p.track.Duration())
}

// FrameStates samples all four panels from the playback clock in one call.
func (p *Playback) FrameStates(count int, step float64) []State {
	out := make([]State, count)
	for i := range out {
		out[i] = p.track.AtTime(p.time + float64(i)*step)
	}
	return out
}

func wrapTime(seconds, duration float64) float64 {
	if duration <= 0 {
		return 0
	}
	out := math.Mod(seconds, duration)
	if out < 0 {
		out += duration
	}
	return out
}
