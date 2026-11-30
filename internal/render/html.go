package render

import (
	"fmt"
	"math"
	"strings"

	"roadtrace/internal/route"
)

// SceneHTML is an atomic render of the four frames, route cursor and speed
// band. The browser swaps this one fragment, so pause can never leave the
// cursor on a different timestamp from the vehicles.
func (r *Renderer) SceneHTML(baseTime float64) string {
	frames := r.Frames(baseTime)
	state := r.Track.AtTime(baseTime)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="scene-fragment" data-time="%.4f" data-speed="%.4f" data-progress="%.5f">`,
		state.Time, state.Speed, state.Progress)
	b.WriteString(`<div class="frame-grid">`)
	for _, frame := range frames {
		frameState := r.Track.AtTime(baseTime + frame.Offset)
		fmt.Fprintf(&b, `<article class="frame-card">
<div class="frame-top"><span class="frame-index">SAMPLE %02d</span><span class="frame-tag">SPLINE LOCK</span></div>
<div class="frame-shot">%s</div>
<div class="frame-bottom"><span>heading %05.1f°</span><span>%4.1f km/h</span><span>elev %6.2f m</span></div>
</article>`, frame.Index+1, frame.SVG,
			heading(frame.State.Pose.Forward), frameState.Speed*3.6, frame.State.Pose.Position.Y)
	}
	b.WriteString(`</div>`)
	b.WriteString(r.speedBand(baseTime, state))
	b.WriteString(`</div>`)
	return b.String()
}

func heading(forward route.Vec3) float64 {
	out := math.Atan2(forward.X, forward.Z) * 180 / math.Pi
	if out < 0 {
		out += 360
	}
	return out
}

func (r *Renderer) speedBand(baseTime float64, state route.State) string {
	const (
		x0    = 22.0
		width = 956.0
		y     = 28.0
		bandH = 27.0
	)
	profile := r.Track.Profile(64)
	var b strings.Builder
	b.WriteString(`<section class="telemetry">`)
	b.WriteString(`<div class="telemetry-head"><div><span class="eyebrow">ROUTE SPEED BAND</span><h2>曲率驱动速度 / curvature-derived pace</h2></div>`)
	b.WriteString(`<div class="speed-readout"><span id="speedReadout">`)
	fmt.Fprintf(&b, "%.1f", state.Speed*3.6)
	b.WriteString(`</span><small>KM/H</small></div></div>`)
	b.WriteString(`<svg class="speed-svg" viewBox="0 0 1000 92" role="img" aria-label="Route speed colour band">`)
	b.WriteString(`<defs><filter id="cursorGlow" x="-100%" y="-100%" width="300%" height="300%"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter></defs>`)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="7" fill="#11191d" stroke="#26363a"/>`, x0, y, width, bandH)
	for i := 0; i < len(profile)-1; i++ {
		x1 := x0 + profile[i].Progress*width
		x2 := x0 + profile[i+1].Progress*width
		fmt.Fprintf(&b, `<rect x="%.2f" y="%.1f" width="%.2f" height="%.1f" fill="%s"/>`,
			x1, y+2, x2-x1-1.1, bandH-4, speedBandColor(profile[i].Speed))
	}
	for i := 0; i < FrameCount; i++ {
		frameState := r.Track.AtTime(baseTime + float64(i)*FrameStep)
		x := x0 + frameState.Progress*width
		fmt.Fprintf(&b, `<line x1="%.2f" y1="%.1f" x2="%.2f" y2="%.1f" stroke="#eef2e6" stroke-width="1.2" opacity=".65"/>`,
			x, y-5, x, y+bandH+5)
		fmt.Fprintf(&b, `<text x="%.2f" y="%.1f" fill="#aebbb5" font-size="9" text-anchor="middle" font-family="ui-monospace,monospace">%02d</text>`,
			x, y+bandH+16, i+1)
	}
	cursorX := x0 + state.Progress*width
	fmt.Fprintf(&b, `<line x1="%.2f" y1="%.1f" x2="%.2f" y2="%.1f" stroke="#fff4cf" stroke-width="3" filter="url(#cursorGlow)"/>`,
		cursorX, y-10, cursorX, y+bandH+8)
	fmt.Fprintf(&b, `<path d="M %.2f %.1f l -7 -8 l 14 0 z" fill="#fff4cf"/>`, cursorX, y-6)
	labelX, labelAnchor := cursorX, "middle"
	if cursorX < x0+78 {
		labelX, labelAnchor = cursorX+4, "start"
	} else if cursorX > x0+width-78 {
		labelX, labelAnchor = cursorX-4, "end"
	}
	fmt.Fprintf(&b, `<text x="%.2f" y="11" fill="#fff4cf" font-size="10" font-weight="700" text-anchor="%s" font-family="ui-monospace,monospace">ROUTE CURSOR</text>`,
		labelX, labelAnchor)
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#82928e" font-size="9" font-family="ui-monospace,monospace">0 m</text>`, x0, y+bandH+32)
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#82928e" font-size="9" text-anchor="end" font-family="ui-monospace,monospace">%.0f m</text>`,
		x0+width, y+bandH+32, r.Track.TotalDistance())
	b.WriteString(`</svg>`)
	b.WriteString(`<div class="band-legend"><span><i class="swatch slow"></i>SLOW 7.2</span><span><i class="swatch cruise"></i>CRUISE</span><span><i class="swatch fast"></i>FAST 17.5</span><span class="band-note">色带按弧长采样，游标与四帧共用同一时刻</span></div>`)
	b.WriteString(`</section>`)
	return b.String()
}
