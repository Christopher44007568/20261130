package render

import (
	"image"
	"image/png"
	"math"
	"os"
)

type Canvas struct {
	Img    *image.NRGBA
	Width  int
	Height int
}

type Rect struct {
	X, Y, W, H int
}

func (r Rect) Right() int  { return r.X + r.W }
func (r Rect) Bottom() int { return r.Y + r.H }
func (r Rect) Inside(x, y int) bool {
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

func NewCanvas(width, height int, background Color) *Canvas {
	c := &Canvas{
		Img:    image.NewNRGBA(image.Rect(0, 0, width, height)),
		Width:  width,
		Height: height,
	}
	c.FillVerticalGradient(background, mix(background, RGB(22, 46, 67), 0.35))
	return c
}

func (c *Canvas) Fill(col Color) {
	c.FillRect(0, 0, c.Width, c.Height, col)
}

func (c *Canvas) FillVerticalGradient(top, bottom Color) {
	for y := 0; y < c.Height; y++ {
		t := float64(y) / math.Max(1, float64(c.Height-1))
		col := mix(top, bottom, t)
		for x := 0; x < c.Width; x++ {
			c.set(x, y, col)
		}
	}
}

func (c *Canvas) FillRect(x, y, w, h int, col Color) {
	x0, y0 := maxInt(x, 0), maxInt(y, 0)
	x1, y1 := minInt(x+w, c.Width), minInt(y+h, c.Height)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			c.blend(px, py, col)
		}
	}
}

func (c *Canvas) OutlineRect(x, y, w, h, thickness int, col Color) {
	c.FillRect(x, y, w, thickness, col)
	c.FillRect(x, y+h-thickness, w, thickness, col)
	c.FillRect(x, y, thickness, h, col)
	c.FillRect(x+w-thickness, y, thickness, h, col)
}

func (c *Canvas) Line(x0, y0, x1, y1 int, col Color) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		c.blend(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (c *Canvas) DashedLine(x0, y0, x1, y1 int, col Color, dash, gap int) {
	if dash < 1 {
		dash = 1
	}
	if gap < 1 {
		gap = 1
	}
	dx, dy := float64(x1-x0), float64(y1-y0)
	length := math.Hypot(dx, dy)
	if length == 0 {
		c.blend(x0, y0, col)
		return
	}
	ux, uy := dx/length, dy/length
	period := dash + gap
	for d := 0.0; d < length; d += float64(period) {
		start, end := d, math.Min(d+float64(dash), length)
		ax := x0 + int(math.Round(ux*start))
		ay := y0 + int(math.Round(uy*start))
		bx := x0 + int(math.Round(ux*end))
		by := y0 + int(math.Round(uy*end))
		c.Line(ax, ay, bx, by, col)
	}
}

func (c *Canvas) Disc(cx, cy, radius int, col Color) {
	r2 := radius * radius
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= r2 {
				c.blend(cx+x, cy+y, col)
			}
		}
	}
}

func (c *Canvas) Splat(cx, cy float64, radius, alpha float64, col Color) {
	if radius <= 0 || alpha <= 0 {
		return
	}
	r := int(math.Ceil(radius))
	x0, y0 := int(math.Floor(cx))-r, int(math.Floor(cy))-r
	for y := y0; y <= y0+2*r; y++ {
		if y < 0 || y >= c.Height {
			continue
		}
		for x := x0; x <= x0+2*r; x++ {
			if x < 0 || x >= c.Width {
				continue
			}
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d2 := dx*dx + dy*dy
			if d2 > radius*radius {
				continue
			}
			falloff := 1 - d2/(radius*radius)
			c.blend(x, y, col.WithAlpha(alpha*falloff*falloff))
		}
	}
}

func (c *Canvas) TextCentered(cx, y int, text string, scale int, col Color) {
	c.Text(cx-textWidth(text, scale)/2, y, text, scale, col)
}

func (c *Canvas) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Img)
}

func (c *Canvas) set(x, y int, col Color) {
	if x < 0 || y < 0 || x >= c.Width || y >= c.Height {
		return
	}
	i := c.Img.PixOffset(x, y)
	c.Img.Pix[i] = col.R
	c.Img.Pix[i+1] = col.G
	c.Img.Pix[i+2] = col.B
	c.Img.Pix[i+3] = col.A
}

func (c *Canvas) blend(x, y int, src Color) {
	if x < 0 || y < 0 || x >= c.Width || y >= c.Height || src.A == 0 {
		return
	}
	i := c.Img.PixOffset(x, y)
	sa := float64(src.A) / 255
	da := float64(c.Img.Pix[i+3]) / 255
	oa := sa + da*(1-sa)
	if oa <= 0 {
		return
	}
	c.Img.Pix[i] = uint8((float64(src.R)*sa + float64(c.Img.Pix[i])*da*(1-sa)) / oa)
	c.Img.Pix[i+1] = uint8((float64(src.G)*sa + float64(c.Img.Pix[i+1])*da*(1-sa)) / oa)
	c.Img.Pix[i+2] = uint8((float64(src.B)*sa + float64(c.Img.Pix[i+2])*da*(1-sa)) / oa)
	c.Img.Pix[i+3] = uint8(255 * oa)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func absInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
