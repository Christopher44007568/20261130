package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
)

// rgba is a straight-alpha colour with channels in [0,1].
type rgba struct{ r, g, b, a float64 }

func hex(v uint32, a float64) rgba {
	return rgba{
		float64((v>>16)&0xFF) / 255,
		float64((v>>8)&0xFF) / 255,
		float64(v&0xFF) / 255,
		a,
	}
}

// canvas is a supersampled RGBA raster.
type canvas struct {
	w, h int
	pix  []uint8 // RGBA, 4 bytes per pixel
}

func newCanvas(w, h int, bg rgba) *canvas {
	c := &canvas{w: w, h: h, pix: make([]uint8, w*h*4)}
	for i := 0; i < w*h; i++ {
		c.pix[i*4] = uint8(bg.r*255 + 0.5)
		c.pix[i*4+1] = uint8(bg.g*255 + 0.5)
		c.pix[i*4+2] = uint8(bg.b*255 + 0.5)
		c.pix[i*4+3] = 255
	}
	return c
}

// blend performs source-over compositing of col at the given coverage.
func (c *canvas) blend(x, y int, col rgba, coverage float64) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h || coverage <= 0 {
		return
	}
	a := col.a * clamp(coverage, 0, 1)
	if a <= 0 {
		return
	}
	i := (y*c.w + x) * 4
	inv := 1 - a
	c.pix[i] = uint8((col.r*a+float64(c.pix[i])/255*inv)*255 + 0.5)
	c.pix[i+1] = uint8((col.g*a+float64(c.pix[i+1])/255*inv)*255 + 0.5)
	c.pix[i+2] = uint8((col.b*a+float64(c.pix[i+2])/255*inv)*255 + 0.5)
}

// fillRegions assigns every pixel to exactly one region using a scanline
// fill with half-open intervals, then blends each pixel's single colour
// once. Adjacent regions therefore never alpha-blend into each other
// (no colour bleeding) and shared edges show no background seams.
func (c *canvas) fillRegions(regions []Region, colors []rgba, cam camera, alpha float64) {
	idMap := make([]int, c.w*c.h)
	for i := range idMap {
		idMap[i] = -1
	}
	for id, r := range regions {
		rasterizeRegion(r.Poly, cam, id, idMap, c.w, c.h)
	}
	for i, id := range idMap {
		if id < 0 {
			continue
		}
		col := colors[id%len(colors)]
		x, y := i%c.w, i/c.w
		c.blend(x, y, rgba{col.r, col.g, col.b, 1}, alpha)
	}
}

// rasterizeRegion writes id into idMap for every pixel inside poly.
func rasterizeRegion(poly Polygon, cam camera, id int, idMap []int, w, h int) {
	n := len(poly)
	if n < 3 {
		return
	}
	sp := make([]Point, n)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for i, p := range poly {
		sp[i] = cam.toScreen(p)
		minY = math.Min(minY, sp[i].Y)
		maxY = math.Max(maxY, sp[i].Y)
	}
	y0 := int(math.Max(0, math.Floor(minY)))
	y1 := int(math.Min(float64(h-1), math.Ceil(maxY)))
	xs := make([]float64, 0, 16)
	for y := y0; y <= y1; y++ {
		yc := float64(y) + 0.5
		xs = xs[:0]
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			yi, yj := sp[i].Y, sp[j].Y
			if (yi <= yc && yc < yj) || (yj <= yc && yc < yi) {
				xs = append(xs, sp[i].X+(yc-yi)*(sp[j].X-sp[i].X)/(yj-yi))
			}
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			xa := int(math.Ceil(xs[k] - 0.5))
			xb := int(math.Ceil(xs[k+1] - 0.5))
			if xa < 0 {
				xa = 0
			}
			if xb > w {
				xb = w
			}
			for x := xa; x < xb; x++ {
				idMap[y*w+x] = id
			}
		}
	}
}

// fillPolygon blends a single polygon at full coverage (used for lakes).
func (c *canvas) fillPolygon(poly Polygon, cam camera, col rgba) {
	idMap := make([]int, c.w*c.h)
	rasterizeRegion(poly, cam, 1, idMap, c.w, c.h)
	for i, id := range idMap {
		if id == 1 {
			c.blend(i%c.w, i/c.w, col, 1)
		}
	}
}

// distSeg returns the distance from p to segment ab.
func distSeg(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = clamp(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2, 0, 1)
	}
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

// strokeLine draws an anti-aliased polyline of the given pixel width.
func (c *canvas) strokeLine(pts []Point, cam camera, width float64, col rgba) {
	half := width / 2
	for i := 0; i+1 < len(pts); i++ {
		a, b := cam.toScreen(pts[i]), cam.toScreen(pts[i+1])
		lo := Point{math.Min(a.X, b.X) - half - 1, math.Min(a.Y, b.Y) - half - 1}
		hi := Point{math.Max(a.X, b.X) + half + 1, math.Max(a.Y, b.Y) + half + 1}
		for y := int(math.Max(0, math.Floor(lo.Y))); y <= int(math.Min(float64(c.h-1), math.Ceil(hi.Y))); y++ {
			for x := int(math.Max(0, math.Floor(lo.X))); x <= int(math.Min(float64(c.w-1), math.Ceil(hi.X))); x++ {
				d := distSeg(Point{float64(x) + 0.5, float64(y) + 0.5}, a, b)
				c.blend(x, y, col, half+0.5-d)
			}
		}
	}
}

// glowLine draws a soft halo around a polyline: alpha falls off smoothly
// from the centre to radius. Used under boundary cores so borders stay
// visible on top of busy basemap layers.
func (c *canvas) glowLine(pts []Point, cam camera, radius float64, col rgba) {
	for i := 0; i+1 < len(pts); i++ {
		a, b := cam.toScreen(pts[i]), cam.toScreen(pts[i+1])
		lo := Point{math.Min(a.X, b.X) - radius - 1, math.Min(a.Y, b.Y) - radius - 1}
		hi := Point{math.Max(a.X, b.X) + radius + 1, math.Max(a.Y, b.Y) + radius + 1}
		for y := int(math.Max(0, math.Floor(lo.Y))); y <= int(math.Min(float64(c.h-1), math.Ceil(hi.Y))); y++ {
			for x := int(math.Max(0, math.Floor(lo.X))); x <= int(math.Min(float64(c.w-1), math.Ceil(hi.X))); x++ {
				d := distSeg(Point{float64(x) + 0.5, float64(y) + 0.5}, a, b)
				t := clamp(1-d/radius, 0, 1)
				c.blend(x, y, col, t*t*col.a)
			}
		}
	}
}

// closed converts a polygon to a closed polyline for stroking.
func closed(poly Polygon) Polyline {
	out := make(Polyline, len(poly)+1)
	copy(out, poly)
	out[len(poly)] = poly[0]
	return out
}

// downsample averages factor×factor blocks into the final image.
func (c *canvas) downsample(factor int) *image.NRGBA {
	w, h := c.w/factor, c.h/factor
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b uint32
			for dy := 0; dy < factor; dy++ {
				for dx := 0; dx < factor; dx++ {
					i := ((y*factor+dy)*c.w + x*factor + dx) * 4
					r += uint32(c.pix[i])
					g += uint32(c.pix[i+1])
					b += uint32(c.pix[i+2])
				}
			}
			n := uint32(factor * factor)
			o := img.PixOffset(x, y)
			img.Pix[o] = uint8(r / n)
			img.Pix[o+1] = uint8(g / n)
			img.Pix[o+2] = uint8(b / n)
			img.Pix[o+3] = 255
		}
	}
	return img
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	return enc.Encode(f, img)
}

var _ = color.NRGBA{} // keep image/color imported for future palette work
