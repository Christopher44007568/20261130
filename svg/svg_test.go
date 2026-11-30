package svg

import (
	"bytes"
	"encoding/xml"
	"testing"
)

func TestEscape(t *testing.T) {
	got := Escape(`<a href="x'&y">`)
	want := "&lt;a href=&quot;x&#39;&amp;y&quot;&gt;"
	if got != want {
		t.Fatalf("escape = %q, want %q", got, want)
	}
}

func TestDocumentIsWellFormedXML(t *testing.T) {
	var buf bytes.Buffer
	c := New(&buf, 100, 80)
	c.Rect(0, 0, 100, 80, `fill="#000000"`)
	c.Group(`opacity="0.5"`)
	c.Circle(10, 10, 4, `fill="#ffffff"`)
	c.Polygon([]Pt{{X: 1, Y: 1}, {X: 2, Y: 2}, {X: 1, Y: 3}}, ``)
	c.Text(5, 5, "a&b", ``)
	c.CloseGroup()
	c.Close()
	var doc any
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("generated SVG is not well formed: %v\n%s", err, buf.String())
	}
}

func TestRampEndpoints(t *testing.T) {
	lo := Ramp(0)
	hi := Ramp(1)
	if lo.B <= hi.B || hi.R <= lo.R {
		t.Fatalf("wind ramp should run blue-ish to red-ish: %v -> %v", lo, hi)
	}
}
