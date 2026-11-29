package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

type worldView struct {
	World Rect
	X     float64
	Y     float64
	W     float64
	H     float64
}

func (v worldView) point(p Point) Point {
	return Point{
		X: v.X + (p.X-v.World.Min.X)*v.W/v.World.Width(),
		Y: v.Y + (v.World.Max.Y-p.Y)*v.H/v.World.Height(),
	}
}

func (v worldView) scale(d float64) float64 {
	return d * v.W / v.World.Width()
}

func (v worldView) points(points []Point) string {
	parts := make([]string, 0, len(points))
	for _, p := range points {
		q := v.point(p)
		parts = append(parts, num(q.X)+","+num(q.Y))
	}
	return strings.Join(parts, " ")
}

type svgDoc struct {
	b strings.Builder
}

func num(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func (s *svgDoc) add(format string, args ...any) {
	fmt.Fprintf(&s.b, format, args...)
}

func (s *svgDoc) raw(text string) {
	s.b.WriteString(text)
}

func attrs(values ...string) string {
	if len(values) == 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i+1 < len(values); i += 2 {
		b.WriteByte(' ')
		b.WriteString(values[i])
		b.WriteString(`="`)
		b.WriteString(html.EscapeString(values[i+1]))
		b.WriteByte('"')
	}
	return b.String()
}

func (s *svgDoc) rect(x, y, w, h float64, values ...string) {
	s.add(`<rect x="%s" y="%s" width="%s" height="%s"%s/>`+"\n",
		num(x), num(y), num(w), num(h), attrs(values...))
}

func (s *svgDoc) roundedRect(x, y, w, h, radius float64, values ...string) {
	s.add(`<rect x="%s" y="%s" width="%s" height="%s" rx="%s"%s/>`+"\n",
		num(x), num(y), num(w), num(h), num(radius), attrs(values...))
}

func (s *svgDoc) circle(cx, cy, r float64, values ...string) {
	s.add(`<circle cx="%s" cy="%s" r="%s"%s/>`+"\n",
		num(cx), num(cy), num(r), attrs(values...))
}

func (s *svgDoc) line(x1, y1, x2, y2 float64, values ...string) {
	s.add(`<line x1="%s" y1="%s" x2="%s" y2="%s"%s/>`+"\n",
		num(x1), num(y1), num(x2), num(y2), attrs(values...))
}

func (s *svgDoc) polygon(points string, values ...string) {
	s.add(`<polygon points="%s"%s/>`+"\n", points, attrs(values...))
}

func (s *svgDoc) path(d string, values ...string) {
	s.add(`<path d="%s"%s/>`+"\n", d, attrs(values...))
}

func (s *svgDoc) text(x, y, size float64, fill, weight, anchor, content string, extra ...string) {
	values := []string{
		"x", num(x), "y", num(y), "font-size", num(size),
		"fill", fill, "font-weight", weight, "text-anchor", anchor,
	}
	values = append(values, extra...)
	s.add(`<text%s>%s</text>`+"\n", attrs(values...), html.EscapeString(content))
}

func RenderWorkspace(report Report, scene Scene) ([]byte, error) {
	const (
		width  = 1600.0
		height = 1000.0
	)
	view := worldView{
		World: scene.World,
		X:     64,
		Y:     220,
		W:     1040,
		H:     640,
	}
	r := &renderer{
		doc:    &svgDoc{},
		report: report,
		scene:  scene,
		view:   view,
	}
	r.document(width, height)
	return []byte(r.doc.b.String()), nil
}

type renderer struct {
	doc    *svgDoc
	report Report
	scene  Scene
	view   worldView
}

func (r *renderer) document(width, height float64) {
	r.doc.add(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%.0f" height="%.0f" role="img" aria-labelledby="title desc">`+"\n",
		num(width), num(height), width, height)
	r.defs()
	r.doc.add(`<title id="title">%s robot workspace safety map</title>`+"\n",
		html.EscapeString(r.report.Scenario))
	r.doc.add(`<desc id="desc">Joint chain, collision-free reachable envelope, obstacle danger zones, safety fence, current pose and target reachability.</desc>` + "\n")
	r.doc.rect(0, 0, width, height, "fill", "#050a12")
	r.doc.rect(0, 0, width, height, "fill", "url(#pageGlow)")
	r.header()
	r.sceneCard()
	r.sidebar()
	r.doc.raw("</svg>\n")
}

func (r *renderer) defs() {
	r.doc.raw(`<defs>
<linearGradient id="panel" x1="0" y1="0" x2="0" y2="1">
  <stop offset="0" stop-color="#0b1625"/><stop offset="1" stop-color="#07101c"/>
</linearGradient>
<radialGradient id="pageGlow" cx="24%" cy="8%" r="76%">
  <stop offset="0" stop-color="#123651" stop-opacity=".42"/>
  <stop offset=".55" stop-color="#07111e" stop-opacity=".08"/>
  <stop offset="1" stop-color="#02060c" stop-opacity=".7"/>
</radialGradient>
<radialGradient id="envelopeWash" cx="50%" cy="50%" r="50%">
  <stop offset="0" stop-color="#0ea5e9" stop-opacity=".16"/>
  <stop offset=".72" stop-color="#0284c7" stop-opacity=".06"/>
  <stop offset="1" stop-color="#0ea5e9" stop-opacity="0"/>
</radialGradient>
<pattern id="gridMinor" width="40" height="40" patternUnits="userSpaceOnUse">
  <path d="M40 0H0V40" fill="none" stroke="#27445f" stroke-width=".7" opacity=".28"/>
</pattern>
<pattern id="gridMajor" width="160" height="160" patternUnits="userSpaceOnUse">
  <path d="M160 0H0V160" fill="none" stroke="#335b7a" stroke-width="1" opacity=".36"/>
</pattern>
<pattern id="dangerHatch" width="10" height="10" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
  <rect width="10" height="10" fill="#651316" fill-opacity=".76"/>
  <line x1="0" y1="0" x2="0" y2="10" stroke="#fb7185" stroke-width="2" opacity=".5"/>
</pattern>
<filter id="softGlow" x="-80%" y="-80%" width="260%" height="260%">
  <feGaussianBlur stdDeviation="4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
</filter>
<filter id="tinyGlow" x="-80%" y="-80%" width="260%" height="260%">
  <feGaussianBlur stdDeviation="1.6" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
</filter>
<clipPath id="plotClip"><rect x="64" y="220" width="1040" height="640"/></clipPath>
<style>
text{font-family:Inter,"DejaVu Sans","Noto Sans CJK SC",sans-serif}
.kicker{fill:#38bdf8;font-size:11px;font-weight:700;letter-spacing:2.6px}
.title{fill:#f8fafc;font-size:32px;font-weight:750;letter-spacing:0}
.subtitle{fill:#91a4ba;font-size:13px;letter-spacing:.1px}
.panelTitle{fill:#e2e8f0;font-size:16px;font-weight:700;letter-spacing:.1px}
.panelSub{fill:#6f849b;font-size:11px;letter-spacing:.2px}
.axis{fill:#71869b;font-size:10px;font-weight:600;letter-spacing:.4px}
.micro{fill:#8da1b6;font-size:11px}
.metric{fill:#f8fafc;font-size:25px;font-weight:750}
.label{font-size:11px;font-weight:700;letter-spacing:.8px}
.targetLabel{font-size:12px;font-weight:750;letter-spacing:.55px}
.targetDetail{fill:#8297ac;font-size:10px}
.fenceLabel{fill:#fbbf24;font-size:10px;font-weight:700;letter-spacing:1.1px}
.dangerLabel{fill:#fda4af;font-size:9.5px;font-weight:700;letter-spacing:.7px}
.envelopeLabel{fill:#7dd3fc;font-size:10px;font-weight:700;letter-spacing:1.4px}
.robotLabel{fill:#f8fafc;font-size:10px;font-weight:700;letter-spacing:1.1px}
.num{font-variant-numeric:tabular-nums}
</style>
</defs>
`)
}

func (r *renderer) header() {
	d := r.doc
	d.text(32, 42, 11, "#38bdf8", "700", "start", "ASSEMBLY CELL  /  WORKSPACE ANALYSIS", "letter-spacing", "2.6")
	d.text(32, 82, 32, "#f8fafc", "750", "start", r.report.Scenario, "letter-spacing", "0")
	d.text(32, 108, 13, "#91a4ba", "400", "start",
		"3-axis planar chain  ·  collision-aware reachability  ·  fence-constrained motion  ·  cm")
	r.statusPill(1000, 48, 170, 34, "#4ade80", "CURRENT POSE CLEAR")
	r.statusPill(1184, 48, 136, 34, "#38bdf8", "PURE GO / SVG")
}

func (r *renderer) statusPill(x, y, w, h float64, color, label string) {
	r.doc.roundedRect(x, y, w, h, h/2,
		"fill", color, "fill-opacity", ".08",
		"stroke", color, "stroke-opacity", ".34", "stroke-width", "1")
	r.doc.circle(x+18, y+h/2, 4, "fill", color, "filter", "url(#tinyGlow)")
	r.doc.text(x+30, y+h/2+4, 10, color, "700", "start", label, "letter-spacing", ".8")
}

func distance(a, b Point) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}
