package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
	"strings"
)

// Canvas renders at 2x and downsamples once, giving lines and circles a clean
// antialiased edge without any external graphics package.
type Canvas struct {
	W, H int
	SS   int
	img  *image.RGBA
}

func NewCanvas(w, h int) *Canvas {
	const ss = 2
	return &Canvas{
		W: w, H: h, SS: ss,
		img: image.NewRGBA(image.Rect(0, 0, w*ss, h*ss)),
	}
}

func (c *Canvas) Clear(col color.NRGBA) {
	FillImage(c.img, col)
}

func FillImage(img *image.RGBA, col color.NRGBA) {
	b := img.Bounds()
	r, g, bl := uint8(col.R), uint8(col.G), uint8(col.B)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+b.Dx()*4]
		for x := 0; x < b.Dx(); x++ {
			row[x*4+0] = r
			row[x*4+1] = g
			row[x*4+2] = bl
			row[x*4+3] = 255
		}
	}
}

func (c *Canvas) blendInternal(x, y int, col color.NRGBA) {
	if col.A == 0 {
		return
	}
	b := c.img.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return
	}
	i := y*c.img.Stride + x*4
	p := c.img.Pix
	if col.A == 255 {
		p[i] = col.R
		p[i+1] = col.G
		p[i+2] = col.B
		p[i+3] = 255
		return
	}
	a := float64(col.A) / 255
	p[i] = uint8(float64(col.R)*a + float64(p[i])*(1-a))
	p[i+1] = uint8(float64(col.G)*a + float64(p[i+1])*(1-a))
	p[i+2] = uint8(float64(col.B)*a + float64(p[i+2])*(1-a))
	p[i+3] = 255
}

func (c *Canvas) BlendPixel(x, y int, col color.NRGBA) {
	ss := c.SS
	for yy := 0; yy < ss; yy++ {
		for xx := 0; xx < ss; xx++ {
			c.blendInternal(x*ss+xx, y*ss+yy, col)
		}
	}
}

func (c *Canvas) FillRect(x, y, w, h float64, col color.NRGBA) {
	if w < 0 {
		x += w
		w = -w
	}
	if h < 0 {
		y += h
		h = -h
	}
	ss := float64(c.SS)
	x0 := int(math.Floor(x * ss))
	y0 := int(math.Floor(y * ss))
	x1 := int(math.Ceil((x + w) * ss))
	y1 := int(math.Ceil((y + h) * ss))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			c.blendInternal(px, py, col)
		}
	}
}

func (c *Canvas) FillCircle(cx, cy, r float64, col color.NRGBA) {
	ss := float64(c.SS)
	x0 := int(math.Floor((cx - r) * ss))
	x1 := int(math.Ceil((cx + r) * ss))
	y0 := int(math.Floor((cy - r) * ss))
	y1 := int(math.Ceil((cy + r) * ss))
	rr := (r + 0.35) * ss
	rr *= rr
	for py := y0; py <= y1; py++ {
		dy := (float64(py)+0.5)/ss - cy
		for px := x0; px <= x1; px++ {
			dx := (float64(px)+0.5)/ss - cx
			if dx*dx+dy*dy <= rr {
				c.blendInternal(px, py, col)
			}
		}
	}
}

func (c *Canvas) Circle(cx, cy, r, width float64, col color.NRGBA) {
	steps := int(math.Max(20, r*2.5))
	var prev Vec2
	for i := 0; i <= steps; i++ {
		a := float64(i) / float64(steps) * math.Pi * 2
		p := Vec2{cx + math.Cos(a)*r, cy + math.Sin(a)*r}
		if i > 0 {
			c.Line(prev.X, prev.Y, p.X, p.Y, width, col)
		}
		prev = p
	}
}

func (c *Canvas) Line(x0, y0, x1, y1, width float64, col color.NRGBA) {
	dx, dy := x1-x0, y1-y0
	length := math.Hypot(dx, dy)
	steps := int(math.Ceil(length * float64(c.SS) * 0.8))
	if steps < 1 {
		steps = 1
	}
	if width <= 1.1 {
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			x := int(math.Floor((x0 + dx*t) * float64(c.SS)))
			y := int(math.Floor((y0 + dy*t) * float64(c.SS)))
			c.blendInternal(x, y, col)
			if c.SS > 1 {
				c.blendInternal(x+1, y, col)
			}
		}
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.FillCircle(x0+dx*t, y0+dy*t, width*0.5, col)
	}
}

func (c *Canvas) DashedLine(x0, y0, x1, y1, width, dash, gap float64, col color.NRGBA) {
	length := math.Hypot(x1-x0, y1-y0)
	if length < 1e-6 {
		return
	}
	step := dash + gap
	for d := 0.0; d < length; d += step {
		e := math.Min(d+dash, length)
		t0, t1 := d/length, e/length
		c.Line(
			lerp(x0, x1, t0), lerp(y0, y1, t0),
			lerp(x0, x1, t1), lerp(y0, y1, t1),
			width, col,
		)
	}
}

func (c *Canvas) FillPolygon(points []Vec2, col color.NRGBA) {
	if len(points) < 3 {
		return
	}
	ss := float64(c.SS)
	minY, maxY := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}
	y0 := int(math.Floor(minY * ss))
	y1 := int(math.Ceil(maxY * ss))
	var xs []float64
	for py := y0; py <= y1; py++ {
		yc := (float64(py) + 0.5) / ss
		xs = xs[:0]
		for i := range points {
			a := points[i]
			b := points[(i+1)%len(points)]
			if (a.Y <= yc && b.Y > yc) || (b.Y <= yc && a.Y > yc) {
				t := (yc - a.Y) / (b.Y - a.Y)
				xs = append(xs, a.X+t*(b.X-a.X))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			xStart := int(math.Floor(xs[i] * ss))
			xEnd := int(math.Ceil(xs[i+1] * ss))
			for px := xStart; px < xEnd; px++ {
				c.blendInternal(px, py, col)
			}
		}
	}
}

func (c *Canvas) Polygon(points []Vec2, width float64, col color.NRGBA) {
	for i := range points {
		a := points[i]
		b := points[(i+1)%len(points)]
		c.Line(a.X, a.Y, b.X, b.Y, width, col)
	}
}

func (c *Canvas) RoundedRect(x, y, w, h, r float64, col color.NRGBA) {
	r = math.Min(r, math.Min(w, h)*0.5)
	c.FillRect(x+r, y, w-2*r, h, col)
	c.FillRect(x, y+r, w, h-2*r, col)
	for _, p := range []Vec2{{x + r, y + r}, {x + w - r, y + r}, {x + r, y + h - r}, {x + w - r, y + h - r}} {
		c.FillCircle(p.X, p.Y, r, col)
	}
}

func (c *Canvas) StrokeRoundedRect(x, y, w, h, r, width float64, col color.NRGBA) {
	r = math.Min(r, math.Min(w, h)*0.5)
	c.Line(x+r, y, x+w-r, y, width, col)
	c.Line(x+w, y+r, x+w, y+h-r, width, col)
	c.Line(x+w-r, y+h, x+r, y+h, width, col)
	c.Line(x, y+h-r, x, y+r, width, col)
	for _, p := range []struct{ x, y, a0 float64 }{
		{x + r, y + r, math.Pi}, {x + w - r, y + r, -math.Pi / 2},
		{x + w - r, y + h - r, 0}, {x + r, y + h - r, math.Pi / 2},
	} {
		c.Arc(p.x, p.y, r, p.a0, p.a0+math.Pi/2, width, col)
	}
}

func (c *Canvas) Arc(cx, cy, r, a0, a1, width float64, col color.NRGBA) {
	steps := int(math.Max(8, math.Abs(a1-a0)*r*1.5))
	var prev Vec2
	for i := 0; i <= steps; i++ {
		a := lerp(a0, a1, float64(i)/float64(steps))
		p := Vec2{cx + math.Cos(a)*r, cy + math.Sin(a)*r}
		if i > 0 {
			c.Line(prev.X, prev.Y, p.X, p.Y, width, col)
		}
		prev = p
	}
}

func (c *Canvas) Text(x, y float64, text string, scale int, col color.NRGBA) {
	if scale < 1 {
		scale = 1
	}
	cursor := x
	for _, r := range strings.ToUpper(text) {
		rows, ok := glyphs[r]
		if !ok {
			if r == ' ' {
				cursor += float64(6 * scale)
				continue
			}
			rows = glyphs['?']
		}
		for gy, row := range rows {
			for gx := 0; gx < 5; gx++ {
				if row&(1<<(4-gx)) == 0 {
					continue
				}
				c.FillRect(
					cursor+float64(gx*scale), y+float64(gy*scale),
					float64(scale), float64(scale), col,
				)
			}
		}
		cursor += float64(6 * scale)
	}
}

func (c *Canvas) TextRight(x, y float64, text string, scale int, col color.NRGBA) {
	c.Text(x-float64(TextWidth(text, scale)), y, text, scale, col)
}

func TextWidth(text string, scale int) int {
	return len([]rune(text)) * 6 * scale
}

func TextHeight(scale int) int { return 7 * scale }

func (c *Canvas) PNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.WritePNG(f)
}

func (c *Canvas) WritePNG(w interface{ Write([]byte) (int, error) }) error {
	return c.WritePNGRegion(w, 0, 0, c.W, c.H)
}

func (c *Canvas) WritePNGRegion(w interface{ Write([]byte) (int, error) }, x0, y0, width, height int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid PNG region %dx%d", width, height)
	}
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	ss := c.SS
	denom := float64(ss * ss)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var r, g, b float64
			for yy := 0; yy < ss; yy++ {
				for xx := 0; xx < ss; xx++ {
					i := ((y+y0)*ss+yy)*c.img.Stride + ((x+x0)*ss+xx)*4
					r += float64(c.img.Pix[i])
					g += float64(c.img.Pix[i+1])
					b += float64(c.img.Pix[i+2])
				}
			}
			i := y*out.Stride + x*4
			out.Pix[i] = uint8(r / denom)
			out.Pix[i+1] = uint8(g / denom)
			out.Pix[i+2] = uint8(b / denom)
			out.Pix[i+3] = 255
		}
	}
	return png.Encode(w, out)
}

func (c *Canvas) String() string {
	return fmt.Sprintf("canvas %dx%d @%dx", c.W, c.H, c.SS)
}
