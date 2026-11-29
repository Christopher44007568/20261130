package main

import (
	"image"
	"image/color"
	"math"
)

// Canvas maps world coordinates (meters) to pixels, y up.
type Canvas struct {
	Img   *image.RGBA
	Scale float64
	Org   Vec2 // world coords of lower-left pixel corner
	W, H  int
}

func NewCanvas(wWorld, hWorld, scale float64, margin float64) *Canvas {
	w := int((wWorld + 2*margin) * scale)
	h := int((hWorld + 2*margin) * scale)
	return &Canvas{
		Img:   image.NewRGBA(image.Rect(0, 0, w, h)),
		Scale: scale,
		Org:   Vec2{-margin, -margin},
		W:     w,
		H:     h,
	}
}

func (c *Canvas) px(p Vec2) (int, int) {
	x := int((p.X - c.Org.X) * c.Scale)
	y := c.H - 1 - int((p.Y-c.Org.Y)*c.Scale)
	return x, y
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x >= 0 && x < c.W && y >= 0 && y < c.H {
		c.Img.SetRGBA(x, y, col)
	}
}

func (c *Canvas) Fill(col color.RGBA) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			c.Img.SetRGBA(x, y, col)
		}
	}
}

func (c *Canvas) Disc(p Vec2, r float64, col color.RGBA) {
	cx, cy := c.px(p)
	rp := int(r*c.Scale) + 1
	for dy := -rp; dy <= rp; dy++ {
		for dx := -rp; dx <= rp; dx++ {
			if dx*dx+dy*dy <= rp*rp {
				c.Set(cx+dx, cy+dy, col)
			}
		}
	}
}

// Line draws a thick line of world-width w.
func (c *Canvas) Line(a, b Vec2, w float64, col color.RGBA) {
	d := b.Sub(a)
	n := int(d.Len()*c.Scale*2) + 1
	for i := 0; i <= n; i++ {
		p := a.Add(d.Scale(float64(i) / float64(n)))
		c.Disc(p, w/2, col)
	}
}

// Poly fills a convex-ish polygon by scanline.
func (c *Canvas) Poly(pts []Vec2, col color.RGBA) {
	minY, maxY := pts[0].Y, pts[0].Y
	for _, p := range pts[1:] {
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}
	step := 1 / c.Scale
	for y := minY; y <= maxY; y += step {
		var xs []float64
		for i := range pts {
			a, b := pts[i], pts[(i+1)%len(pts)]
			if (a.Y <= y && b.Y > y) || (b.Y <= y && a.Y > y) {
				t := (y - a.Y) / (b.Y - a.Y)
				xs = append(xs, a.X+t*(b.X-a.X))
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			x0, x1 := xs[i], xs[i+1]
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			for x := x0; x <= x1; x += step {
				px, py := c.px(Vec2{x, y})
				c.Set(px, py, col)
			}
		}
	}
}

// brightness samples the rendered image brightness at a world point.
func (c *Canvas) brightness(p Vec2) float64 {
	x, y := c.px(p)
	if x < 0 || x >= c.W || y < 0 || y >= c.H {
		return 0
	}
	r, g, b, _ := c.Img.At(x, y).RGBA()
	return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 65535
}

// Rail draws a handrail that stays legible in dark corners: each segment
// samples the background and picks a core/outline pair with contrast.
func (c *Canvas) Rail(pts []Vec2) {
	for i := 0; i+1 < len(pts); i++ {
		mid := pts[i].Add(pts[i+1]).Scale(0.5)
		avg := (c.brightness(pts[i]) + c.brightness(mid) + c.brightness(pts[i+1])) / 3
		core := color.RGBA{245, 245, 240, 255}
		outline := color.RGBA{15, 15, 20, 255}
		if avg > 0.5 {
			core, outline = outline, core
		}
		c.Line(pts[i], pts[i+1], 0.055, outline)
		c.Line(pts[i], pts[i+1], 0.022, core)
	}
}

// tone maps luminance to [0,1] over the given decades below lmax, so
// dark-band structure stays visible instead of crushing to black.
func tone(lum, lmax, decades float64) float64 {
	if lum <= 0 || lmax <= 0 {
		return 0
	}
	k := math.Pow(10, decades) - 1
	t := math.Log10(1+k*lum/lmax) / decades
	return math.Max(0, math.Min(1, t))
}

// gray maps luminance to a display gray.
func gray(lum, lmax float64) color.RGBA {
	return grayD(lum, lmax, 2)
}

// grayD maps luminance to gray with an explicit decade range.
func grayD(lum, lmax, decades float64) color.RGBA {
	v := uint8(math.Pow(tone(lum, lmax, decades), 0.8) * 255)
	return color.RGBA{v, v, v, 255}
}

// heat maps t in [0,1] to a blue-cyan-green-yellow-red ramp.
func heat(t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	stops := [][3]float64{
		{20, 24, 82}, {40, 90, 190}, {30, 170, 200},
		{60, 190, 90}, {235, 220, 60}, {230, 90, 30}, {160, 20, 20},
	}
	pos := t * float64(len(stops)-1)
	i := int(pos)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	f := pos - float64(i)
	mix := func(k int) uint8 {
		return uint8(stops[i][k]*(1-f) + stops[i+1][k]*f)
	}
	return color.RGBA{mix(0), mix(1), mix(2), 255}
}
