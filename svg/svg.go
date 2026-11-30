// Package svg is a tiny dependency-free SVG writer. It intentionally exposes
// only the primitives the globe renderer needs rather than a full DOM.
package svg

import (
	"fmt"
	"io"
	"strings"
)

// Pt is a screen point in pixels.
type Pt struct {
	X float64
	Y float64
}

// Canvas writes one SVG document to an io.Writer.
type Canvas struct {
	w      io.Writer
	open   bool
	groups int
}

// New starts a document with the given pixel dimensions.
func New(w io.Writer, width, height int) *Canvas {
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, width, height, width, height)
	return &Canvas{w: w, open: true}
}

// Close finishes open groups and the document.
func (c *Canvas) Close() {
	for c.groups > 0 {
		c.CloseGroup()
	}
	io.WriteString(c.w, "</svg>")
}

// Raw writes pre-built markup verbatim.
func (c *Canvas) Raw(markup string) { io.WriteString(c.w, markup) }

// Group opens a styled group; attrs may be empty.
func (c *Canvas) Group(attrs string) {
	if attrs == "" {
		io.WriteString(c.w, "<g>")
	} else {
		fmt.Fprintf(c.w, "<g %s>", attrs)
	}
	c.groups++
}

// CloseGroup closes the most recently opened group.
func (c *Canvas) CloseGroup() {
	if c.groups == 0 {
		return
	}
	io.WriteString(c.w, "</g>")
	c.groups--
}

// Rect writes a rectangle.
func (c *Canvas) Rect(x, y, w, h float64, attrs string) {
	fmt.Fprintf(c.w, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" %s/>`, x, y, w, h, attrs)
}

// Circle writes a circle.
func (c *Canvas) Circle(x, y, r float64, attrs string) {
	fmt.Fprintf(c.w, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s/>`, x, y, r, attrs)
}

// Line writes a line segment.
func (c *Canvas) Line(x1, y1, x2, y2 float64, attrs string) {
	fmt.Fprintf(c.w, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s/>`, x1, y1, x2, y2, attrs)
}

// Path writes a path from an already built d-string.
func (c *Canvas) Path(d, attrs string) {
	fmt.Fprintf(c.w, `<path d="%s" %s/>`, d, attrs)
}

// Polygon writes a filled polygon.
func (c *Canvas) Polygon(pts []Pt, attrs string) {
	if len(pts) < 3 {
		return
	}
	var b strings.Builder
	for i, p := range pts {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.2f,%.2f", p.X, p.Y)
	}
	fmt.Fprintf(c.w, `<polygon points="%s" %s/>`, b.String(), attrs)
}

// Text writes a single text element with escaped content.
func (c *Canvas) Text(x, y float64, content, attrs string) {
	fmt.Fprintf(c.w, `<text x="%.2f" y="%.2f" %s>%s</text>`, x, y, attrs, Escape(content))
}

// Escape makes arbitrary strings safe inside XML text or attributes.
func Escape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Fmt is a small shortcut for attribute construction.
func Fmt(format string, args ...any) string { return fmt.Sprintf(format, args...) }
