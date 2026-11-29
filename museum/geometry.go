package museum

import "math"

// FillPoly 用扫描线算法填充任意简单多边形（按 source-over 合成）。
func (im *Image) FillPoly(pts []Point, c RGBA) {
	if len(pts) < 3 {
		return
	}
	minY := math.Floor(pts[0].Y)
	maxY := math.Ceil(pts[0].Y)
	for _, p := range pts[1:] {
		minY = math.Min(minY, math.Floor(p.Y))
		maxY = math.Max(maxY, math.Ceil(p.Y))
	}
	for y := int(minY); y < int(maxY); y++ {
		yc := float64(y) + 0.5
		var xs []float64
		n := len(pts)
		for i := 0; i < n; i++ {
			a := pts[i]
			b := pts[(i+1)%n]
			if (a.Y <= yc && b.Y > yc) || (b.Y <= yc && a.Y > yc) {
				t := (yc - a.Y) / (b.Y - a.Y)
				xs = append(xs, a.X+t*(b.X-a.X))
			}
		}
		// 两两配对得到内部区间。
		for i := 0; i+1 < len(xs); i += 2 {
			l := int(math.Ceil(math.Min(xs[i], xs[i+1])))
			r := int(math.Floor(math.Max(xs[i], xs[i+1])))
			for x := l; x <= r; x++ {
				im.Put(x, y, c)
			}
		}
	}
}

// FillEllipse 填充中心在 (cx,cy)、半轴 rx/ry 的椭圆。
func (im *Image) FillEllipse(cx, cy, rx, ry float64, c RGBA) {
	x0 := maxInt(0, int(math.Floor(cx-rx)))
	x1 := minInt(im.W-1, int(math.Ceil(cx+rx)))
	y0 := maxInt(0, int(math.Floor(cy-ry)))
	y1 := minInt(im.H-1, int(math.Ceil(cy+ry)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			if dx*dx+dy*dy <= 1 {
				im.Put(x, y, c)
			}
		}
	}
}

// Line 用整数 Bresenham 画粗细为 width 的线（圆头近似）。
func (im *Image) Line(x0, y0, x1, y1 float64, width int, c RGBA) {
	dx := x1 - x0
	dy := y1 - y0
	steps := int(math.Max(math.Abs(dx), math.Abs(dy))) + 1
	r := float64(width) / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		px := x0 + dx*t
		py := y0 + dy*t
		im.FillEllipse(px, py, r, r, c)
	}
}

// Rect 是轴对齐矩形的浮点描述，便于图元拼装。
type Rect struct {
	X, Y, W, H float64
}

// Poly 把矩形转为多边形点集。
func (r Rect) Poly() []Point {
	return []Point{
		{r.X, r.Y},
		{r.X + r.W, r.Y},
		{r.X + r.W, r.Y + r.H},
		{r.X, r.Y + r.H},
	}
}

// FillR 填充浮点矩形。
func (im *Image) FillR(r Rect, c RGBA) {
	im.FillPoly(r.Poly(), c)
}
