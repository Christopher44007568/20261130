package render

import (
	"math"
	"sort"

	"sonarviz/internal/sonar"
)

type drawPoint struct {
	point   sonar.Point
	screenX float64
	screenY float64
	depth   float64
}

func renderPointCloud(data Dataset, path string, opts Options, structure bool) error {
	c := NewCanvas(opts.Width, opts.Height, colors.background)
	title := "RAW SONAR RETURNS / ECHO INTENSITY"
	subtitle := "SLANT RANGE -> XYZ   |   LUMA = ECHO   |   OPACITY = CONFIDENCE   |   EMPTY = NO RETURN"
	if structure {
		title = "STRUCTURE VIEW / GEOMETRY-LED COLOUR"
		subtitle = "HUE = LOCAL SURFACE ORIENTATION   |   LUMA = ECHO   |   OPACITY = CONFIDENCE"
	}
	drawHeader(c, title, subtitle)
	plotPanel := Rect{X: 48, Y: 112, W: opts.Width - 420, H: opts.Height - 176}
	drawPanel(c, plotPanel)
	label := "ECHO AMPLITUDE"
	if structure {
		label = "SURFACE CLASS + ECHO"
	}
	c.Text(plotPanel.X+18, plotPanel.Y+16, label, 1, colors.accent)
	c.Text(plotPanel.X+18, plotPanel.Y+32, "LOW CONFIDENCE IS FADED, NEVER FILLED", 1, colors.muted)
	view := Rect{
		X: plotPanel.X + 30,
		Y: plotPanel.Y + 58,
		W: plotPanel.W - 60,
		H: plotPanel.H - 112,
	}
	projector := NewProjector(data.Points, data.Track, view, DefaultCamera())
	drawTrackGuide(c, projector, data.Track)
	drawn := drawCloud(c, projector, data.Points, structure)
	if structure {
		drawSilhouette(c, projector, data.Points, view)
	}
	projector.DrawTriad(c, view.X+30, view.Bottom()-18, 42)
	c.Text(view.X+8, view.Bottom()+14, "ORTHOGRAPHIC / WORLD XYZ", 1, colors.muted)
	right := "EMPTY = NO RETURN"
	c.Text(view.Right()-textWidth(right, 1)-8, view.Bottom()+14, right, 1, colors.muted)

	side := Rect{X: plotPanel.Right() + 24, Y: plotPanel.Y, W: 300, H: plotPanel.H}
	drawPanel(c, side)
	x, y := side.X+20, side.Y+20
	drawStats(c, x, y, side.W-40, data)
	y += 150
	c.FillRect(x, y, side.W-40, 1, colors.panelEdge)
	y += 18
	if structure {
		drawStructureLegend(c, x, y)
		y += 96
		drawEchoLegend(c, x, y, side.W-40)
		y += 54
		drawConfidenceLegend(c, x, y)
		y += 54
		c.Text(x, y, "HUE IS NOT HEIGHT", 1, colors.warn)
		c.Text(x, y+16, "TARGET EDGE TRACE DRAWN LAST", 1, colors.muted)
		c.Text(x, y+32, "TRACK CORRIDOR CLUTTER MASKED", 1, colors.muted)
	} else {
		drawEchoLegend(c, x, y, side.W-40)
		y += 62
		drawConfidenceLegend(c, x, y)
		y += 58
		c.FillRect(x, y, side.W-40, 1, colors.panelEdge)
		y += 18
		c.Text(x, y, "DISPLAY ORDER", 1, colors.muted)
		c.Text(x, y+20, "1  LOW-CONFIDENCE POINTS", 1, colors.text)
		c.Text(x, y+36, "2  HIGH-CONFIDENCE TARGET", 1, colors.accent)
		c.Text(x, y+52, "3  STRUCTURE EDGE TRACE", 1, colors.text)
		c.Text(x, y+82, "HULL CORRIDOR:", 1, colors.muted)
		c.Text(x, y+98, "FRAGMENT NOISE REMOVED", 1, colors.warn)
		c.Text(x, y+114, "COHERENT RETURNS KEPT", 1, colors.accent)
	}
	_ = drawn
	drawFooter(c, data, opts)
	return c.Save(path)
}

func drawTrackGuide(c *Canvas, projector Projector, track []sonar.Pose) {
	if len(track) < 2 {
		return
	}
	col := colors.track.WithAlpha(0.42)
	var previousX, previousY int
	for i, pose := range track {
		x, y, _ := projector.Project(pose.X, pose.Y, pose.Z)
		if i > 0 {
			c.DashedLine(previousX, previousY, int(math.Round(x)), int(math.Round(y)), col, 5, 5)
		}
		previousX, previousY = int(math.Round(x)), int(math.Round(y))
	}
}

func drawCloud(c *Canvas, projector Projector, points []sonar.Point, structure bool) int {
	drawn := make([]drawPoint, 0, len(points))
	for _, point := range points {
		if point.Rejected || !point.IsFinite() {
			continue
		}
		x, y, depth := projector.Project(point.X, point.Y, point.Z)
		drawn = append(drawn, drawPoint{point: point, screenX: x, screenY: y, depth: depth})
	}
	sort.SliceStable(drawn, func(i, j int) bool {
		a, b := drawn[i], drawn[j]
		if math.Abs(a.point.Confidence-b.point.Confidence) > 0.015 {
			return a.point.Confidence < b.point.Confidence
		}
		return a.depth > b.depth
	})
	radius := 1.65
	if len(drawn) < 12000 {
		radius = 2.15
	}
	if len(drawn) > 120000 {
		radius = 1.2
	}
	for _, item := range drawn {
		p := item.point
		col := EchoColor(p.Echo)
		if structure {
			col = StructureColor(p.Structure, p.Echo)
		}
		alpha := 0.18 + 0.82*p.Alpha
		dotRadius := radius * (0.80 + 0.25*p.Confidence)
		c.Splat(item.screenX, item.screenY, dotRadius, alpha, col)
		if p.Confidence > 0.76 {
			core := scaleColor(col, 1.18)
			c.Splat(item.screenX, item.screenY, 0.72, 0.52, core)
		}
	}
	return len(drawn)
}

func drawSilhouette(c *Canvas, projector Projector, points []sonar.Point, view Rect) {
	mask := make([]bool, view.W*view.H)
	for _, point := range points {
		if point.Rejected || point.Confidence < 0.50 || point.Structure == sonar.StructureRough {
			continue
		}
		x, y, _ := projector.Project(point.X, point.Y, point.Z)
		px, py := int(math.Round(x))-view.X, int(math.Round(y))-view.Y
		for oy := -1; oy <= 1; oy++ {
			for ox := -1; ox <= 1; ox++ {
				qx, qy := px+ox, py+oy
				if qx >= 0 && qy >= 0 && qx < view.W && qy < view.H {
					mask[qy*view.W+qx] = true
				}
			}
		}
	}
	labels := make([]int, len(mask))
	areas := map[int]int{}
	queue := make([]int, 0, 512)
	nextLabel := 0
	for i, occupied := range mask {
		if !occupied || labels[i] != 0 {
			continue
		}
		nextLabel++
		labels[i] = nextLabel
		queue = append(queue[:0], i)
		for head := 0; head < len(queue); head++ {
			at := queue[head]
			areas[nextLabel]++
			x, y := at%view.W, at/view.W
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					qx, qy := x+dx, y+dy
					if qx < 0 || qy < 0 || qx >= view.W || qy >= view.H {
						continue
					}
					q := qy*view.W + qx
					if mask[q] && labels[q] == 0 {
						labels[q] = nextLabel
						queue = append(queue, q)
					}
				}
			}
		}
	}
	edge := RGB(226, 249, 255).WithAlpha(0.34)
	for y := 0; y < view.H; y++ {
		for x := 0; x < view.W; x++ {
			at := y*view.W + x
			label := labels[at]
			if label == 0 || areas[label] < 28 {
				continue
			}
			boundary := x == 0 || y == 0 || x == view.W-1 || y == view.H-1 ||
				!mask[at-1] || !mask[at+1] || !mask[at-view.W] || !mask[at+view.W]
			if boundary {
				c.blend(view.X+x, view.Y+y, edge)
			}
		}
	}
}
