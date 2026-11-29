package render

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"sonarviz/internal/sonar"
)

type Options struct {
	Width          int
	Height         int
	SliceThickness float64
}

func DefaultOptions() Options {
	return Options{Width: 1720, Height: 980, SliceThickness: 0.9}
}

type Dataset struct {
	Points []sonar.Point
	Track  []sonar.Pose
	Stats  sonar.Stats
}

type palette struct {
	background Color
	panel      Color
	panelEdge  Color
	grid       Color
	text       Color
	muted      Color
	accent     Color
	warn       Color
	track      Color
}

var colors = palette{
	background: RGB(7, 15, 25),
	panel:      RGB(10, 24, 38),
	panelEdge:  RGB(36, 68, 92),
	grid:       RGB(35, 58, 77),
	text:       RGB(224, 238, 247),
	muted:      RGB(121, 151, 171),
	accent:     RGB(69, 213, 197),
	warn:       RGB(255, 159, 92),
	track:      RGB(129, 153, 171),
}

// RenderAll writes the three requested views without external plotting or
// font packages.
func RenderAll(data Dataset, outputDir string, opts Options) ([]string, error) {
	if opts.Width < 900 {
		opts.Width = 900
	}
	if opts.Height < 600 {
		opts.Height = 600
	}
	if opts.SliceThickness <= 0 {
		opts.SliceThickness = 0.9
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}
	rawPath := filepath.Join(outputDir, "00_raw_points.png")
	structurePath := filepath.Join(outputDir, "01_structure.png")
	slicePath := filepath.Join(outputDir, "02_planar_slices.png")
	if err := renderPointCloud(data, rawPath, opts, false); err != nil {
		return nil, err
	}
	if err := renderPointCloud(data, structurePath, opts, true); err != nil {
		return nil, err
	}
	if err := renderSlices(data, slicePath, opts); err != nil {
		return nil, err
	}
	return []string{rawPath, structurePath, slicePath}, nil
}

func drawHeader(c *Canvas, title, subtitle string) {
	c.FillRect(0, 0, c.Width, 6, colors.accent)
	c.Text(48, 30, title, 3, colors.text)
	c.Text(49, 62, subtitle, 1, colors.muted)
	c.FillRect(48, 88, c.Width-96, 1, colors.panelEdge)
	c.Text(c.Width-340, 34, "ZERO-DEPENDENCY GO RASTER", 1, colors.muted)
	c.Text(c.Width-340, 50, "NO HEIGHT COLOUR / NO INTERPOLATION", 1, colors.muted)
}

func drawPanel(c *Canvas, r Rect) {
	c.FillRect(r.X, r.Y, r.W, r.H, colors.panel)
	c.OutlineRect(r.X, r.Y, r.W, r.H, 1, colors.panelEdge)
	c.FillRect(r.X, r.Y, 42, 2, colors.accent)
}

func drawFooter(c *Canvas, data Dataset, opts Options) {
	y := c.Height - 44
	c.FillRect(48, y, c.Width-96, 1, colors.panelEdge)
	text := fmt.Sprintf("PLOTTED %d / %d RETURNS   |   WEAK ECHO %d   |   HULL-CORRIDOR NOISE MASKED %d",
		data.Stats.Kept, data.Stats.Input, data.Stats.WeakEchoes, data.Stats.HullRejected)
	c.Text(48, y+14, text, 1, colors.muted)
	right := fmt.Sprintf("SLICE SLAB %.2f M", opts.SliceThickness)
	c.Text(c.Width-48-textWidth(right, 1), y+14, right, 1, colors.muted)
}

func drawStats(c *Canvas, x, y, width int, data Dataset) {
	c.Text(x, y, "DISPLAY AUDIT", 2, colors.text)
	y += 34
	lines := []struct {
		label string
		value int
		col   Color
	}{
		{"INPUT RETURNS", data.Stats.Input, colors.text},
		{"PLOTTED", data.Stats.Kept, colors.accent},
		{"WEAK ECHO", data.Stats.WeakEchoes, colors.warn},
		{"TRACK MASKED", data.Stats.HullRejected, colors.warn},
		{"INVALID / RANGE", data.Stats.Invalid + data.Stats.RangeReject, colors.muted},
	}
	for _, line := range lines {
		c.Text(x, y, line.label, 1, colors.muted)
		value := fmt.Sprintf("%d", line.value)
		c.Text(x+width-textWidth(value, 1), y, value, 1, line.col)
		y += 19
	}
}

func drawEchoLegend(c *Canvas, x, y, width int) {
	c.Text(x, y, "ECHO STRENGTH", 1, colors.muted)
	y += 16
	stripH := 14
	for px := 0; px < width; px++ {
		t := float64(px) / math.Max(1, float64(width-1))
		c.FillRect(x+px, y, 1, stripH, EchoColor(t))
	}
	c.OutlineRect(x, y, width, stripH, 1, colors.panelEdge)
	c.Text(x, y+stripH+5, "WEAK", 1, colors.muted)
	c.Text(x+width-textWidth("STRONG", 1), y+stripH+5, "STRONG", 1, colors.muted)
}

func drawStructureLegend(c *Canvas, x, y int) {
	c.Text(x, y, "GEOMETRY CLASS", 1, colors.muted)
	y += 18
	items := []struct {
		label string
		class sonar.Structure
	}{
		{"HORIZONTAL", sonar.StructureHorizontal},
		{"SLOPED", sonar.StructureSloped},
		{"VERTICAL", sonar.StructureVertical},
		{"ROUGH / EDGE", sonar.StructureRough},
	}
	for _, item := range items {
		c.FillRect(x, y+1, 10, 10, StructureColor(item.class, 0.78))
		c.Text(x+17, y, item.label, 1, colors.text)
		y += 17
	}
}

func drawConfidenceLegend(c *Canvas, x, y int) {
	c.Text(x, y, "CONFIDENCE FADE", 1, colors.muted)
	y += 16
	for i := 0; i < 6; i++ {
		alpha := 0.10 + 0.9*math.Pow(float64(i)/5, 1.45)
		col := colors.accent.WithAlpha(alpha)
		c.FillRect(x+i*17, y, 12, 12, col)
	}
	c.Text(x, y+18, "LOW", 1, colors.muted)
	c.Text(x+88, y+18, "HIGH", 1, colors.muted)
}
