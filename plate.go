package main

import (
	"math"
	"math/rand"
)

// ScreenColor is the green-screen backing color.
var ScreenColor = [3]float64{0.08, 0.62, 0.10}

// shape accumulates subject coverage (alpha) and color.
type shape struct {
	cov  *FImage // coverage 0..1
	col  *FImage // premultiplied-ish: color where covered
	w, h int
}

func newShape(w, h int) *shape {
	return &shape{cov: NewFImage(w, h), col: NewFImage(w, h), w: w, h: h}
}

// blendCover composites a soft coverage stamp with color c onto the shape.
func (s *shape) stamp(x, y int, cover float64, c [3]float64) {
	if x < 0 || y < 0 || x >= s.w || y >= s.h || cover <= 0 {
		return
	}
	i := s.cov.idx(x, y)
	a := s.cov.Pix[i]
	na := a + cover*(1-a)
	if na <= 0 {
		return
	}
	for k := 0; k < 3; k++ {
		s.col.Pix[i+k] = (s.col.Pix[i+k]*a + c[k]*cover*(1-a)) / na
	}
	s.cov.Pix[i] = na
}

// fillEllipse adds a soft-edged filled ellipse.
func (s *shape) fillEllipse(cx, cy, rx, ry float64, c [3]float64) {
	x0 := int(math.Floor(cx - rx - 2))
	x1 := int(math.Ceil(cx + rx + 2))
	y0 := int(math.Floor(cy - ry - 2))
	y1 := int(math.Ceil(cy + ry + 2))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			d := math.Sqrt(dx*dx + dy*dy)
			cover := 1 - smoothstep(0.96, 1.0, d)
			if cover > 0 {
				s.stamp(x, y, cover, c)
			}
		}
	}
}

// drawStrand draws a soft quadratic strand (for hair) with given width and color.
func (s *shape) drawStrand(x0, y0, cx, cy, x1, y1, width float64, c [3]float64) {
	steps := int(math.Hypot(x1-x0, y1-y0)*2) + 8
	rad := width / 2
	for t := 0; t <= steps; t++ {
		u := float64(t) / float64(steps)
		v := 1 - u
		px := v*v*x0 + 2*v*u*cx + u*u*x1
		py := v*v*y0 + 2*v*u*cy + u*u*y1
		// taper: thinner at the tip
		w := rad * (1 - 0.6*u)
		ir := int(math.Ceil(w + 1))
		for dy := -ir; dy <= ir; dy++ {
			for dx := -ir; dx <= ir; dx++ {
				d := math.Hypot(float64(dx), float64(dy))
				cover := 1 - smoothstep(w*0.6, w+0.8, d)
				if cover > 0 {
					s.stamp(int(px)+dx, int(py)+dy, cover, c)
				}
			}
		}
	}
}

// buildSubject creates a person-like subject with fine hair strands.
func buildSubject(w, h int) *shape {
	s := newShape(w, h)
	cx := float64(w) / 2
	skin := [3]float64{0.72, 0.52, 0.40}
	cloth := [3]float64{0.20, 0.25, 0.55}
	hair := [3]float64{0.16, 0.09, 0.04}

	// shoulders / torso
	s.fillEllipse(cx, float64(h)*1.02, float64(w)*0.30, float64(h)*0.34, cloth)
	// neck
	s.fillEllipse(cx, float64(h)*0.62, float64(w)*0.055, float64(h)*0.10, skin)
	// head
	hy := float64(h) * 0.42
	hr := float64(w) * 0.115
	s.fillEllipse(cx, hy, hr, hr*1.18, skin)
	// hair mass on top of head
	s.fillEllipse(cx, hy-hr*0.42, hr*1.12, hr*0.95, hair)

	// fine flyaway hair strands around the head
	rng := rand.New(rand.NewSource(42))
	n := 260
	for i := 0; i < n; i++ {
		ang := -math.Pi + (float64(i)/float64(n))*math.Pi*1.15
		ang += (rng.Float64() - 0.5) * 0.12
		sx := cx + math.Cos(ang)*hr*1.02
		sy := hy - hr*0.35 + math.Sin(ang)*hr*0.95
		length := hr * (0.25 + rng.Float64()*0.55)
		ex := sx + math.Cos(ang)*length + (rng.Float64()-0.5)*hr*0.3
		ey := sy + math.Sin(ang)*length*0.9 + rng.Float64()*hr*0.25
		mx := (sx+ex)/2 + (rng.Float64()-0.5)*hr*0.35
		my := (sy+ey)/2 + (rng.Float64()-0.5)*hr*0.35
		wd := 1.0 + rng.Float64()*1.6
		shade := 0.7 + rng.Float64()*0.6
		c := [3]float64{hair[0] * shade, hair[1] * shade, hair[2] * shade}
		s.drawStrand(sx, sy, mx, my, ex, ey, wd, c)
	}
	return s
}

// GenPlate renders the synthetic green-screen plate: uneven lit backing,
// subject composited on top, simulated green spill at edges, and noise.
func GenPlate(w, h int) *FImage {
	sub := buildSubject(w, h)
	plate := NewFImage(w, h)
	rng := rand.New(rand.NewSource(7))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// uneven green-screen lighting: radial falloff + wave
			fx := float64(x)/float64(w) - 0.5
			fy := float64(y)/float64(h) - 0.5
			lum := 1.0 - 0.35*(fx*fx+fy*fy)*1.6 + 0.05*math.Sin(float64(y)*0.05)
			gr := ScreenColor[0] * lum
			gg := ScreenColor[1] * lum
			gb := ScreenColor[2] * lum
			a := sub.cov.Pix[sub.cov.idx(x, y)]
			ci := sub.col.idx(x, y)
			r := sub.col.Pix[ci]*a + gr*(1-a)
			g := sub.col.Pix[ci+1]*a + gg*(1-a)
			b := sub.col.Pix[ci+2]*a + gb*(1-a)
			// simulated green spill bleeding into the subject near edges
			spill := (1 - a) * 0.9
			if a > 0 && a < 1 {
				r += gr * spill * 0.35
				g += gg * spill * 0.35
				b += gb * spill * 0.35
			}
			// sensor noise
			nz := (rng.Float64() - 0.5) * 0.012
			plate.Set(x, y, clamp01(r+nz), clamp01(g+nz), clamp01(b+nz))
		}
	}
	return plate
}
