package render

import (
	"fmt"
	"math"
	"sort"

	"sonarviz/internal/sonar"
)

type PlaneProjector struct {
	View     Rect
	XAxis    int
	YAxis    int
	MinX     float64
	MaxX     float64
	MinY     float64
	MaxY     float64
	Scale    float64
	centerX  float64
	centerY  float64
	screenCX float64
	screenCY float64
}

func NewPlaneProjector(points []sonar.Point, view Rect, xAxis, yAxis int) PlaneProjector {
	p := PlaneProjector{View: view, XAxis: xAxis, YAxis: yAxis}
	p.MinX, p.MaxX = math.Inf(1), math.Inf(-1)
	p.MinY, p.MaxY = math.Inf(1), math.Inf(-1)
	for _, point := range points {
		if point.Rejected {
			continue
		}
		values := [3]float64{point.X, point.Y, point.Z}
		x, y := values[xAxis], values[yAxis]
		p.MinX, p.MaxX = math.Min(p.MinX, x), math.Max(p.MaxX, x)
		p.MinY, p.MaxY = math.Min(p.MinY, y), math.Max(p.MaxY, y)
	}
	if math.IsInf(p.MinX, 1) {
		p.MinX, p.MaxX, p.MinY, p.MaxY = -1, 1, -1, 1
	}
	spanX := math.Max(p.MaxX-p.MinX, 0.5)
	spanY := math.Max(p.MaxY-p.MinY, 0.5)
	p.centerX = (p.MinX + p.MaxX) / 2
	p.centerY = (p.MinY + p.MaxY) / 2
	p.screenCX = float64(view.X) + float64(view.W)/2
	p.screenCY = float64(view.Y) + float64(view.H)/2
	p.Scale = math.Min(float64(view.W)/(spanX*1.18), float64(view.H)/(spanY*1.18))
	return p
}

func (p PlaneProjector) Project(x, y, z float64) (screenX, screenY float64) {
	values := [3]float64{x, y, z}
	screenX = p.screenCX + (values[p.XAxis]-p.centerX)*p.Scale
	screenY = p.screenCY - (values[p.YAxis]-p.centerY)*p.Scale
	return screenX, screenY
}

func renderSlices(data Dataset, path string, opts Options) error {
	c := NewCanvas(opts.Width, opts.Height, colors.background)
	drawHeader(c, "PLANAR SLICES / ORTHOGONAL SECTIONS",
		"TRUE THICKNESS SLABS   |   NO DEPTH INTERPOLATION   |   EMPTY PIXELS ARE UNOBSERVED")
	centers := chooseSliceCenters(data.Points, opts.SliceThickness)
	specs := []struct {
		title string
		xAxis int
		yAxis int
		axis  int
		label string
	}{
		{"XY PLAN", 0, 1, 2, "Z"},
		{"XZ SECTION", 0, 2, 1, "Y"},
		{"YZ SECTION", 1, 2, 0, "X"},
	}
	margin, gap := 48, 24
	panelW := (opts.Width - 2*margin - 2*gap) / 3
	panelY, panelH := 122, opts.Height-264
	for i, spec := range specs {
		x := margin + i*(panelW+gap)
		panel := Rect{X: x, Y: panelY, W: panelW, H: panelH}
		drawPanel(c, panel)
		center := centers[spec.axis]
		title := fmt.Sprintf("%s  @ %s=%.2f M", spec.title, spec.label, center)
		c.Text(panel.X+18, panel.Y+17, title, 2, colors.text)
		c.Text(panel.X+18, panel.Y+39, fmt.Sprintf("SLAB +/- %.2f M / UNINTERPOLATED", opts.SliceThickness/2), 1, colors.muted)
		slice := slicePoints(data.Points, spec.axis, center, opts.SliceThickness)
		view := Rect{X: panel.X + 18, Y: panel.Y + 62, W: panel.W - 36, H: panel.H - 126}
		drawPlaneGrid(c, view)
		projector := NewPlaneProjector(slice, view, spec.xAxis, spec.yAxis)
		drawn := drawPlaneCloud(c, projector, slice)
		drawPlaneAxes(c, projector, view, spec.xAxis, spec.yAxis, drawn)
	}
	drawSliceFooter(c, data, opts, centers)
	return c.Save(path)
}

func chooseSliceCenters(points []sonar.Point, thickness float64) [3]float64 {
	var structural [3][]float64
	var all [3][]float64
	for _, point := range points {
		if point.Rejected {
			continue
		}
		values := [3]float64{point.X, point.Y, point.Z}
		for axis := 0; axis < 3; axis++ {
			all[axis] = append(all[axis], values[axis])
			if point.Confidence >= 0.35 &&
				(point.Structure == sonar.StructureVertical || point.Structure == sonar.StructureSloped) {
				structural[axis] = append(structural[axis], values[axis])
			}
		}
	}
	var centers [3]float64
	for axis := 0; axis < 3; axis++ {
		values := structural[axis]
		if len(values) < 10 {
			values = all[axis]
		}
		centers[axis] = denseCenter(values, thickness)
	}
	return centers
}

func denseCenter(values []float64, thickness float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	bestStart, bestCount := 0, 0
	end := 0
	for start := 0; start < len(sorted); start++ {
		for end < len(sorted) && sorted[end] <= sorted[start]+thickness {
			end++
		}
		if end-start > bestCount {
			bestStart, bestCount = start, end-start
		}
	}
	start := bestStart
	stop := start + bestCount - 1
	if stop < start {
		stop = start
	}
	return (sorted[start] + sorted[stop]) / 2
}

func slicePoints(points []sonar.Point, axis int, center, thickness float64) []sonar.Point {
	out := make([]sonar.Point, 0, len(points)/4)
	half := thickness / 2
	for _, point := range points {
		if point.Rejected {
			continue
		}
		values := [3]float64{point.X, point.Y, point.Z}
		if math.Abs(values[axis]-center) <= half {
			out = append(out, point)
		}
	}
	return out
}

func drawPlaneGrid(c *Canvas, view Rect) {
	c.FillRect(view.X, view.Y, view.W, view.H, RGB(8, 20, 32))
	for i := 0; i <= 4; i++ {
		x := view.X + i*view.W/4
		y := view.Y + i*view.H/4
		c.FillRect(x, view.Y, 1, view.H, colors.grid.WithAlpha(0.30))
		c.FillRect(view.X, y, view.W, 1, colors.grid.WithAlpha(0.30))
	}
}

func drawPlaneCloud(c *Canvas, projector PlaneProjector, points []sonar.Point) int {
	type projected struct {
		point sonar.Point
		x, y  float64
	}
	items := make([]projected, 0, len(points))
	for _, point := range points {
		x, y := projector.Project(point.X, point.Y, point.Z)
		if !projector.View.Inside(int(math.Round(x)), int(math.Round(y))) {
			continue
		}
		items = append(items, projected{point: point, x: x, y: y})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].point.Confidence < items[j].point.Confidence
	})
	radius := 2.0
	if len(items) > 20000 {
		radius = 1.55
	}
	for _, item := range items {
		p := item.point
		col := StructureColor(p.Structure, p.Echo)
		alpha := 0.15 + 0.85*p.Alpha
		c.Splat(item.x, item.y, radius*(0.8+0.25*p.Confidence), alpha, col)
		if p.Confidence > 0.76 {
			c.Splat(item.x, item.y, 0.75, 0.45, scaleColor(col, 1.16))
		}
	}
	return len(items)
}

func drawPlaneAxes(c *Canvas, projector PlaneProjector, view Rect, xAxis, yAxis, drawn int) {
	names := []string{"X", "Y", "Z"}
	c.Text(view.X+6, view.Y-16, "+"+names[xAxis], 1, colors.accent)
	c.Text(view.Right()-12, view.Bottom()+8, "+"+names[xAxis], 1, colors.accent)
	c.Text(view.X+6, view.Bottom()+8, "+"+names[yAxis], 1, colors.warn)
	status := fmt.Sprintf("%d RETURNS", drawn)
	c.Text(view.Right()-textWidth(status, 1)-4, view.Y-16, status, 1, colors.muted)
}

func drawSliceFooter(c *Canvas, data Dataset, opts Options, centers [3]float64) {
	y := opts.Height - 124
	c.FillRect(48, y, opts.Width-96, 1, colors.panelEdge)
	c.Text(48, y+12, "SLICE CENTRES", 1, colors.muted)
	values := fmt.Sprintf("X %.2f M   Y %.2f M   Z %.2f M", centers[0], centers[1], centers[2])
	c.Text(48, y+28, values, 1, colors.text)
	c.Text(48, y+52, fmt.Sprintf("PLOTTED %d / %d RETURNS", data.Stats.Kept, data.Stats.Input), 1, colors.text)
	drawStructureLegend(c, opts.Width/2-90, y+10)
	c.Text(opts.Width-48-textWidth("EMPTY = NO RETURN", 1), y+12, "EMPTY = NO RETURN", 1, colors.warn)
	c.Text(opts.Width-48-textWidth("SLICES OMIT THE SURFACE TRACK", 1), y+32, "SLICES OMIT THE SURFACE TRACK", 1, colors.muted)
	c.Text(opts.Width-48-textWidth("PIXELS EXIST ONLY AT MEASURED RETURNS", 1), y+52,
		"PIXELS EXIST ONLY AT MEASURED RETURNS", 1, colors.muted)
}
