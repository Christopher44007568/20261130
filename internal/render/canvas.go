package render

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

type Canvas struct {
	Img   *image.RGBA
	fonts *fontSet
	faces map[string]font.Face
}

func NewCanvas(w, h int) (*Canvas, error) {
	fs, err := loadFonts()
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 243, G: 240, B: 232, A: 255}), image.Point{}, draw.Src)
	return &Canvas{Img: img, fonts: fs, faces: make(map[string]font.Face)}, nil
}

func (c *Canvas) FillRect(x, y, w, h float64, col color.Color) {
	r := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(x+w)), int(math.Ceil(y+h)))
	r = r.Intersect(c.Img.Bounds())
	if r.Empty() {
		return
	}
	op := draw.Src
	if _, _, _, a := col.RGBA(); a < 0xffff {
		op = draw.Over
	}
	draw.Draw(c.Img, r, image.NewUniform(col), image.Point{}, op)
}

func (c *Canvas) BlendRect(x, y, w, h float64, col color.Color) {
	r := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(x+w)), int(math.Ceil(y+h)))
	r = r.Intersect(c.Img.Bounds())
	if r.Empty() {
		return
	}
	draw.Draw(c.Img, r, image.NewUniform(col), image.Point{}, draw.Over)
}

func (c *Canvas) DrawImage(src image.Image, x, y int) {
	r := image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy())
	draw.Draw(c.Img, r, src, src.Bounds().Min, draw.Over)
}

type point struct{ X, Y float64 }

func (c *Canvas) polygon(points []point, col color.Color) {
	if len(points) < 3 {
		return
	}
	minX, minY := points[0].X, points[0].Y
	maxX, maxY := points[0].X, points[0].Y
	for _, p := range points[1:] {
		minX = math.Min(minX, p.X)
		minY = math.Min(minY, p.Y)
		maxX = math.Max(maxX, p.X)
		maxY = math.Max(maxY, p.Y)
	}
	pad := 2.0
	ox, oy := math.Floor(minX-pad), math.Floor(minY-pad)
	w := int(math.Ceil(maxX+pad)) - int(ox)
	h := int(math.Ceil(maxY+pad)) - int(oy)
	if w <= 0 || h <= 0 {
		return
	}
	ras := vector.NewRasterizer(w, h)
	ras.MoveTo(float32(points[0].X-ox), float32(points[0].Y-oy))
	for _, p := range points[1:] {
		ras.LineTo(float32(p.X-ox), float32(p.Y-oy))
	}
	ras.ClosePath()
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	ras.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	dst := image.Rect(int(ox), int(oy), int(ox)+w, int(oy)+h).Intersect(c.Img.Bounds())
	draw.DrawMask(c.Img, dst, image.NewUniform(col), image.Point{}, mask, image.Pt(dst.Min.X-int(ox), dst.Min.Y-int(oy)), draw.Over)
}

func (c *Canvas) FillPolygon(points []point, col color.Color) {
	c.polygon(points, col)
}

func (c *Canvas) FillCircle(cx, cy, r float64, col color.Color) {
	const n = 36
	pts := make([]point, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / n
		pts[i] = point{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	c.polygon(pts, col)
}

func (c *Canvas) StrokeCircle(cx, cy, r, width float64, col color.Color) {
	const n = 48
	outer := make([]point, n)
	inner := make([]point, n)
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * float64(i) / n
		outer[i] = point{cx + (r+width/2)*math.Cos(a), cy + (r+width/2)*math.Sin(a)}
		inner[i] = point{cx + (r-width/2)*math.Cos(a), cy + (r-width/2)*math.Sin(a)}
	}
	pts := append(outer, reverse(inner)...)
	c.polygon(pts, col)
}

func reverse(p []point) []point {
	out := make([]point, len(p))
	for i := range p {
		out[i] = p[len(p)-1-i]
	}
	return out
}

func (c *Canvas) Line(x1, y1, x2, y2, width float64, col color.Color) {
	c.Polyline([]point{{x1, y1}, {x2, y2}}, width, col)
}

func (c *Canvas) Polyline(points []point, width float64, col color.Color) {
	if len(points) < 2 {
		return
	}
	for i := 1; i < len(points); i++ {
		c.strokeSegment(points[i-1], points[i], width, col)
	}
	for i := 1; i < len(points)-1; i++ {
		c.FillCircle(points[i].X, points[i].Y, width/2, col)
	}
}

func (c *Canvas) strokeSegment(a, b point, width float64, col color.Color) {
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	if l < 0.01 {
		return
	}
	nx, ny := -dy/l*width/2, dx/l*width/2
	c.polygon([]point{
		{a.X + nx, a.Y + ny},
		{b.X + nx, b.Y + ny},
		{b.X - nx, b.Y - ny},
		{a.X - nx, a.Y - ny},
	}, col)
}

func (c *Canvas) Arrow(x1, y1, x2, y2, width, head float64, col color.Color) {
	dx, dy := x2-x1, y2-y1
	l := math.Hypot(dx, dy)
	if l < 0.01 {
		return
	}
	ux, uy := dx/l, dy/l
	px, py := -uy, ux
	bx, by := x2-ux*head*0.72, y2-uy*head*0.72
	c.Line(x1, y1, bx, by, width, col)
	c.polygon([]point{
		{x2, y2},
		{bx + px*head*0.58, by + py*head*0.58},
		{bx - px*head*0.58, by - py*head*0.58},
	}, col)
}

func (c *Canvas) DashedLine(x1, y1, x2, y2, dash, gap, width float64, col color.Color) {
	l := math.Hypot(x2-x1, y2-y1)
	if l < 0.01 {
		return
	}
	ux, uy := (x2-x1)/l, (y2-y1)/l
	for d := 0.0; d < l; d += dash + gap {
		e := math.Min(d+dash, l)
		c.Line(x1+ux*d, y1+uy*d, x1+ux*e, y1+uy*e, width, col)
	}
}

func (c *Canvas) FillRoundRect(x, y, w, h, r float64, col color.Color) {
	c.polygon(roundRectPoints(x, y, w, h, r), col)
}

func (c *Canvas) StrokeRoundRect(x, y, w, h, r, sw float64, col color.Color) {
	half := sw / 2
	outer := roundRectPoints(x-half, y-half, w+sw, h+sw, r+half)
	inner := reverse(roundRectPoints(x+half, y+half, w-sw, h-sw, math.Max(0, r-half)))
	c.polygon(append(outer, inner...), col)
}

func roundRectPoints(x, y, w, h, r float64) []point {
	const steps = 7
	r = math.Min(math.Max(0, r), math.Min(w, h)/2)
	if r < 0.01 {
		return []point{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}
	}
	pts := make([]point, 0, 4*(steps+1))
	pts = append(pts, point{x + r, y})
	pts = append(pts, point{x + w - r, y})
	for i := 1; i <= steps; i++ {
		a := -math.Pi/2 + math.Pi/2*float64(i)/steps
		pts = append(pts, point{x + w - r + r*math.Cos(a), y + r + r*math.Sin(a)})
	}
	pts = append(pts, point{x + w, y + h - r})
	for i := 1; i <= steps; i++ {
		a := math.Pi / 2 * float64(i) / steps
		pts = append(pts, point{x + w - r + r*math.Cos(a), y + h - r + r*math.Sin(a)})
	}
	pts = append(pts, point{x + r, y + h})
	for i := 1; i <= steps; i++ {
		a := math.Pi/2 + math.Pi/2*float64(i)/steps
		pts = append(pts, point{x + r + r*math.Cos(a), y + h - r + r*math.Sin(a)})
	}
	pts = append(pts, point{x, y + r})
	for i := 1; i <= steps; i++ {
		a := math.Pi + math.Pi/2*float64(i)/steps
		pts = append(pts, point{x + r + r*math.Cos(a), y + r + r*math.Sin(a)})
	}
	return pts
}
