package main

import (
	"math"
	"sort"
)

// solveN solves a small dense linear system by Gaussian elimination
// with partial pivoting. Returns false if singular.
func solveN(a [][]float64, b []float64) ([]float64, bool) {
	n := len(b)
	x := make([]float64, n)
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[piv][col]) {
				piv = r
			}
		}
		if math.Abs(a[piv][col]) < 1e-12 {
			return x, false
		}
		a[col], a[piv] = a[piv], a[col]
		b[col], b[piv] = b[piv], b[col]
		for r := col + 1; r < n; r++ {
			f := a[r][col] / a[col][col]
			for c := col; c < n; c++ {
				a[r][c] -= f * a[col][c]
			}
			b[r] -= f * b[col]
		}
	}
	for r := n - 1; r >= 0; r-- {
		s := b[r]
		for c := r + 1; c < n; c++ {
			s -= a[r][c] * x[c]
		}
		x[r] = s / a[r][r]
	}
	return x, true
}

// fitDiffuse solves obs'_k ~= g . l_k (3 unknowns) by weighted least
// squares. The ambient term is NOT a free unknown: with a
// single-elevation ring rig the constant column is linearly dependent
// on the light directions, which makes a 4-unknown solve singular.
// Instead ambient is tied to the albedo (amb = ambientGain * |g|),
// matching the renderer, and handled by fixed-point iteration.
func fitDiffuse(obs, w []float64, lights []Light) (Vec3, bool) {
	ata := make([][]float64, 3)
	for r := range ata {
		ata[r] = make([]float64, 3)
	}
	atb := make([]float64, 3)
	for k, lt := range lights {
		row := [3]float64{lt.Dir.X, lt.Dir.Y, lt.Dir.Z}
		wk := w[k]
		for r := 0; r < 3; r++ {
			atb[r] += wk * row[r] * obs[k]
			for c := 0; c < 3; c++ {
				ata[r][c] += wk * row[r] * row[c]
			}
		}
	}
	x, ok := solveN(ata, atb)
	if !ok {
		return Vec3{}, false
	}
	return V(x[0], x[1], x[2]), true
}

// DebugMaps enables diagnostic normal-map output.
var DebugMaps bool

// psField holds the per-pixel Lambertian fit on luminance.
type psField struct {
	normal []Vec3
	albedo []float64
	weight [][]float64 // inlier weights per pixel per light
}

// clampedRes returns the residual of observation k under the model
// obs = albedo * max(0, n.l) + ambient, i.e. the physically clamped
// Lambertian prediction.
func clampedRes(g Vec3, obs float64, l Vec3) float64 {
	d := g.Dot(l)
	if d < 0 {
		d = 0
	}
	return obs - (d + ambientGain*g.Len())
}

// solveTriple solves the 3-frame exact fit with ambient fixed-point.
func solveTriple(obs []float64, lights []Light, a, b, c int) (Vec3, bool) {
	var g Vec3
	for iter := 0; iter < 3; iter++ {
		amb := ambientGain * g.Len()
		m := make([][]float64, 3)
		v := make([]float64, 3)
		for r, k := range [3]int{a, b, c} {
			m[r] = []float64{lights[k].Dir.X, lights[k].Dir.Y, lights[k].Dir.Z}
			v[r] = obs[k] - amb
		}
		x, ok := solveN(m, v)
		if !ok {
			return Vec3{}, false
		}
		g = V(x[0], x[1], x[2])
	}
	return g, true
}

// solveField fits g = albedo*normal per pixel by exhaustive 3-frame
// LMedS (RANSAC over all 120 triples, deterministic): the physically
// clamped Lambertian model is scored by median absolute residual, so
// specular highlights and shadowed frames never contaminate the fit.
// The final estimate is a least-squares refit on the inlier set.
func solveField(lums [][]float64, mask []bool, lights []Light) *psField {
	nl := len(lights)
	npix := len(mask)
	f := &psField{
		normal: make([]Vec3, npix),
		albedo: make([]float64, npix),
		weight: make([][]float64, npix),
	}
	obs := make([]float64, nl)
	absr := make([]float64, nl)
	wgt := make([]float64, nl)
	sub := make([]float64, nl)
	for i := 0; i < npix; i++ {
		if !mask[i] {
			continue
		}
		for k := 0; k < nl; k++ {
			obs[k] = lums[k][i]
		}
		// Exhaustive 3-frame LMedS.
		best := math.MaxFloat64
		var bestG Vec3
		for a := 0; a < nl-2; a++ {
			for b := a + 1; b < nl-1; b++ {
				for c := b + 1; c < nl; c++ {
					g, ok := solveTriple(obs, lights, a, b, c)
					if !ok {
						continue
					}
					for k, lt := range lights {
						absr[k] = math.Abs(clampedRes(g, obs[k], lt.Dir))
					}
					sort.Float64s(absr)
					if s := absr[nl/2]; s < best {
						best = s
						bestG = g
					}
				}
			}
		}
		if best == math.MaxFloat64 {
			continue
		}
		// Inlier threshold from the LMedS score.
		sigma := 3 * best
		// Floor must accommodate per-head color-temperature wobble
		// (a few % of the signal) without admitting specular lobes,
		// which are typically 50%+ above the diffuse level.
		if floor := 0.10 * bestG.Len(); sigma < floor {
			sigma = floor
		}
		neff := 0.0
		for k, lt := range lights {
			if math.Abs(clampedRes(bestG, obs[k], lt.Dir)) <= sigma {
				wgt[k] = 1
				neff++
			} else {
				wgt[k] = 0
			}
		}
		if neff < 4 {
			continue // caller falls back to robust median
		}
		// Least-squares refit on inliers with ambient fixed-point.
		g := bestG
		ok := false
		for iter := 0; iter < 4; iter++ {
			amb := ambientGain * g.Len()
			for k := 0; k < nl; k++ {
				sub[k] = obs[k] - amb
			}
			g, ok = fitDiffuse(sub, wgt, lights)
			if !ok {
				break
			}
		}
		if !ok {
			continue
		}
		al := g.Len()
		if al < 1e-6 {
			continue
		}
		n := g.Scale(1 / al)
		if n.Z < 0.05 {
			continue
		}
		f.normal[i] = n
		f.albedo[i] = al
		f.weight[i] = append([]float64(nil), wgt...)
	}
	return f
}

func fusePhotometric(stack []*FloatImage, lights []Light, refLight int) (fused, residue *FloatImage) {
	w, h := stack[0].W, stack[0].H
	nl := len(stack)
	npix := w * h
	mask := stack[0].Mask

	lums := make([][]float64, nl)
	for k, f := range stack {
		lum := make([]float64, npix)
		for i := 0; i < npix; i++ {
			lum[i] = 0.2126*f.Pix[i*3] + 0.7152*f.Pix[i*3+1] + 0.0722*f.Pix[i*3+2]
		}
		lums[k] = lum
	}
	field := solveField(lums, mask, lights)

	if DebugMaps {
		dbgN := NewFloatImage(w, h)
		for i := 0; i < npix; i++ {
			if !mask[i] {
				continue
			}
			n := field.normal[i]
			dbgN.Pix[i*3] = n.X*0.5 + 0.5
			dbgN.Pix[i*3+1] = n.Y*0.5 + 0.5
			dbgN.Pix[i*3+2] = n.Z*0.5 + 0.5
		}
		savePNG("out/debug_normals.png", toImage8(dbgN))
	}

	fused = NewFloatImage(w, h)
	residue = NewFloatImage(w, h)
	copy(fused.Mask, mask)
	copy(residue.Mask, mask)
	copy(fused.Calib, stack[0].Calib)
	lref := lights[refLight].Dir
	obsC := make([]float64, nl)
	subC := make([]float64, nl)
	med := make([]float64, nl)
	for i := 0; i < npix; i++ {
		if stack[0].Calib[i] {
			// Calibration orb: re-render matte gray under reference.
			dx := (float64(i%w)+0.5)/float64(w)*2*frameHalf - frameHalf - calibCenter.X
			dy := frameHalf - (float64(i/w)+0.5)/float64(h)*2*frameHalf - calibCenter.Y
			dz := math.Sqrt(math.Max(0, calibRadius*calibRadius-dx*dx-dy*dy))
			n := V(dx, dy, dz).Scale(1 / calibRadius)
			lum := calibGray * (math.Max(0, n.Dot(lref)) + ambientGain)
			fused.Pix[i*3], fused.Pix[i*3+1], fused.Pix[i*3+2] = lum, lum, lum
			continue
		}
		if !mask[i] {
			fused.Pix[i*3] = stack[0].Pix[i*3]
			fused.Pix[i*3+1] = stack[0].Pix[i*3+1]
			fused.Pix[i*3+2] = stack[0].Pix[i*3+2]
			continue
		}
		if field.weight[i] == nil {
			// Fit unreliable (heavy shadow/specular masking):
			// median of the aligned stack is highlight-free for
			// a majority-clean capture set.
			for c := 0; c < 3; c++ {
				for k := 0; k < nl; k++ {
					med[k] = stack[k].Pix[i*3+c]
				}
				sort.Float64s(med)
				fused.Pix[i*3+c] = med[nl/2]
			}
			for k := 0; k < nl; k++ {
				med[k] = lums[k][i]
			}
			sort.Float64s(med)
			worst := 0.0
			for k := 0; k < nl; k++ {
				if ex := lums[k][i] - med[nl/2]; ex > worst {
					worst = ex
				}
			}
			residue.Pix[i*3] = worst
			residue.Pix[i*3+1] = worst
			residue.Pix[i*3+2] = worst
			continue
		}
		n := field.normal[i]
		dref := math.Max(0, n.Dot(lref))
		wk := field.weight[i]
		for c := 0; c < 3; c++ {
			for k := 0; k < nl; k++ {
				obsC[k] = stack[k].Pix[i*3+c]
			}
			// Fixed-point ambient tie-in, as in solveField.
			var gc Vec3
			ok := false
			for iter := 0; iter < 4; iter++ {
				amb := ambientGain * gc.Len()
				for k := 0; k < nl; k++ {
					subC[k] = obsC[k] - amb
				}
				gc, ok = fitDiffuse(subC, wk, lights)
				if !ok {
					break
				}
			}
			if !ok {
				continue
			}
			albC := gc.Len()
			fused.Pix[i*3+c] = math.Max(0, albC*(dref+ambientGain))
		}
		al := field.albedo[i]
		worst := 0.0
		for k, lt := range lights {
			pred := al * (math.Max(0, n.Dot(lt.Dir)) + ambientGain)
			if ex := lums[k][i] - pred; ex > worst {
				worst = ex
			}
		}
		residue.Pix[i*3] = worst
		residue.Pix[i*3+1] = worst
		residue.Pix[i*3+2] = worst
	}
	return fused, residue
}
