package main

import (
	"fmt"
	"html"
	"strings"
)

type svgCanvas struct {
	b strings.Builder
}

func (s *svgCanvas) printf(format string, args ...any) {
	fmt.Fprintf(&s.b, format, args...)
}

func (s *svgCanvas) line(x1, y1, x2, y2 float64, stroke string, width, opacity float64) {
	s.printf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f" opacity="%.2f"/>`,
		x1, y1, x2, y2, stroke, width, opacity)
}

func (s *svgCanvas) dashedLine(x1, y1, x2, y2 float64, stroke string, width, opacity float64) {
	s.printf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f" stroke-dasharray="5 4" opacity="%.2f"/>`,
		x1, y1, x2, y2, stroke, width, opacity)
}

func (s *svgCanvas) rect(x, y, w, h, rx float64, fill, stroke string, strokeWidth, opacity float64) {
	s.printf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.2f" fill="%s" stroke="%s" stroke-width="%.2f" opacity="%.2f"/>`,
		x, y, w, h, rx, fill, stroke, strokeWidth, opacity)
}

func (s *svgCanvas) circle(cx, cy, r float64, fill, stroke string, strokeWidth, opacity float64) {
	s.printf(`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s" stroke="%s" stroke-width="%.2f" opacity="%.2f"/>`,
		cx, cy, r, fill, stroke, strokeWidth, opacity)
}

func (s *svgCanvas) text(x, y, size float64, weight int, fill, anchor, value string) {
	s.printf(`<text x="%.2f" y="%.2f" font-size="%.1f" font-weight="%d" fill="%s" text-anchor="%s" font-family="ui-sans-serif,system-ui,sans-serif">%s</text>`,
		x, y, size, weight, fill, anchor, html.EscapeString(value))
}

func (s *svgCanvas) monoText(x, y, size float64, fill, anchor, value string) {
	s.printf(`<text x="%.2f" y="%.2f" font-size="%.1f" fill="%s" text-anchor="%s" font-family="ui-monospace,SFMono-Regular,monospace">%s</text>`,
		x, y, size, fill, anchor, html.EscapeString(value))
}

func (s *svgCanvas) polyline(points []Projected, stroke string, width, opacity float64) {
	if len(points) < 2 {
		return
	}
	s.printf(`<polyline points="`)
	for _, p := range points {
		s.printf(`%.2f,%.2f `, p.X, p.Y)
	}
	s.printf(`" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round" opacity="%.2f"/>`,
		stroke, width, opacity)
}

func (s *svgCanvas) polygon(pts []Projected, fill, stroke string, strokeWidth, opacity float64) {
	if len(pts) < 3 {
		return
	}
	s.printf(`<polygon points="`)
	for _, p := range pts {
		s.printf(`%.2f,%.2f `, p.X, p.Y)
	}
	s.printf(`" fill="%s" stroke="%s" stroke-width="%.2f" opacity="%.2f"/>`,
		fill, stroke, strokeWidth, opacity)
}
