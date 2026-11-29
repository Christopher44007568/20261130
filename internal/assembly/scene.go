package assembly

import (
	"sort"
	"unicode/utf8"
)

type Mode string

const (
	ModeAssembled Mode = "assembled"
	ModeExploded  Mode = "exploded"
	ModeDetail    Mode = "detail"
)

func (m Mode) Exploded() bool { return m == ModeExploded || m == ModeDetail }

type SceneItem struct {
	PartID    string  `json:"part_id"`
	Number    string  `json:"number"`
	Name      string  `json:"name"`
	Polygon   []Vec2  `json:"polygon"`
	Fill      string  `json:"fill"`
	Stroke    string  `json:"stroke"`
	LineWidth float64 `json:"line_width"`
	Z         int     `json:"z"`
}

type SceneAxis struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	A        Vec2   `json:"a"`
	B        Vec2   `json:"b"`
	Color    string `json:"color"`
	LabelPos Vec2   `json:"label_pos,omitempty"`
	LabelBox Rect   `json:"label_box,omitempty"`
}

type SceneLabel struct {
	PartID      string `json:"part_id"`
	Number      string `json:"number"`
	Text        string `json:"text"`
	Name        string `json:"name"`
	Box         Rect   `json:"box"`
	Anchor      Vec2   `json:"anchor"`
	Port        Vec2   `json:"port"`
	Leader      []Vec2 `json:"leader"`
	Candidate   int    `json:"candidate"`
	OwnerBounds Rect   `json:"owner_bounds"`
}

type Scene struct {
	Title      string       `json:"title"`
	TitleEN    string       `json:"title_en,omitempty"`
	Mode       Mode         `json:"mode"`
	Width      float64      `json:"width"`
	Height     float64      `json:"height"`
	ViewBox    Rect         `json:"view_box"`
	Background string       `json:"background"`
	Items      []SceneItem  `json:"items"`
	Axes       []SceneAxis  `json:"axes"`
	Labels     []SceneLabel `json:"labels"`
	Warnings   []string     `json:"warnings,omitempty"`
}

func BuildScene(doc *Document, mode Mode) *Scene {
	exploded := mode.Exploded()
	viewBox := Rect{0, 0, doc.Width, doc.Height}
	width, height := doc.Width, doc.Height
	selected := make(map[string]bool)

	if mode == ModeDetail {
		viewBox = RectFromCenter(doc.Detail.Center, doc.Detail.Width, doc.Detail.Height)
		width = 1000
		height = width * doc.Detail.Height / doc.Detail.Width
		for _, id := range doc.Detail.Parts {
			selected[id] = true
		}
		if len(selected) == 0 {
			for i := range doc.Parts {
				poly := doc.Parts[i].Polygon(true)
				if RectFromPoints(poly).Expand(30).Overlaps(viewBox) {
					selected[doc.Parts[i].ID] = true
				}
			}
		}
	}

	scene := &Scene{
		Title:      doc.Title,
		TitleEN:    doc.TitleEN,
		Mode:       mode,
		Width:      width,
		Height:     height,
		ViewBox:    viewBox,
		Background: doc.Background,
	}
	if scene.Background == "" {
		scene.Background = "#f7f8f6"
	}

	for i := range doc.Parts {
		p := &doc.Parts[i]
		poly := p.Polygon(exploded)
		if mode == ModeDetail && !RectFromPoints(poly).Expand(20).Overlaps(viewBox) {
			continue
		}
		fill, stroke, lineWidth := p.Shape.Fill, p.Shape.Stroke, p.Shape.LineWidth
		if fill == "" {
			fill = defaultFill(i)
		}
		if stroke == "" {
			stroke = "#263746"
		}
		if lineWidth <= 0 {
			lineWidth = 1.4
		}
		scene.Items = append(scene.Items, SceneItem{
			PartID: p.ID, Number: p.Number, Name: p.Name, Polygon: poly,
			Fill: fill, Stroke: stroke, LineWidth: lineWidth, Z: p.Z,
		})
	}
	sort.SliceStable(scene.Items, func(i, j int) bool {
		if scene.Items[i].Z == scene.Items[j].Z {
			return false
		}
		return scene.Items[i].Z < scene.Items[j].Z
	})

	byID := make(map[string]*Part, len(doc.Parts))
	for i := range doc.Parts {
		byID[doc.Parts[i].ID] = &doc.Parts[i]
	}
	for _, axis := range doc.Axes {
		from, to := byID[axis.FromPart], byID[axis.ToPart]
		if from == nil || to == nil {
			continue
		}
		a := from.ToWorld(valueOrZero(axis.FromLocal), exploded)
		b := to.ToWorld(valueOrZero(axis.ToLocal), exploded)
		if mode == ModeDetail && !viewBox.Expand(20).Contains(a) && !viewBox.Expand(20).Contains(b) {
			continue
		}
		color := axis.Color
		if color == "" {
			color = "#6f8fa5"
		}
		label := axis.Label
		if mode == ModeAssembled {
			label = ""
		}
		scene.Axes = append(scene.Axes, SceneAxis{
			ID: axis.ID, Label: label, A: a, B: b, Color: color,
		})
	}

	var labelParts []*Part
	for i := range doc.Parts {
		p := &doc.Parts[i]
		if mode == ModeDetail {
			if selected[p.ID] {
				labelParts = append(labelParts, p)
			}
			continue
		}
		labelParts = append(labelParts, p)
	}
	scene.Labels, scene.Warnings = layoutLabels(labelParts, scene.Items, scene.Axes, viewBox, exploded)
	layoutAxisLabels(scene.Axes, scene.Items, scene.Labels, viewBox)
	return scene
}

func valueOrZero(v *Vec2) Vec2 {
	if v == nil {
		return Vec2{}
	}
	return *v
}

func labelText(p *Part) string {
	if p.Label.Text != "" {
		return p.Label.Text
	}
	return p.Number
}

func labelSize(p *Part) (float64, float64) {
	w, h := p.Label.Width, p.Label.Height
	if w <= 0 {
		n := utf8.RuneCountInString(labelText(p))
		w = 22 + float64(n)*8.5
		if w < 38 {
			w = 38
		}
	}
	if h <= 0 {
		h = 28
	}
	return w, h
}

func defaultFill(i int) string {
	palette := []string{
		"#d9e6ef", "#f1dfca", "#dcebd8", "#eadde6", "#d7e4e2", "#e8e3cf",
	}
	return palette[i%len(palette)]
}
