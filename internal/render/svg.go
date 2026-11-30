package render

import (
	"fmt"
	"io"
	"math"
	"strings"

	"roomcheck/internal/geom"
)

// Palette centralises colours so reports stay consistent.
type Palette struct {
	Wall      string
	RoomFill  string
	Furniture string
	FixedFill string
	Door      string
	Sweep     string
	Route     string
	Conflict  string
	Warn      string
	Text      string
}

// DefaultPalette returns a print-friendly colour scheme.
func DefaultPalette() Palette {
	return Palette{
		Wall:      "#263238",
		RoomFill:  "#f5f7fa",
		Furniture: "#90caf9",
		FixedFill: "#b0bec5",
		Door:      "#6d4c41",
		Sweep:     "#ffb74d",
		Route:     "#00897b",
		Conflict:  "#e53935",
		Warn:      "#f9a825",
		Text:      "#263238",
	}
}

// Canvas is a 2D drawing surface mapped from world metres into SVG pixels.
type Canvas struct {
	w        io.Writer
	pal      Palette
	scale    float64
	origin   geom.Vec2
	margin   float64
	widthPx  float64
	heightPx float64
}

// NewCanvas computes a world-to-screen transform for the given bounds.
func NewCanvas(w io.Writer, min, max geom.Vec2, widthPx, marginPx float64, pal Palette) *Canvas {
	worldW := max.X - min.X
	worldH := max.Y - min.Y
	scale := (widthPx - 2*marginPx) / math.Max(worldW, worldH)
	heightPx := marginPx*2 + worldH*scale
	return &Canvas{
		w: w, pal: pal, scale: scale,
		origin:   geom.V(min.X, max.Y),
		margin:   marginPx,
		widthPx:  widthPx,
		heightPx: heightPx,
	}
}

// Height exposes the computed pixel height.
func (c *Canvas) Height() float64 { return c.heightPx }

// P maps a world point to SVG pixel coordinates (Y flipped).
func (c *Canvas) P(p geom.Vec2) (float64, float64) {
	x := c.margin + (p.X-c.origin.X)*c.scale
	y := c.margin + (c.origin.Y-p.Y)*c.scale
	return x, y
}

// Begin writes the SVG header.
func (c *Canvas) Begin(title string) {
	fmt.Fprintf(c.w, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n",
		c.widthPx, c.heightPx, c.widthPx, c.heightPx)
	fmt.Fprintf(c.w, `<rect width="100%%" height="100%%" fill="white"/>`+"\n")
	if title != "" {
		fmt.Fprintf(c.w, `<text x="12" y="24" font-family="sans-serif" font-size="16" font-weight="bold" fill="%s">%s</text>`+"\n",
			c.pal.Text, escape(title))
	}
}

// End closes the SVG document.
func (c *Canvas) End() { fmt.Fprint(c.w, "</svg>\n") }

// Polygon draws a filled polygon.
func (c *Canvas) Polygon(poly geom.Polygon, fill, stroke string, strokeW float64) {
	pts := make([]string, len(poly))
	for i, p := range poly {
		x, y := c.P(p)
		pts[i] = fmt.Sprintf("%.2f,%.2f", x, y)
	}
	fmt.Fprintf(c.w, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="%.2f" stroke-linejoin="round"/>`+"\n",
		strings.Join(pts, " "), fill, stroke, strokeW)
}

// OBB draws an oriented rectangle with an optional label.
func (c *Canvas) OBB(o geom.OBB, fill, stroke string, label string) {
	c.Polygon(o.Polygon(), fill, stroke, 1.5)
	if label != "" {
		x, y := c.P(o.Center)
		fmt.Fprintf(c.w, `<text x="%.2f" y="%.2f" font-family="sans-serif" font-size="11" text-anchor="middle" fill="%s">%s</text>`+"\n",
			x, y+4, c.pal.Text, escape(label))
	}
}

// Line draws a segment.
func (c *Canvas) Line(a, b geom.Vec2, stroke string, width float64, dash string) {
	x1, y1 := c.P(a)
	x2, y2 := c.P(b)
	dashAttr := ""
	if dash != "" {
		dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, dash)
	}
	fmt.Fprintf(c.w, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f"%s stroke-linecap="round"/>`+"\n",
		x1, y1, x2, y2, stroke, width, dashAttr)
}

// Circle draws a circle with a world-metre radius.
func (c *Canvas) Circle(center geom.Vec2, radiusM float64, fill, stroke string) {
	x, y := c.P(center)
	fmt.Fprintf(c.w, `<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
		x, y, radiusM*c.scale, fill, stroke)
}

// Point marks a point with a small cross.
func (c *Canvas) Point(p geom.Vec2, color string) {
	x, y := c.P(p)
	fmt.Fprintf(c.w, `<path d="M%.2f %.2f l8 8 M%.2f %.2f l-8 8" stroke="%s" stroke-width="2"/>`+"\n",
		x-4, y-4, x+4, y-4, color)
}

// Text places a label at a world point.
func (c *Canvas) Text(p geom.Vec2, text, color string, size int) {
	x, y := c.P(p)
	fmt.Fprintf(c.w, `<text x="%.2f" y="%.2f" font-family="sans-serif" font-size="%d" fill="%s">%s</text>`+"\n",
		x, y, size, color, escape(text))
}

// Sector draws a door sweep wedge as an SVG path (annulus-free pie slice).
func (c *Canvas) Sector(s geom.Sector, fill, stroke string) {
	p0 := s.Apex.Add(geom.V(math.Cos(s.Angle0), math.Sin(s.Angle0)).Scale(s.Radius))
	p1 := s.Apex.Add(geom.V(math.Cos(s.Angle1), math.Sin(s.Angle1)).Scale(s.Radius))
	large := 0
	if s.Span() > math.Pi/2 {
		large = 1
	}
	sweep := 1
	if !s.CCW() {
		sweep = 0
	}
	ax, ay := c.P(s.Apex)
	x0, y0 := c.P(p0)
	x1, y1 := c.P(p1)
	r := s.Radius * c.scale
	fmt.Fprintf(c.w, `<path d="M%.2f %.2f L%.2f %.2f A%.2f %.2f 0 %d %d %.2f %.2f Z" fill="%s" fill-opacity="0.25" stroke="%s" stroke-width="1" stroke-dasharray="4 3"/>`+"\n",
		ax, ay, x0, y0, r, r, large, sweep, x1, y1, fill, stroke)
}

func escape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
