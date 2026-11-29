package render

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"

	"terrainviz/internal/dem"
)

// View is a rectangle in source-grid coordinates. Y points south.
type View struct {
	X0, Y0, X1, Y1 float64
}

// FullView returns the full extent of a grid.
func FullView(g *dem.Grid) View {
	return View{X0: 0, Y0: 0, X1: float64(g.W - 1), Y1: float64(g.H - 1)}
}

// MapOptions controls a rendered terrain map.
type MapOptions struct {
	Width, Height int
	Lighting      Lighting
	Contours      []Contour
	Interval      float64
	MajorEvery    int
	Legend        bool
	NoLabels      bool
	Markers       []View
}

// RenderMap renders terrain, aspect colour, hillshade, and contours. Lighting
// affects only pixel colour; it never changes the elevation used by shading,
// contours, or cliff detection.
func RenderMap(g *dem.Grid, view View, opts MapOptions) (*image.NRGBA, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}
	if opts.Width < 2 || opts.Height < 2 {
		return nil, fmt.Errorf("output size must be at least 2x2")
	}
	if view.X1 <= view.X0 || view.Y1 <= view.Y0 {
		return nil, fmt.Errorf("invalid view: %+v", view)
	}
	if len(opts.Lighting.Lights) == 0 {
		opts.Lighting = DefaultLighting()
	}
	if opts.MajorEvery <= 0 {
		opts.MajorEvery = 5
	}
	c := newCanvas(opts.Width, opts.Height)
	dxView := view.X1 - view.X0
	dyView := view.Y1 - view.Y0
	for py := 0; py < opts.Height; py++ {
		gy := view.Y0 + (float64(py)+0.5)/float64(opts.Height)*dyView
		for px := 0; px < opts.Width; px++ {
			gx := view.X0 + (float64(px)+0.5)/float64(opts.Width)*dxView
			_, dzdx, dzdy := SurfaceSamples(g, gx, gy)
			shade := opts.Lighting.Shade(dzdx, dzdy)
			base := AspectRGB(dzdx, dzdy)
			factor := 0.22 + 0.95*shade
			c.set(px, py, rgb{R: base.R * factor, G: base.G * factor, B: base.B * factor})
		}
	}
	drawContours(c, view, opts.Contours, opts.Interval, opts.MajorEvery)
	if !opts.NoLabels {
		drawContourLabels(c, view, opts.Contours, opts.Interval, opts.MajorEvery)
	}
	for _, marker := range opts.Markers {
		drawView(c, view, marker)
	}
	if opts.Legend {
		drawAspectLegend(c)
	}
	return c.img, nil
}

func drawContourLabels(c *canvas, view View, contours []Contour, interval float64, majorEvery int) {
	scale := 1
	if c.h >= 420 {
		scale = 2
	}
	used := make(map[[2]int]bool)
	for _, contour := range contours {
		if interval <= 0 {
			continue
		}
		q := contour.Level / interval
		if math.Abs(q-math.Round(q)) > 1e-6 || int64(math.Round(q))%int64(majorEvery) != 0 {
			continue
		}
		text := formatLevel(contour.Level)
		labelW := textWidth(text, scale)
		labelH := 7 * scale
		var lx, ly int
		found := false
		step := maxInt(len(contour.Points)/48, 1)
		for i := step; i < len(contour.Points)-step; i += step {
			p0, p1 := contour.Points[i-step], contour.Points[i]
			x0, y0 := mapPoint(p0, view, c.w, c.h)
			x1, y1 := mapPoint(p1, view, c.w, c.h)
			if math.Abs(y1-y0) > math.Max(0.8, math.Abs(x1-x0)*0.55) {
				continue
			}
			cx, cy := int(x1), int(y1)
			if cx < 18 || cy < 20 || cx+labelW+10 >= c.w-12 || cy+8 >= c.h-10 {
				continue
			}
			cell := [2]int{cx / 90, cy / 34}
			if used[cell] {
				continue
			}
			lx, ly, found = cx+4, cy-labelH-3, true
			used[cell] = true
			break
		}
		if !found {
			continue
		}
		fillRect(c, lx-3, ly-2, lx+labelW+3, ly+labelH+2, rgb{R: 0.98, G: 0.95, B: 0.86}, 0.72)
		drawText(c, lx, ly, text, scale, rgb{R: 0.10, G: 0.08, B: 0.055}, 0.94)
	}
}

func formatLevel(level float64) string {
	if math.Abs(level-math.Round(level)) < 1e-6 {
		return fmt.Sprintf("%.0f", level)
	}
	if math.Abs(level*10-math.Round(level*10)) < 1e-6 {
		return fmt.Sprintf("%.1f", level)
	}
	return fmt.Sprintf("%.2f", level)
}

func drawContours(c *canvas, view View, contours []Contour, interval float64, majorEvery int) {
	lineColor := rgb{R: 0.075, G: 0.060, B: 0.045}
	haloColor := rgb{R: 0.95, G: 0.92, B: 0.82}
	for _, contour := range contours {
		major := false
		if interval > 0 {
			q := contour.Level / interval
			major = math.Abs(q-math.Round(q)) < 1e-6 && int64(math.Round(q))%int64(majorEvery) == 0
		}
		width, alpha := 0.85, 0.48
		if major {
			width, alpha = 1.55, 0.76
		}
		for i := 1; i < len(contour.Points); i++ {
			x0, y0 := mapPoint(contour.Points[i-1], view, c.w, c.h)
			x1, y1 := mapPoint(contour.Points[i], view, c.w, c.h)
			if !segmentTouchesCanvas(x0, y0, x1, y1, c.w, c.h) {
				continue
			}
			if major {
				c.line(x0, y0, x1, y1, width+1.3, haloColor, 0.22)
			}
			c.line(x0, y0, x1, y1, width, lineColor, alpha)
		}
	}
}

func drawView(c *canvas, view, marker View) {
	x0, y0 := mapPoint(Point{X: marker.X0, Y: marker.Y0}, view, c.w, c.h)
	x1, y1 := mapPoint(Point{X: marker.X1, Y: marker.Y1}, view, c.w, c.h)
	col := rgb{R: 1.0, G: 0.77, B: 0.22}
	c.strokeRect(x0, y0, x1, y1, 2.2, rgb{R: 0.10, G: 0.07, B: 0.02}, 0.72)
	c.strokeRect(x0, y0, x1, y1, 1.35, col, 0.98)
	corner := math.Min(12, math.Min(math.Abs(x1-x0), math.Abs(y1-y0))*0.18)
	c.line(x0, y0, x0+corner, y0, 0.75, col, 0.9)
	c.line(x0, y1, x0+corner, y1, 0.75, col, 0.9)
	c.line(x1, y0, x1-corner, y0, 0.75, col, 0.9)
	c.line(x1, y1, x1-corner, y1, 0.75, col, 0.9)
}

func drawAspectLegend(c *canvas) {
	cx, cy := float64(c.w-52), 52.0
	c.disc(cx, cy+1, 41, rgb{R: 0.04, G: 0.045, B: 0.05}, 0.36)
	const segments = 72
	r := 28.0
	for i := 0; i < segments; i++ {
		a0 := 2 * math.Pi * float64(i) / segments
		a1 := 2 * math.Pi * float64(i+1) / segments
		az := 360 * float64(i) / segments
		col := hsvToRGB(210-az, 0.72, 0.94)
		x0, y0 := cx+math.Sin(a0)*r, cy-math.Cos(a0)*r
		x1, y1 := cx+math.Sin(a1)*r, cy-math.Cos(a1)*r
		c.line(x0, y0, x1, y1, 6.5, col, 0.95)
	}
	c.line(cx, cy-r-5, cx, cy-r+5, 2.2, rgb{R: 1, G: 1, B: 1}, 0.98)
	c.line(cx-4, cy-r+1, cx, cy-r-5, 1.6, rgb{R: 1, G: 1, B: 1}, 0.98)
	c.line(cx+4, cy-r+1, cx, cy-r-5, 1.6, rgb{R: 1, G: 1, B: 1}, 0.98)
}

func mapPoint(p Point, view View, w, h int) (float64, float64) {
	x := (p.X - view.X0) / (view.X1 - view.X0) * float64(w-1)
	y := (p.Y - view.Y0) / (view.Y1 - view.Y0) * float64(h-1)
	return x, y
}

func segmentTouchesCanvas(x0, y0, x1, y1 float64, w, h int) bool {
	margin := 2.0
	return math.Max(x0, x1) >= -margin && math.Min(x0, x1) <= float64(w)+margin &&
		math.Max(y0, y1) >= -margin && math.Min(y0, y1) <= float64(h)+margin
}

// CliffView locates the steepest broad slope and returns a crop around it.
func CliffView(g *dem.Grid, aspectRatio float64) View {
	if aspectRatio <= 0 {
		aspectRatio = 4.0 / 3.0
	}
	w, h := g.W, g.H
	grad := make([]float64, w*h)
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			dx := (g.At(x+1, y) - g.At(x-1, y)) / (2 * g.CellSize)
			dy := (g.At(x, y+1) - g.At(x, y-1)) / (2 * g.CellSize)
			grad[y*w+x] = math.Hypot(dx, dy)
		}
	}
	integral := make([]float64, (w+1)*(h+1))
	for y := 0; y < h; y++ {
		var row float64
		for x := 0; x < w; x++ {
			row += grad[y*w+x]
			integral[(y+1)*(w+1)+x+1] = integral[y*(w+1)+x+1] + row
		}
	}
	boxRadius := 3
	bestX, bestY := w/2, h/2
	var best float64
	margin := boxRadius + 2
	for y := margin; y < h-margin; y++ {
		for x := margin; x < w-margin; x++ {
			x0, y0 := x-boxRadius, y-boxRadius
			x1, y1 := x+boxRadius+1, y+boxRadius+1
			sum := integral[y1*(w+1)+x1] - integral[y0*(w+1)+x1] -
				integral[y1*(w+1)+x0] + integral[y0*(w+1)+x0]
			if sum > best {
				best, bestX, bestY = sum, x, y
			}
		}
	}
	span := math.Min(float64(w), float64(h)) * 0.40
	span = math.Max(span, 32)
	viewW := math.Min(span, float64(w-1))
	viewH := math.Min(viewW/aspectRatio, float64(h-1))
	viewW = math.Min(viewW, viewH*aspectRatio)
	cx, cy := float64(bestX), float64(bestY)
	x0 := clamp(cx-viewW/2, 0, float64(w-1)-viewW)
	y0 := clamp(cy-viewH/2, 0, float64(h-1)-viewH)
	return View{X0: x0, Y0: y0, X1: x0 + viewW, Y1: y0 + viewH}
}

// EncodePNG writes an image, creating no parent directories implicitly.
func EncodePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
