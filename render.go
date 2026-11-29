package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// View is a scaled, optionally cropped rendering surface over the DEM grid.
type View struct {
	Img        *image.RGBA
	MinX, MinY int // grid coords of the top-left pixel
	Scale      int // pixels per grid cell
	W, H       int // grid cells covered
}

func NewView(dem *DEM, minX, minY, w, h, scale int) *View {
	v := &View{MinX: minX, MinY: minY, W: w, H: h, Scale: scale}
	v.Img = image.NewRGBA(image.Rect(0, 0, w*scale, h*scale))
	v.paintTerrain(dem)
	return v
}

func (v *View) set(px, py int, c color.RGBA) {
	if px >= 0 && py >= 0 && px < v.Img.Bounds().Dx() && py < v.Img.Bounds().Dy() {
		v.Img.SetRGBA(px, py, c)
	}
}

// toPx converts grid cell coords to the pixel center in this view.
func (v *View) toPx(x, y int) (int, int) {
	return (x-v.MinX)*v.Scale + v.Scale/2, (y-v.MinY)*v.Scale + v.Scale/2
}

// paintTerrain renders a hypsometric ramp with analytic hillshading.
func (v *View) paintTerrain(dem *DEM) {
	min, max := math.Inf(1), math.Inf(-1)
	for _, e := range dem.Elev {
		if e < min {
			min = e
		}
		if e > max {
			max = e
		}
	}
	ramp := []color.RGBA{
		{86, 130, 82, 255},   // valley green
		{140, 168, 104, 255}, // plain
		{178, 174, 128, 255}, // foothill tan
		{150, 138, 120, 255}, // rock
		{235, 235, 240, 255}, // ridge crest
	}
	lx, ly, lz := -0.6, -0.7, 0.9 // light direction
	for gy := 0; gy < v.H; gy++ {
		for gx := 0; gx < v.W; gx++ {
			x, y := v.MinX+gx, v.MinY+gy
			t := (dem.At(x, y) - min) / (max - min)
			c := sampleRamp(ramp, t)
			// Hillshade from central differences.
			xm, xp := dem.At(clamp(x-1, 0, dem.W-1), y), dem.At(clamp(x+1, 0, dem.W-1), y)
			ym, yp := dem.At(x, clamp(y-1, 0, dem.H-1)), dem.At(x, clamp(y+1, 0, dem.H-1))
			dzx, dzy := (xp-xm)/2*2.5, (yp-ym)/2*2.5
			nl := math.Sqrt(dzx*dzx + dzy*dzy + 1)
			shade := (-dzx*lx - dzy*ly + lz) / (nl * math.Sqrt(lx*lx+ly*ly+lz*lz))
			if shade < 0 {
				shade = 0
			}
			f := 0.45 + 0.55*shade
			shaded := color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), 255}
			v.fillCell(gx, gy, shaded)
		}
	}
}

func sampleRamp(ramp []color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return ramp[0]
	}
	if t >= 1 {
		return ramp[len(ramp)-1]
	}
	pos := t * float64(len(ramp)-1)
	i := int(pos)
	f := pos - float64(i)
	a, b := ramp[i], ramp[i+1]
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*(1-f) + float64(y)*f) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

func (v *View) fillCell(gx, gy int, c color.RGBA) {
	for dy := 0; dy < v.Scale; dy++ {
		for dx := 0; dx < v.Scale; dx++ {
			v.set(gx*v.Scale+dx, gy*v.Scale+dy, c)
		}
	}
}

// line draws a Bresenham line between two grid cells with a round brush of
// the given radius in pixels.
func (v *View) line(a, b [2]int, radius float64, c color.RGBA) {
	x0, y0 := v.toPx(a[0], a[1])
	x1, y1 := v.toPx(b[0], b[1])
	v.linePx(x0, y0, x1, y1, radius, c)
}

// linePx is the pixel-space worker behind line.
func (v *View) linePx(x0, y0, x1, y1 int, radius float64, c color.RGBA) {
	dx, dy := abs(x1-x0), abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	r := int(math.Ceil(radius))
	for {
		for oy := -r; oy <= r; oy++ {
			for ox := -r; ox <= r; ox++ {
				if float64(ox*ox+oy*oy) <= radius*radius {
					v.set(x0+ox, y0+oy, c)
				}
			}
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

// arrow draws a flow-direction arrow from cell a to cell b. Because arrows
// follow channel vertices, a correctly digitized reach never crosses a ridge.
func (v *View) arrow(a, b [2]int, width float64, c color.RGBA) {
	v.line(a, b, width/2, c)
	x1, y1 := v.toPx(b[0], b[1])
	x0, y0 := v.toPx(a[0], a[1])
	ang := math.Atan2(float64(y1-y0), float64(x1-x0))
	head := float64(v.Scale) * 1.6
	if head < 7 {
		head = 7
	}
	for _, da := range []float64{2.6, -2.6} {
		hx := x1 + int(head*math.Cos(ang+da))
		hy := y1 + int(head*math.Sin(ang+da))
		v.linePx(x1, y1, hx, hy, width/2, c)
	}
}

// circle marks a grid cell with a filled disc.
func (v *View) circle(cell [2]int, radius float64, c color.RGBA) {
	px, py := v.toPx(cell[0], cell[1])
	r := int(math.Ceil(radius))
	for oy := -r; oy <= r; oy++ {
		for ox := -r; ox <= r; ox++ {
			if float64(ox*ox+oy*oy) <= radius*radius {
				v.set(px+ox, py+oy, c)
			}
		}
	}
}

func (v *View) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, v.Img)
}
