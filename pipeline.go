package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// alignExposureCalib performs exposure alignment using the matte gray
// calibration sphere visible in every capture. For each sphere pixel
// the surface normal is known analytically, so each pixel yields an
// exact per-head exposure sample: obs = e * gray * (n.l + ambient).
// The per-head estimate is the median over its lit sphere pixels,
// which is robust to any stray specular on the artifact itself.
// Scales are normalized so the reference head keeps scale 1, and the
// stack is rescaled in place.
func alignExposureCalib(stack []*FloatImage, lights []Light, refLight int) []float64 {
	nl := len(stack)
	scales := make([]float64, nl)
	expo := make([]float64, nl)
	for k, f := range stack {
		samples := make([]float64, 0, 256)
		for i := 0; i < f.W*f.H; i++ {
			if !f.Calib[i] {
				continue
			}
			px, py := i%f.W, i/f.W
			wx := (float64(px)+0.5)/float64(f.W)*2*frameHalf - frameHalf
			wy := frameHalf - (float64(py)+0.5)/float64(f.H)*2*frameHalf
			dx, dy := wx-calibCenter.X, wy-calibCenter.Y
			d2 := calibRadius*calibRadius - dx*dx - dy*dy
			if d2 <= 0 {
				continue
			}
			n := V(dx, dy, math.Sqrt(d2)).Scale(1 / calibRadius)
			ndl := n.Dot(lights[k].Dir)
			if ndl < 0.1 {
				continue
			}
			lum := 0.2126*f.Pix[i*3] + 0.7152*f.Pix[i*3+1] + 0.0722*f.Pix[i*3+2]
			samples = append(samples, lum/(calibGray*(ndl+ambientGain)))
		}
		if len(samples) == 0 {
			expo[k] = 1
			continue
		}
		sort.Float64s(samples)
		expo[k] = samples[len(samples)/2]
	}
	for k := range scales {
		scales[k] = 1
		if expo[k] > 1e-9 {
			scales[k] = expo[refLight] / expo[k]
		}
		for j := range stack[k].Pix {
			stack[k].Pix[j] *= scales[k]
		}
	}
	return scales
}

// fuseMedian merges the aligned light stack per pixel by component-wise
// median. Highlights appear in only a few frames, so the median rejects
// them; engravings are diffuse shading present in every frame, so they
// pass through untouched (no spatial smoothing involved).
func fuseMedian(stack []*FloatImage) *FloatImage {
	w, h := stack[0].W, stack[0].H
	out := NewFloatImage(w, h)
	copy(out.Mask, stack[0].Mask)
	n := len(stack)
	buf := make([]float64, n)
	for i := 0; i < w*h; i++ {
		for c := 0; c < 3; c++ {
			for k, f := range stack {
				buf[k] = f.Pix[i*3+c]
			}
			sort.Float64s(buf)
			out.Pix[i*3+c] = buf[n/2]
		}
	}
	return out
}

// residualMap renders the per-pixel highlight residue (observed
// luminance above the Lambertian prediction) as a hot heat map.
func residualMap(residue *FloatImage) *image.RGBA {
	w, h := residue.W, residue.H
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if !residue.Mask[i] {
				out.SetRGBA(x, y, color.RGBA{12, 12, 14, 255})
				continue
			}
			res := clamp(residue.Lum(x, y)*2.2, 0, 1)
			out.SetRGBA(x, y, hotColor(res))
		}
	}
	return out
}

// hotColor maps 0..1 to a black->red->yellow->white ramp.
func hotColor(v float64) color.RGBA {
	r := clamp(v*3, 0, 1)
	g := clamp(v*3-1, 0, 1)
	b := clamp(v*3-2, 0, 1)
	return color.RGBA{uint8(r*255 + 0.5), uint8(g*255 + 0.5), uint8(b*255 + 0.5), 255}
}

// collage2x2 packs four same-size images into a 2x2 grid with a gutter.
func collage2x2(tiles [4]*image.RGBA, gutter int, bg color.RGBA) *image.RGBA {
	w, h := tiles[0].Bounds().Dx(), tiles[0].Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, 2*w+3*gutter, 2*h+3*gutter))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			out.SetRGBA(x, y, bg)
		}
	}
	for i, t := range tiles {
		ox := gutter + (i%2)*(w+gutter)
		oy := gutter + (i/2)*(h+gutter)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.SetRGBA(ox+x, oy+y, t.RGBAAt(x, y))
			}
		}
	}
	return out
}

// silhouetteBBox reports the object bounding box; used to verify the
// outline and dimensions stay stable across the turntable sequence.
func silhouetteBBox(f *FloatImage) (minX, minY, maxX, maxY, area int) {
	minX, minY, maxX, maxY = f.W, f.H, -1, -1
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			if f.Mask[y*f.W+x] {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				area++
			}
		}
	}
	return
}

// bandContrast measures engraving visibility: luminance std-dev inside
// the main frieze band on the object, before/after fusion. Fusion must
// not collapse it (no flattening of carved detail).
func bandContrast(f *FloatImage) float64 {
	y0, y1 := int(float64(f.H)*0.44), int(float64(f.H)*0.62)
	var sum, sq float64
	var n int
	for y := y0; y < y1; y++ {
		for x := 0; x < f.W; x++ {
			if !f.Mask[y*f.W+x] {
				continue
			}
			l := f.Lum(x, y)
			sum += l
			sq += l * l
			n++
		}
	}
	if n == 0 {
		return 0
	}
	mean := sum / float64(n)
	return math.Sqrt(math.Max(0, sq/float64(n)-mean*mean))
}
