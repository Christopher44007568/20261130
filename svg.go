package main

import (
	"bytes"
	"fmt"
	"strings"
)

// Canvas is a minimal SVG writer built only on the standard library.
type Canvas struct {
	buf    bytes.Buffer
	defs   bytes.Buffer
	Width  float64
	Height float64
}

func NewCanvas(w, h float64) *Canvas {
	return &Canvas{Width: w, Height: h}
}

func (c *Canvas) Def(format string, args ...any) {
	fmt.Fprintf(&c.defs, format, args...)
	c.defs.WriteByte('\n')
}

func (c *Canvas) Raw(format string, args ...any) {
	fmt.Fprintf(&c.buf, format, args...)
	c.buf.WriteByte('\n')
}

func (c *Canvas) Rect(x, y, w, h float64, fill, extra string) {
	c.Raw(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" %s/>`,
		x, y, w, h, fill, extra)
}

func (c *Canvas) Circle(cx, cy, r float64, fill, extra string) {
	c.Raw(`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s" %s/>`,
		cx, cy, r, fill, extra)
}

// Ring draws an annulus (even-odd fill of two concentric circles).
func (c *Canvas) Ring(cx, cy, rOuter, rInner float64, fill, extra string) {
	d := fmt.Sprintf("M %.2f %.2f A %.2f %.2f 0 1 0 %.2f %.2f A %.2f %.2f 0 1 0 %.2f %.2f Z "+
		"M %.2f %.2f A %.2f %.2f 0 1 1 %.2f %.2f A %.2f %.2f 0 1 1 %.2f %.2f Z",
		cx-rOuter, cy, rOuter, rOuter, cx+rOuter, cy, rOuter, rOuter, cx-rOuter, cy,
		cx-rInner, cy, rInner, rInner, cx+rInner, cy, rInner, rInner, cx-rInner, cy)
	c.Raw(`<path d="%s" fill="%s" fill-rule="evenodd" %s/>`, d, fill, extra)
}

func (c *Canvas) Path(d, fill, extra string) {
	c.Raw(`<path d="%s" fill="%s" %s/>`, d, fill, extra)
}

func (c *Canvas) Line(x1, y1, x2, y2 float64, extra string) {
	c.Raw(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s/>`, x1, y1, x2, y2, extra)
}

func (c *Canvas) Text(x, y, size float64, anchor, fill, s string) {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	c.Raw(`<text x="%.2f" y="%.2f" font-size="%.1f" font-family="sans-serif" text-anchor="%s" fill="%s">%s</text>`,
		x, y, size, anchor, fill, s)
}

func (c *Canvas) String() string {
	var out bytes.Buffer
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`,
		c.Width, c.Height, c.Width, c.Height)
	out.WriteByte('\n')
	out.WriteString("<defs>\n")
	out.Write(c.defs.Bytes())
	out.WriteString("</defs>\n")
	out.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	out.WriteByte('\n')
	out.Write(c.buf.Bytes())
	out.WriteString("</svg>\n")
	return out.String()
}
