package assembly

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type ExportResult struct {
	Directory string
	Files     []string
	Scenes    map[Mode]*Scene
}

type documentReport struct {
	Title string                 `json:"title"`
	Views map[string]sceneReport `json:"views"`
}

type sceneReport struct {
	Mode       Mode          `json:"mode"`
	Width      float64       `json:"width"`
	Height     float64       `json:"height"`
	ViewBox    Rect          `json:"view_box"`
	PartCount  int           `json:"part_count"`
	AxisCount  int           `json:"axis_count"`
	LabelCount int           `json:"label_count"`
	Labels     []labelReport `json:"labels"`
	Warnings   []string      `json:"warnings,omitempty"`
}

type labelReport struct {
	PartID    string `json:"part_id"`
	Number    string `json:"number"`
	Text      string `json:"text"`
	Anchor    Vec2   `json:"anchor"`
	Box       Rect   `json:"box"`
	Candidate int    `json:"candidate"`
}

func Export(doc *Document, outDir string) (*ExportResult, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}
	modes := []Mode{ModeAssembled, ModeExploded, ModeDetail}
	result := &ExportResult{Directory: outDir, Scenes: make(map[Mode]*Scene, len(modes))}
	report := documentReport{Title: doc.Title, Views: make(map[string]sceneReport, len(modes))}

	for _, mode := range modes {
		scene := BuildScene(doc, mode)
		result.Scenes[mode] = scene
		path := filepath.Join(outDir, string(mode)+".svg")
		if err := os.WriteFile(path, RenderSVG(scene), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", path, err)
		}
		result.Files = append(result.Files, path)
		report.Views[string(mode)] = summariseScene(scene)
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode layout report: %w", err)
	}
	data = append(data, '\n')
	path := filepath.Join(outDir, "layout.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return nil, fmt.Errorf("write %s: %w", path, err)
	}
	result.Files = append(result.Files, path)
	return result, nil
}

func summariseScene(scene *Scene) sceneReport {
	r := sceneReport{
		Mode: scene.Mode, Width: scene.Width, Height: scene.Height, ViewBox: scene.ViewBox,
		PartCount: len(scene.Items), AxisCount: len(scene.Axes),
		LabelCount: len(scene.Labels), Warnings: scene.Warnings,
	}
	for _, label := range scene.Labels {
		r.Labels = append(r.Labels, labelReport{
			PartID: label.PartID, Number: label.Number, Text: label.Text,
			Anchor: label.Anchor, Box: label.Box, Candidate: label.Candidate,
		})
	}
	return r
}
