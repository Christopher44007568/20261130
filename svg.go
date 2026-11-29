package main

import (
	"fmt"
	"math"
	"strings"
)

// ---------- tiny SVG builder (stdlib only, no graphics SDK) ----------

type svg struct {
	buf strings.Builder
	w   float64
	h   float64
}

func newSVG(w, h float64) *svg {
	s := &svg{w: w, h: h}
	fmt.Fprintf(&s.buf, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" role="img">`, w, h, w, h)
	fmt.Fprintf(&s.buf, `<style>text{font-family:Inter,"Segoe UI","Noto Sans CJK SC",Arial,sans-serif}.t{fill:#0f172a;font-size:20px;font-weight:700}.s{fill:#64748b;font-size:12px}.v{fill:#0f172a;font-size:14px;font-weight:650}.warn{fill:#b91c1c;font-size:12px;font-weight:700}.ok{fill:#15803d;font-size:12px;font-weight:700}.vio{fill:#7e22ce;font-size:12px;font-weight:700}</style>`)
	fmt.Fprintf(&s.buf, `<rect width="%.0f" height="%.0f" fill="#f8fafc"/>`, w, h)
	return s
}

func (s *svg) String() string { return s.buf.String() + `</svg>` + "\n" }

func (s *svg) circle(cx, cy, r float64, attrs string) {
	fmt.Fprintf(&s.buf, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s/>`, cx, cy, r, attrs)
}

func (s *svg) line(x1, y1, x2, y2 float64, attrs string) {
	fmt.Fprintf(&s.buf, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s/>`, x1, y1, x2, y2, attrs)
}

func (s *svg) path(d, attrs string) {
	fmt.Fprintf(&s.buf, `<path d="%s" %s/>`, d, attrs)
}

func (s *svg) text(x, y float64, class, anchor, str string) {
	fmt.Fprintf(&s.buf, `<text x="%.1f" y="%.1f" class="%s" text-anchor="%s">%s</text>`, x, y, class, anchor, str)
}

func polar(cx, cy, r, deg float64) (float64, float64) {
	rad := deg * math.Pi / 180
	return cx + r*math.Cos(rad), cy - r*math.Sin(rad)
}

// arcPath returns a polyline path approximating the arc at radius r
// from a0 to a1 degrees. Chords are used instead of SVG arc commands
// so every renderer (including minimal ones) draws them identically.
func arcPath(cx, cy, r, a0, a1 float64) string {
	span := a1 - a0
	steps := int(math.Ceil(math.Abs(span) / 2)) // <= 2 degrees per chord
	if steps < 1 {
		steps = 1
	}
	d := ""
	for i := 0; i <= steps; i++ {
		x, y := polar(cx, cy, r, a0+span*float64(i)/float64(steps))
		if i == 0 {
			d = fmt.Sprintf("M %.2f %.2f", x, y)
		} else {
			d += fmt.Sprintf(" L %.2f %.2f", x, y)
		}
	}
	return d
}

// ---------- colour maps ----------

type rgb struct{ r, g, b int }

func lerpRGB(a, b rgb, t float64) rgb {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	mix := func(x, y int) int { return int(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return rgb{mix(a.r, b.r), mix(a.g, b.g), mix(a.b, b.b)}
}

func (c rgb) hex() string { return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b) }

// clearanceRGB maps TRUE clearance (mm) to a colour: red = interference,
// amber = near-zero, green = healthy clearance. Display scale never enters.
func clearanceRGB(c float64) rgb {
	switch {
	case c < 0:
		return lerpRGB(rgb{245, 158, 11}, rgb{185, 28, 28}, math.Min(-c/0.03, 1))
	case c < 0.006:
		return lerpRGB(rgb{245, 158, 11}, rgb{101, 163, 13}, c/0.006)
	default:
		t := math.Min((c-0.006)/0.02, 1)
		return lerpRGB(rgb{101, 163, 13}, rgb{21, 128, 61}, t)
	}
}

func clearanceColor(c float64) string { return clearanceRGB(c).hex() }

// devRGB maps a signed deviation against +/- tol: blue inside
// tolerance, violet outside it. Sign convention is shared by both parts.
func devRGB(dev, tol float64) rgb {
	if math.Abs(dev) > tol {
		return rgb{126, 34, 206}
	}
	t := (dev/tol + 1) / 2 // -tol -> 0, +tol -> 1
	return lerpRGB(rgb{147, 197, 253}, rgb{29, 78, 216}, t)
}

func devColor(dev, tol float64) string { return devRGB(dev, tol).hex() }
