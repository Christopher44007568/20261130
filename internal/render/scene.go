package render

import (
	"fmt"
	"math"
	"strings"

	"roadtrace/internal/route"
)

const (
	FrameWidth  = 800
	FrameHeight = 430
	FrameCount  = 4
	FrameStep   = 0.36
)

type Renderer struct {
	Track *route.Track
}

type Frame struct {
	Index  int
	Offset float64
	State  route.State
	Car    route.Vehicle
	SVG    string
}

func New(track *route.Track) *Renderer {
	return &Renderer{Track: track}
}

func (r *Renderer) Frames(baseTime float64) []Frame {
	frames := make([]Frame, FrameCount)
	for i := range frames {
		offset := float64(i) * FrameStep
		state := r.Track.AtTime(baseTime + offset)
		car := r.Track.PlaceVehicle(state)
		frames[i] = Frame{
			Index:  i,
			Offset: offset,
			State:  state,
			Car:    car,
			SVG:    r.frameSVG(i, offset, state, car),
		}
	}
	return frames
}

func (r *Renderer) frameSVG(index int, offset float64, state route.State, car route.Vehicle) string {
	cam := chaseCamera(car)
	polys := r.terrain(car)
	polys = append(polys, r.scenery(car)...)
	polys = append(polys, r.roadFurniture(car)...)
	polys = addVehicle(polys, car)
	geometry := cam.drawPolygons(polys)

	speedHex := speedColor(state.Speed)
	heading := math.Atan2(state.Pose.Forward.X, state.Pose.Forward.Z) * 180 / math.Pi
	if heading < 0 {
		heading += 360
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="frame-svg" viewBox="0 0 %d %d" role="img" aria-label="Frame %d, time plus %.2f seconds">`,
		FrameWidth, FrameHeight, index+1, offset)
	fmt.Fprintf(&b, `<title>Frame %d · t+%.2f s · %.1f km/h</title>`, index+1, offset, state.Speed*3.6)
	b.WriteString(frameBackground(index))
	b.WriteString(`<g class="scene">`)
	b.WriteString(geometry)
	b.WriteString(`</g>`)
	fmt.Fprintf(&b, `<g font-family="ui-monospace,SFMono-Regular,Menlo,monospace" font-size="11" letter-spacing="1.1">`)
	fmt.Fprintf(&b, `<text x="21" y="29" fill="#f3f0e6" font-weight="700">FRAME %02d</text>`, index+1)
	fmt.Fprintf(&b, `<text x="21" y="46" fill="#91a29f">t + %.2f s</text>`, offset)
	fmt.Fprintf(&b, `<rect x="638" y="17" width="141" height="30" rx="15" fill="#0d1519" opacity=".74"/>`)
	fmt.Fprintf(&b, `<circle cx="656" cy="32" r="4" fill="%s"/>`, speedHex)
	fmt.Fprintf(&b, `<text x="668" y="36" fill="#f6f2e7" font-weight="700">%4.1f KM/H</text>`, state.Speed*3.6)
	b.WriteString(`<rect x="20" y="373" width="392" height="38" rx="8" fill="#0b1215" opacity=".72"/>`)
	fmt.Fprintf(&b, `<text x="33" y="389" fill="%s" font-weight="700">TIRE GAP</text>`, speedHex)
	fmt.Fprintf(&b, `<text x="33" y="403" fill="#c7d1cc">0.000 m</text>`)
	fmt.Fprintf(&b, `<text x="123" y="389" fill="#e3c879" font-weight="700">CHASSIS</text>`)
	fmt.Fprintf(&b, `<text x="123" y="403" fill="#c7d1cc">+%.3f m</text>`, car.Clearance)
	fmt.Fprintf(&b, `<text x="235" y="389" fill="#8da4a1">GRADE</text>`)
	fmt.Fprintf(&b, `<text x="235" y="403" fill="#c7d1cc">%+.1f%%</text>`, math.Tan(car.Pitch)*100)
	fmt.Fprintf(&b, `<text x="312" y="389" fill="#8da4a1">CONTACT</text>`)
	fmt.Fprintf(&b, `<text x="312" y="403" fill="%s">LOCKED</text>`, speedHex)
	fmt.Fprintf(&b, `<rect x="584" y="373" width="195" height="38" rx="8" fill="#0b1215" opacity=".72"/>`)
	fmt.Fprintf(&b, `<text x="597" y="389" fill="#8da4a1">TANGENT</text>`)
	fmt.Fprintf(&b, `<text x="597" y="403" fill="#e9e4d8">%05.1f° / LOCKED</text>`, heading)
	b.WriteString(`</g></svg>`)
	return b.String()
}

func frameBackground(index int) string {
	id := index
	var b strings.Builder
	fmt.Fprintf(&b, `<defs>
<linearGradient id="sky%d" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#07131c"/><stop offset=".56" stop-color="#304e56"/>
<stop offset=".79" stop-color="#8f9a82"/><stop offset="1" stop-color="#d0a978"/>
</linearGradient>
<radialGradient id="sun%d" cx=".5" cy=".5" r=".5">
<stop offset="0" stop-color="#ffe8ae" stop-opacity=".9"/>
<stop offset=".35" stop-color="#f5c078" stop-opacity=".38"/>
<stop offset="1" stop-color="#f5c078" stop-opacity="0"/>
</radialGradient>
<linearGradient id="shade%d" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#071016" stop-opacity="0"/><stop offset=".72" stop-color="#071016" stop-opacity=".04"/>
<stop offset="1" stop-color="#060b0e" stop-opacity=".52"/>
</linearGradient>
</defs>
<rect width="800" height="430" fill="url(#sky%d)"/>
<circle cx="646" cy="139" r="84" fill="url(#sun%d)"/>
<path d="M0 211 L55 180 L122 205 L188 158 L257 201 L331 174 L406 205 L493 164 L565 197 L647 170 L724 203 L800 179 L800 287 L0 287 Z" fill="#274047" opacity=".72"/>
<path d="M0 236 L83 205 L158 231 L236 194 L313 230 L402 207 L472 235 L556 205 L632 232 L720 204 L800 225 L800 320 L0 320 Z" fill="#1a3033" opacity=".86"/>
<path d="M0 264 L91 241 L180 261 L269 237 L354 263 L439 241 L530 266 L618 239 L710 261 L800 244 L800 342 L0 342 Z" fill="#14272a" opacity=".94"/>`,
		id, id, id, id, id)
	b.WriteString(`<rect width="800" height="430" fill="url(#shade`)
	fmt.Fprintf(&b, "%d", id)
	b.WriteString(`)"/>`)
	return b.String()
}
