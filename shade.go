package main

import "math"

// Light is a movable lamp: Az in screen plane (deg, 0 = from the right,
// 90 = from below), El elevation above the surface plane (deg).
type Light struct {
	Az, El float64
}

func (l Light) vec() (float64, float64, float64) {
	az := l.Az * math.Pi / 180
	el := l.El * math.Pi / 180
	return math.Cos(el) * math.Cos(az), math.Cos(el) * math.Sin(az), math.Sin(el)
}

var (
	stoneCol = [3]float64{182, 176, 161}
	specCol  = [3]float64{255, 250, 238}
)

// renderSlab shades the relief heightmap into pix at offset (ox, oy).
// enh scales the gradient before normal computation (normal enhancement);
// depthPx is the relief depth in pixels, coupling height to the pixel grid.
func renderSlab(pix []uint8, stride int, hm []float64, w, h, ox, oy int, l Light, enh, depthPx float64) {
	lx, ly, lz := l.vec()
	// Blinn-Phong half vector for view straight down -z.
	hvx, hvy, hvz := lx, ly, lz+1
	hl := math.Sqrt(hvx*hvx + hvy*hvy + hvz*hvz)
	hvx, hvy, hvz = hvx/hl, hvy/hl, hvz/hl

	at := func(x, y int) float64 {
		x = min(max(x, 0), w-1)
		y = min(max(y, 0), h-1)
		return hm[y*w+x]
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			hn := hm[y*w+x]
			gx := (at(x+1, y) - at(x-1, y)) * 0.5
			gy := (at(x, y+1) - at(x, y-1)) * 0.5
			grad := math.Hypot(gx, gy)

			// Enhanced normal: exaggerate micro-relief response.
			nx, ny, nz := -gx*depthPx*enh, -gy*depthPx*enh, 1.0
			nl := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nl, ny/nl, nz/nl

			diff := math.Max(nx*lx+ny*ly+nz*lz, 0)
			ndh := math.Max(nx*hvx+ny*hvy+nz*hvz, 0)
			spec := math.Pow(ndh, 60)

			sh := castShadow(hm, w, h, x, y, hn, lx, ly, lz, depthPx)
			ao := ambientOcclusion(hm, w, h, x, y, hn)
			// Contour mask: darken strong relief edges to carve outlines.
			contour := 1 - 0.45*smoothstep(0.08, 0.26, grad)

			// Anti-inversion: raised areas keep a height-proportional lift
			// and only they receive specular, so highlights can never make
			// a recess read as a bump.
			gate := smoothstep(0.45, 0.80, hn)
			lift := 0.16 * hn
			lum := 0.32 + 0.68*diff*sh
			sp := 0.22 * spec * sh * gate

			grain := 0.96 + 0.08*hash2(x+ox, y+oy)
			i := (oy+y)*stride + (ox+x)*3
			for c := 0; c < 3; c++ {
				v := (lum*contour*ao+lift)*stoneCol[c]*grain + sp*specCol[c]
				pix[i+c] = uint8(clamp(v, 0, 255))
			}
		}
	}
}

// castShadow marches toward the light through the heightfield; returns a
// soft visibility factor in [0,1].
func castShadow(hm []float64, w, h, x, y int, h0, lx, ly, lz, depthPx float64) float64 {
	l2 := math.Hypot(lx, ly)
	if l2 < 1e-6 {
		return 1
	}
	dx, dy := lx/l2, ly/l2
	slope := l2 / lz // horizontal run per unit of height
	if slope < 1e-4 {
		return 1
	}
	vis := 1.0
	const maxSteps = 220
	for s := 4; s < maxSteps; s += 2 {
		fx := float64(x) + dx*float64(s)
		fy := float64(y) + dy*float64(s)
		if fx < 0 || fy < 0 || fx >= float64(w-1) || fy >= float64(h-1) {
			break
		}
		hs := sampleBilinear(hm, w, h, fx, fy)
		// Ray height (normalized units) above the surface at distance s.
		rayH := h0 + float64(s)/(slope*depthPx)
		d := (rayH - hs) * depthPx
		if d < 0 {
			return 0.15 // umbra with a little bounced light
		}
		vis = math.Min(vis, clamp(d/(0.35*float64(s))*8, 0.15, 1))
		if vis <= 0.15 {
			return vis
		}
	}
	return vis
}

func sampleBilinear(hm []float64, w, h int, fx, fy float64) float64 {
	x0 := int(fx)
	y0 := int(fy)
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	a := hm[y0*w+x0]
	b := hm[y0*w+x0+1]
	c := hm[(y0+1)*w+x0]
	d := hm[(y0+1)*w+x0+1]
	return a*(1-tx)*(1-ty) + b*tx*(1-ty) + c*(1-tx)*ty + d*tx*ty
}

// ambientOcclusion darkens crevices using a ring of height samples.
func ambientOcclusion(hm []float64, w, h, x, y int, h0 float64) float64 {
	occ := 0.0
	for k := 0; k < 8; k++ {
		ang := float64(k) * math.Pi / 4
		sx := min(max(x+int(math.Round(4*math.Cos(ang))), 0), w-1)
		sy := min(max(y+int(math.Round(4*math.Sin(ang))), 0), h-1)
		occ += math.Max(hm[sy*w+sx]-h0, 0)
	}
	return 1 - clamp(occ/8*4.0, 0, 0.38)
}
