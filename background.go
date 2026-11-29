package main

import "math"

type vec3 struct{ x, y, z float64 }

func vadd(a, b vec3) vec3 { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func vsub(a, b vec3) vec3 { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func vscale(a vec3, s float64) vec3 {
	return vec3{a.x * s, a.y * s, a.z * s}
}
func vdot(a, b vec3) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }
func vnorm(a vec3) vec3 {
	l := math.Sqrt(vdot(a, a))
	return vec3{a.x / l, a.y / l, a.z / l}
}

var spheres = []struct {
	c    vec3
	r    float64
	col  [3]float64
	spec float64
}{
	{vec3{-1.4, 0.2, -3.2}, 1.1, [3]float64{0.85, 0.30, 0.25}, 48},
	{vec3{1.6, -0.3, -4.2}, 0.8, [3]float64{0.25, 0.45, 0.85}, 64},
	{vec3{0.3, -0.75, -2.2}, 0.35, [3]float64{0.95, 0.80, 0.35}, 96},
}

var lightDir = vnorm(vec3{-0.5, 0.9, 0.4})

// shade computes color for a ray; ro is origin, rd normalized direction.
func shade(ro, rd vec3) (r, g, b float64) {
	bestT := math.Inf(1)
	hitCol := [3]float64{}
	var n vec3
	spec := 0.0
	hit := false

	// floor plane y = -1 with checker
	if rd.y < -1e-6 {
		t := (-1 - ro.y) / rd.y
		if t > 0 && t < bestT {
			p := vadd(ro, vscale(rd, t))
			ck := (int(math.Floor(p.x)) + int(math.Floor(p.z))) & 1
			c := 0.55
			if ck == 0 {
				c = 0.25
			}
			bestT, hit = t, true
			hitCol = [3]float64{c, c, c * 1.05}
			n = vec3{0, 1, 0}
			spec = 8
		}
	}
	for _, s := range spheres {
		oc := vsub(ro, s.c)
		bq := vdot(oc, rd)
		cq := vdot(oc, oc) - s.r*s.r
		disc := bq*bq - cq
		if disc <= 0 {
			continue
		}
		t := -bq - math.Sqrt(disc)
		if t > 1e-4 && t < bestT {
			bestT, hit = t, true
			p := vadd(ro, vscale(rd, t))
			n = vnorm(vsub(p, s.c))
			hitCol = s.col
			spec = s.spec
		}
	}
	if !hit {
		// sky gradient
		t := clamp01(rd.y*0.5 + 0.5)
		return 0.35 + 0.35*t, 0.5 + 0.3*t, 0.85 - 0.1*(1-t)
	}
	p := vadd(ro, vscale(rd, bestT))
	diff := math.Max(0, vdot(n, lightDir))
	// cheap shadow test toward the light
	shadow := 1.0
	sro := vadd(p, vscale(n, 1e-3))
	for _, s := range spheres {
		oc := vsub(sro, s.c)
		bq := vdot(oc, lightDir)
		cq := vdot(oc, oc) - s.r*s.r
		if bq*bq-cq > 0 && -bq > 0 {
			shadow = 0.35
			break
		}
	}
	hv := vnorm(vsub(lightDir, rd))
	sp := math.Pow(math.Max(0, vdot(n, hv)), spec) * 0.6 * shadow
	amb := 0.22
	r = hitCol[0]*(amb+diff*shadow) + sp
	g = hitCol[1]*(amb+diff*shadow) + sp
	b = hitCol[2]*(amb+diff*shadow) + sp
	// distance haze toward sky
	fog := 1 - math.Exp(-bestT*0.05)
	return r*(1-fog) + 0.6*fog, g*(1-fog) + 0.7*fog, b*(1-fog) + 0.85*fog
}

// RenderBackground raytraces a simple 3D scene at the given size.
func RenderBackground(w, h int) *FImage {
	im := NewFImage(w, h)
	cam := vec3{0, 0.3, 0}
	fov := 1.2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u := (float64(x)/float64(w) - 0.5) * 2 * fov * float64(w) / float64(h)
			v := (0.5 - float64(y)/float64(h)) * 2 * fov
			rd := vnorm(vec3{u, v, -2.2})
			r, g, b := shade(cam, rd)
			im.Set(x, y, r, g, b)
		}
	}
	return im
}
