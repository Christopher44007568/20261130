package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

const (
	CanvasWidth  = 300
	CanvasHeight = 225
	superSample  = 4
)

var (
	oceanColor = RGB8{R: 232, G: 240, B: 248}
	landColor  = RGB8{R: 214, G: 205, B: 184}
)

type Canvas struct {
	img   *image.RGBA
	scale int
}

func NewCanvas() *Canvas {
	return &Canvas{
		img:   image.NewRGBA(image.Rect(0, 0, CanvasWidth*superSample, CanvasHeight*superSample)),
		scale: superSample,
	}
}

func (c *Canvas) fill(rgb RGB8) {
	col := color.RGBA{R: rgb.R, G: rgb.G, B: rgb.B, A: 255}
	for y := 0; y < c.img.Rect.Dy(); y++ {
		for x := 0; x < c.img.Rect.Dx(); x++ {
			c.img.SetRGBA(x, y, col)
		}
	}
}

func (c *Canvas) point(p Vec2) Vec2 {
	return Vec2{X: p.X * float64(c.scale), Y: p.Y * float64(c.scale)}
}

func (c *Canvas) set(x, y int, rgb RGB8) {
	if x < 0 || y < 0 || x >= c.img.Rect.Dx() || y >= c.img.Rect.Dy() {
		return
	}
	i := c.img.PixOffset(x, y)
	c.img.Pix[i+0] = rgb.R
	c.img.Pix[i+1] = rgb.G
	c.img.Pix[i+2] = rgb.B
	c.img.Pix[i+3] = 255
}

func (c *Canvas) fillPolygon(points []Vec2, rgb RGB8) {
	if len(points) < 3 {
		return
	}
	scaled := make([]Vec2, len(points))
	minY, maxY := math.Inf(1), math.Inf(-1)
	for i, p := range points {
		scaled[i] = c.point(p)
		minY = math.Min(minY, scaled[i].Y)
		maxY = math.Max(maxY, scaled[i].Y)
	}
	y0 := max(0, int(math.Floor(minY)))
	y1 := min(c.img.Rect.Dy()-1, int(math.Ceil(maxY)))
	var xs []float64
	for y := y0; y <= y1; y++ {
		sy := float64(y) + 0.5
		xs = xs[:0]
		for i, j := 0, len(scaled)-1; i < len(scaled); j, i = i, i+1 {
			a, b := scaled[i], scaled[j]
			if (a.Y > sy) == (b.Y > sy) {
				continue
			}
			xs = append(xs, (b.X-a.X)*(sy-a.Y)/(b.Y-a.Y)+a.X)
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			xa, xb := xs[i], xs[i+1]
			if xa > xb {
				xa, xb = xb, xa
			}
			start := max(0, int(math.Ceil(xa-0.5)))
			end := min(c.img.Rect.Dx()-1, int(math.Floor(xb-0.5)))
			for x := start; x <= end; x++ {
				c.set(x, y, rgb)
			}
		}
	}
}

func (c *Canvas) fillCapsule(a, b Vec2, width float64, rgb RGB8) {
	aa, bb := c.point(a), c.point(b)
	r := width * float64(c.scale) * 0.5
	minX := int(math.Floor(math.Min(aa.X, bb.X) - r - 1))
	maxX := int(math.Ceil(math.Max(aa.X, bb.X) + r + 1))
	minY := int(math.Floor(math.Min(aa.Y, bb.Y) - r - 1))
	maxY := int(math.Ceil(math.Max(aa.Y, bb.Y) + r + 1))
	r2 := r * r
	for y := max(0, minY); y <= min(c.img.Rect.Dy()-1, maxY); y++ {
		for x := max(0, minX); x <= min(c.img.Rect.Dx()-1, maxX); x++ {
			p := Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			if distToSegmentSq(p, aa, bb) <= r2 {
				c.set(x, y, rgb)
			}
		}
	}
}

func distToSegmentSq(p, a, b Vec2) float64 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den < 1e-12 {
		return p.Sub(a).Dot(p.Sub(a))
	}
	t := clamp(p.Sub(a).Dot(ab)/den, 0, 1)
	d := p.Sub(a.Add(ab.Mul(t)))
	return d.Dot(d)
}

func (c *Canvas) fillDisk(center Vec2, radius float64, rgb RGB8) {
	p := c.point(center)
	r := radius * float64(c.scale)
	r2 := r * r
	for y := max(0, int(p.Y-r-1)); y <= min(c.img.Rect.Dy()-1, int(p.Y+r+1)); y++ {
		for x := max(0, int(p.X-r-1)); x <= min(c.img.Rect.Dx()-1, int(p.X+r+1)); x++ {
			dx := float64(x) + 0.5 - p.X
			dy := float64(y) + 0.5 - p.Y
			if dx*dx+dy*dy <= r2 {
				c.set(x, y, rgb)
			}
		}
	}
}

func (c *Canvas) downsample() *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, CanvasWidth, CanvasHeight))
	n := float64(c.scale * c.scale)
	for y := 0; y < CanvasHeight; y++ {
		for x := 0; x < CanvasWidth; x++ {
			var r, g, b float64
			for sy := 0; sy < c.scale; sy++ {
				for sx := 0; sx < c.scale; sx++ {
					i := c.img.PixOffset(x*c.scale+sx, y*c.scale+sy)
					r += float64(c.img.Pix[i])
					g += float64(c.img.Pix[i+1])
					b += float64(c.img.Pix[i+2])
				}
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r/n + 0.5), G: uint8(g/n + 0.5), B: uint8(b/n + 0.5), A: 255,
			})
		}
	}
	return dst
}

func drawArrow(c *Canvas, a Arrow, rgb RGB8) {
	if a.Calm {
		c.fillDisk(a.Center, a.CalmRadius, rgb)
		c.fillDisk(a.Center, a.CalmRadius*0.42, oceanColor)
		return
	}
	u := a.unit()
	tip := a.head()
	base := tip.Sub(u.Mul(a.HeadLength))
	c.fillCapsule(a.tail(), base.Add(u.Mul(0.5)), a.Width, rgb)
	left, right := a.headCorners()
	c.fillPolygon([]Vec2{tip, left, right}, rgb)
}

func renderFrame(land Land, samples []WindSample) *image.RGBA {
	c := NewCanvas()
	c.fill(oceanColor)
	for _, s := range samples {
		drawArrow(c, s.Arrow, speedColor(s.Speed))
	}
	for _, p := range land.Polygons {
		c.fillPolygon(p.Points, landColor)
	}
	return c.downsample()
}
