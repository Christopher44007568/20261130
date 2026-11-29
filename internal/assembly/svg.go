package assembly

import (
	"fmt"
	"html"
	"strings"
)

func RenderSVG(scene *Scene) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8"?>`+"\n")
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="%.2f %.2f %.2f %.2f" role="img" aria-labelledby="title desc">`+"\n",
		scene.Width, scene.Height, scene.ViewBox.X, scene.ViewBox.Y, scene.ViewBox.W, scene.ViewBox.H)
	fmt.Fprintf(&b, `<title id="title">%s · %s</title>`+"\n", esc(scene.Title), modeTitle(scene.Mode))
	fmt.Fprintf(&b, `<desc id="desc">%s</desc>`+"\n", esc(fmt.Sprintf("%s view with %d parts, %d assembly axes and %d leader labels.",
		modeTitle(scene.Mode), len(scene.Items), len(scene.Axes), len(scene.Labels))))
	writeSVGStyle(&b)
	fmt.Fprintf(&b, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s"/>`+"\n",
		scene.ViewBox.X, scene.ViewBox.Y, scene.ViewBox.W, scene.ViewBox.H, esc(scene.Background))
	writeItems(&b, scene)
	writeAxes(&b, scene)
	writeLabels(&b, scene)
	writeTitle(&b, scene)
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

func writeSVGStyle(b *strings.Builder) {
	b.WriteString(`<style>
  text { font-family: "Droid Sans Fallback", "Noto Sans SC", "IBM Plex Sans", "Segoe UI", sans-serif; }
  .part { stroke-linejoin: round; stroke-linecap: round; }
  .axis-line { fill: none; stroke-width: 1.25; stroke-dasharray: 7 5; stroke-linecap: round; opacity: .9; }
  .axis-tick { stroke-width: 1.2; opacity: .9; }
  .axis-text { font-size: 10px; font-weight: 600; letter-spacing: .08em; }
  .axis-text-halo { font-size: 10px; font-weight: 600; letter-spacing: .08em; fill: none; stroke: #f7f8f6; stroke-width: 4px; }
  .leader { fill: none; stroke: #34495a; stroke-width: 1.05; stroke-linecap: round; }
  .anchor-dot { fill: #f7f8f6; stroke: #34495a; stroke-width: 1.3; }
  .anchor-ring { fill: none; stroke: #34495a; stroke-width: .8; opacity: .45; }
  .label-box { fill: #ffffff; stroke: #263746; stroke-width: 1.15; }
  .label-text { font-size: 12px; font-weight: 700; fill: #18242e; text-anchor: middle; dominant-baseline: central; }
  .label-rule { stroke: #9fb0bc; stroke-width: .8; }
  .view-title { font-size: 18px; font-weight: 700; fill: #1c2b36; letter-spacing: .01em; }
  .view-subtitle { font-size: 10px; font-weight: 500; fill: #607887; letter-spacing: .08em; }
  .view-mode { font-size: 10px; font-weight: 700; fill: #607887; letter-spacing: .14em; text-anchor: end; }
  .view-rule { stroke: #c8d2d8; stroke-width: 1; }
</style>` + "\n")
}

func writeTitle(b *strings.Builder, scene *Scene) {
	x := scene.ViewBox.X + 22
	y := scene.ViewBox.Y + 30
	title := scene.TitleEN
	if title == "" {
		title = scene.Title
	}
	fmt.Fprintf(b, `<text class="view-title" x="%.2f" y="%.2f">%s</text>`+"\n", x, y, esc(title))
	if scene.TitleEN != "" && scene.Title != "" {
		fmt.Fprintf(b, `<text class="view-subtitle" x="%.2f" y="%.2f">%s</text>`+"\n",
			x, y+14, esc(scene.Title))
	}
	fmt.Fprintf(b, `<text class="view-mode" x="%.2f" y="%.2f">%s</text>`+"\n",
		scene.ViewBox.Right()-22, y, esc(modeTitleEN(scene.Mode)+" / "+modeTitle(scene.Mode)))
	fmt.Fprintf(b, `<line class="view-rule" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f"/>`+"\n",
		x, y+26, scene.ViewBox.Right()-22, y+26)
}

func writeAxes(b *strings.Builder, scene *Scene) {
	if len(scene.Axes) == 0 {
		return
	}
	b.WriteString(`<g class="assembly-axes">` + "\n")
	for _, axis := range scene.Axes {
		dir := axis.B.Sub(axis.A).Normalize()
		normal := Vec2{-dir.Y, dir.X}
		tick := 4.5
		fmt.Fprintf(b, `<g class="axis" data-axis-id="%s">`+"\n", esc(axis.ID))
		fmt.Fprintf(b, `<line class="axis-line" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s"/>`+"\n",
			axis.A.X, axis.A.Y, axis.B.X, axis.B.Y, esc(axis.Color))
		for _, p := range []Vec2{axis.A, axis.B} {
			fmt.Fprintf(b, `<line class="axis-tick" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s"/>`+"\n",
				p.X-normal.X*tick, p.Y-normal.Y*tick, p.X+normal.X*tick, p.Y+normal.Y*tick, esc(axis.Color))
			fmt.Fprintf(b, `<circle cx="%.2f" cy="%.2f" r="2.2" fill="%s"/>`+"\n", p.X, p.Y, esc(axis.Color))
		}
		if axis.Label != "" {
			pos := axis.LabelPos
			if pos.IsZero() {
				pos = axis.A.Add(axis.B).Mul(0.5)
			}
			x, y := pos.X, pos.Y+3.5
			fmt.Fprintf(b, `<text class="axis-text-halo" x="%.2f" y="%.2f" text-anchor="middle">%s</text>`+"\n",
				x, y, esc(axis.Label))
			fmt.Fprintf(b, `<text class="axis-text" x="%.2f" y="%.2f" text-anchor="middle" fill="%s">%s</text>`+"\n",
				x, y, esc(axis.Color), esc(axis.Label))
		}
		b.WriteString("</g>\n")
	}
	b.WriteString("</g>\n")
}

func writeItems(b *strings.Builder, scene *Scene) {
	b.WriteString(`<g class="parts">` + "\n")
	for _, item := range scene.Items {
		fmt.Fprintf(b, `<g class="part-group" data-part-id="%s" data-part-number="%s">`+"\n",
			esc(item.PartID), esc(item.Number))
		fmt.Fprintf(b, `<title>%s · %s (%s)</title>`+"\n", esc(item.Number), esc(item.Name), esc(item.PartID))
		fmt.Fprintf(b, `<polygon class="part" data-part-id="%s" points="%s" fill="%s" stroke="%s" stroke-width="%.2f" vector-effect="non-scaling-stroke"/>`+"\n",
			esc(item.PartID), points(item.Polygon), esc(item.Fill), esc(item.Stroke), item.LineWidth)
		b.WriteString("</g>\n")
	}
	b.WriteString("</g>\n")
}

func writeLabels(b *strings.Builder, scene *Scene) {
	b.WriteString(`<g class="labels">` + "\n")
	for _, label := range scene.Labels {
		fmt.Fprintf(b, `<g class="label" id="label-%s" data-part-id="%s" data-part-number="%s">`+"\n",
			safeID(label.PartID), escAttr(label.PartID), escAttr(label.Number))
		fmt.Fprintf(b, `<title>%s · %s (%s)</title>`+"\n", esc(label.Number), esc(label.Name), esc(label.PartID))
		if len(label.Leader) >= 2 {
			fmt.Fprintf(b, `<polyline class="leader" points="%s"/>`+"\n", points(label.Leader))
		}
		fmt.Fprintf(b, `<circle class="anchor-ring" cx="%.2f" cy="%.2f" r="7"/>`+"\n", label.Anchor.X, label.Anchor.Y)
		fmt.Fprintf(b, `<circle class="anchor-dot" cx="%.2f" cy="%.2f" r="3.2"/>`+"\n", label.Anchor.X, label.Anchor.Y)
		fmt.Fprintf(b, `<rect class="label-box" x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="6"/>`+"\n",
			label.Box.X, label.Box.Y, label.Box.W, label.Box.H)
		if label.Text != "" {
			fmt.Fprintf(b, `<text class="label-text" x="%.2f" y="%.2f">%s</text>`+"\n",
				label.Box.Center().X, label.Box.Center().Y, esc(label.Text))
		}
		b.WriteString("</g>\n")
	}
	b.WriteString("</g>\n")
}

func points(p []Vec2) string {
	var b strings.Builder
	for i, p := range p {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.2f,%.2f", p.X, p.Y)
	}
	return b.String()
}

func modeTitle(m Mode) string {
	switch m {
	case ModeAssembled:
		return "组装前"
	case ModeExploded:
		return "爆炸后"
	case ModeDetail:
		return "局部放大"
	default:
		return string(m)
	}
}

func modeTitleEN(m Mode) string {
	switch m {
	case ModeAssembled:
		return "ASSEMBLED"
	case ModeExploded:
		return "EXPLODED"
	case ModeDetail:
		return "DETAIL"
	default:
		return strings.ToUpper(string(m))
	}
}

func esc(s string) string { return html.EscapeString(s) }

func escAttr(s string) string {
	return strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func safeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}
