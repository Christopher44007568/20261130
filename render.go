package main

import (
	"image"
	"image/png"
	"io"
	"math"
	"sort"
)

// Camera is a simple look-at pinhole camera.
type Camera struct {
	Eye, Target, Up Vec3
	FovY            float64 // degrees
}

// hit is one surface crossing along a ray, already shaded.
type hit struct {
	t     float64
	col   Color
	alpha float64
}

var (
	lightDir = V(-0.45, 0.75, 0.55).Norm()
	fogColor = RGB(0.96, 0.97, 1.0)
)

// trace collects every primitive crossing along the ray, sorts them by
// depth and composites front-to-back. Transparent atoms therefore always
// blend in correct depth order regardless of scene construction order.
func trace(s *Scene, ro, rd Vec3, fogNear, fogFar float64) (Color, float64) {
	hits := make([]hit, 0, 16)
	for _, sp := range s.Spheres {
		if t, n, ok := raySphere(ro, rd, sp); ok {
			hits = append(hits, hit{t, shade(sp.Col, n, rd), sp.Alpha})
		}
	}
	for _, cy := range s.Cylinders {
		if t, n, ok := rayCylinder(ro, rd, cy); ok {
			hits = append(hits, hit{t, shade(cy.Col, n, rd), cy.Alpha})
		}
	}
	if len(hits) == 0 {
		return background(rd), math.Inf(1)
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].t < hits[j].t })
	depth := hits[0].t
	acc := Color{}
	for _, h := range hits {
		fog := clamp01((h.t - fogNear) / (fogFar - fogNear))
		c := h.col.Lerp(fogColor, fog*0.85)
		c.A = h.alpha
		acc = acc.Over(c)
		if acc.A > 0.995 {
			acc.A = 1
			break
		}
	}
	if acc.A < 1 {
		acc = acc.Over(background(rd))
	}
	return acc, depth
}

// shade applies Blinn-Phong lighting with a warm key light and cool fill.
func shade(base Color, n, rd Vec3) Color {
	diff := math.Max(0, n.Dot(lightDir))
	half := lightDir.Sub(rd).Norm()
	spec := math.Pow(math.Max(0, n.Dot(half)), 42) * 0.45
	fill := 0.18 * math.Max(0, n.Dot(V(0.6, -0.3, -0.6).Norm()))
	amb := 0.32
	l := amb + 0.62*diff + fill
	return Color{
		clamp01(base.R*l + spec),
		clamp01(base.G*l + spec),
		clamp01(base.B*l + spec),
		1,
	}
}

func background(rd Vec3) Color {
	t := clamp01(rd.Y*0.5 + 0.5)
	return RGB(0.90, 0.93, 1.0).Lerp(RGB(0.98, 0.98, 0.96), t)
}

func raySphere(ro, rd Vec3, sp Sphere) (float64, Vec3, bool) {
	oc := ro.Sub(sp.C)
	b := oc.Dot(rd)
	c := oc.Dot(oc) - sp.R*sp.R
	disc := b*b - c
	if disc < 0 {
		return 0, Vec3{}, false
	}
	sq := math.Sqrt(disc)
	t := -b - sq
	if t < 1e-4 {
		t = -b + sq
	}
	if t < 1e-4 {
		return 0, Vec3{}, false
	}
	p := ro.Add(rd.Scale(t))
	return t, p.Sub(sp.C).Norm(), true
}

// rayCylinder intersects a finite capped cylinder.
func rayCylinder(ro, rd Vec3, cy Cylinder) (float64, Vec3, bool) {
	axis := cy.B.Sub(cy.A)
	h := axis.Len()
	if h < 1e-9 {
		return 0, Vec3{}, false
	}
	ca := axis.Scale(1 / h)
	oc := ro.Sub(cy.A)
	card := ca.Dot(rd)
	caoc := ca.Dot(oc)
	a := 1 - card*card
	b := oc.Dot(rd) - caoc*card
	c := oc.Dot(oc) - caoc*caoc - cy.R*cy.R
	bestT := math.Inf(1)
	bestN := Vec3{}
	if math.Abs(a) > 1e-9 {
		disc := b*b - a*c
		if disc >= 0 {
			sq := math.Sqrt(disc)
			for _, t := range [2]float64{(-b - sq) / a, (-b + sq) / a} {
				if t < 1e-4 {
					continue
				}
				y := caoc + t*card
				if y >= 0 && y <= h && t < bestT {
					p := ro.Add(rd.Scale(t))
					bestT = t
					bestN = p.Sub(cy.A.Add(ca.Scale(y))).Norm()
				}
			}
		}
	}
	// Caps.
	if math.Abs(card) > 1e-9 {
		for _, cap := range [2]struct {
			p Vec3
			s float64
		}{{cy.A, -1}, {cy.B, 1}} {
			t := ca.Dot(cap.p.Sub(ro)) / card
			if t < 1e-4 || t >= bestT {
				continue
			}
			p := ro.Add(rd.Scale(t))
			if p.Dist(cap.p) <= cy.R {
				bestT = t
				bestN = ca.Scale(cap.s)
			}
		}
	}
	if math.IsInf(bestT, 1) {
		return 0, Vec3{}, false
	}
	return bestT, bestN, true
}

// Render draws the scene with 2x2 supersampling and returns the image plus
// the per-pixel depth map (first-hit distance, +Inf for background).
func Render(s *Scene, cam Camera, w, h int, fogNear, fogFar float64) (*image.NRGBA, []float64) {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	depth := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var acc Color
			var d float64
			for _, sub := range [4][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}} {
				ro, rd := cam.rayF(float64(x)+sub[0], float64(y)+sub[1], w, h)
				c, dd := trace(s, ro, rd, fogNear, fogFar)
				acc.R += c.R
				acc.G += c.G
				acc.B += c.B
				acc.A += c.A
				if dd < d || d == 0 {
					d = dd
				}
			}
			depth[y*w+x] = d
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(clamp01(acc.R/4) * 255)
			img.Pix[i+1] = uint8(clamp01(acc.G/4) * 255)
			img.Pix[i+2] = uint8(clamp01(acc.B/4) * 255)
			img.Pix[i+3] = 255
		}
	}
	return img, depth
}

// rayF is the floating-pixel variant of ray used for supersampling.
func (c Camera) rayF(fx, fy float64, w, h int) (origin, dir Vec3) {
	fwd := c.Target.Sub(c.Eye).Norm()
	right := fwd.Cross(c.Up).Norm()
	up := right.Cross(fwd).Norm()
	fov := c.FovY * math.Pi / 180
	nx := fx/float64(w)*2 - 1
	ny := 1 - fy/float64(h)*2
	halfH := math.Tan(fov / 2)
	halfW := halfH * float64(w) / float64(h)
	dir = fwd.Add(right.Scale(nx * halfW)).Add(up.Scale(ny * halfH)).Norm()
	return c.Eye, dir
}

// ApplyOcclusionHints darkens pixels at strong depth discontinuities so
// overlapping sticks and balls separated in depth stay visually distinct.
func ApplyOcclusionHints(img *image.NRGBA, depth []float64, fogFar float64) {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	orig := make([]uint8, len(img.Pix))
	copy(orig, img.Pix)
	at := func(x, y int) float64 { return depth[y*w+x] }
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			d := at(x, y)
			if math.IsInf(d, 1) {
				continue
			}
			// Relative depth gap against the 4-neighbourhood.
			gap := 0.0
			for _, nb := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nd := at(x+nb[0], y+nb[1])
				if math.IsInf(nd, 1) {
					nd = fogFar * 1.5
				}
				if g := (nd - d) / d; g > gap {
					gap = g
				}
			}
			if gap < 0.06 {
				continue
			}
			k := 1 - 0.45*clamp01(gap/0.5)
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(float64(orig[i+0]) * k)
			img.Pix[i+1] = uint8(float64(orig[i+1]) * k)
			img.Pix[i+2] = uint8(float64(orig[i+2]) * k)
		}
	}
}

// WritePNG encodes the image to w.
func WritePNG(w io.Writer, img *image.NRGBA) error {
	return png.Encode(w, img)
}
