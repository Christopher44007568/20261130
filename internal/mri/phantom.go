package mri

import (
	"fmt"
	"math"
)

// GeneratePhantom creates a deterministic axial MR-like series. Each slice has
// a different exposure gain/offset, while anatomy and a compact hyperintense
// lesion move smoothly through the stack.
func GeneratePhantom(size, sliceCount int) Series {
	if size < 96 {
		size = 256
	}
	if sliceCount < 5 {
		sliceCount = 29
	}
	spacing := 5.0
	startZ := -float64(sliceCount-1) * spacing / 2
	s := Series{
		Title:       "Synthetic axial MR · lesion preservation",
		Width:       size,
		Height:      size,
		SpacingMM:   spacing,
		StartZMM:    startZ,
		Synthetic:   true,
		SourceLabel: "procedural phantom",
	}
	for i := 0; i < sliceCount; i++ {
		zNorm := 2*float64(i)/float64(sliceCount-1) - 1
		zMM := startZ + float64(i)*spacing
		pixels := phantomSlice(size, zNorm, i)
		s.Slices = append(s.Slices, Slice{
			Number:     i + 1,
			PositionMM: zMM,
			SourceName: fmt.Sprintf("synthetic_%03d", i+1),
			Width:      size,
			Height:     size,
			Pixels:     pixels,
		})
	}
	return s
}

func phantomSlice(size int, z float64, index int) []float64 {
	out := make([]float64, size*size)
	cx := 0.5
	cy := 0.53
	zScale := math.Max(0.25, 1-z*z*0.50)
	brainRX := 0.355 * zScale
	brainRY := 0.415 * zScale

	// The lesion is present over several adjacent slices, not as a single
	// isolated maximum, so interpolation can preserve its spatial extent.
	lesionZ := (z + 0.08) / 0.22
	lesionAmp := math.Exp(-0.5*lesionZ*lesionZ) * (0.78 + 0.22*math.Cos(z*7))
	lesionX := 0.33 + 0.018*math.Sin(z*5.0)
	lesionY := -0.17 + 0.012*math.Cos(z*4.0)

	gain, offset := exposure(index)
	for py := 0; py < size; py++ {
		yn := (float64(py)/float64(size-1) - cy) / brainRY
		for px := 0; px < size; px++ {
			xn := (float64(px)/float64(size-1) - cx) / brainRX
			r2 := xn*xn + yn*yn
			tissue := backgroundTissue(xn, yn, r2, z)
			scalp := ringMask(r2, 1.01, 1.075, 1.13)
			skull := ringMask(r2, 0.965, 0.995, 1.025)
			tissue = math.Max(tissue, 0.31*scalp)
			tissue = math.Max(tissue, 0.72*skull)

			// Ventricles narrow at the top and bottom of the stack.
			vScale := math.Max(0.18, 1-z*z*0.72)
			vx := math.Abs(xn) - 0.14
			vy := yn + 0.02
			ventQ := (vx*vx)/(0.085*0.085*vScale*vScale) +
				(vy*vy)/(0.19*0.19*vScale*vScale)
			if ventQ < 1 {
				csf := 0.11 + 0.025*(1-ventQ)
				tissue = tissue*(1-smoothstep(0.78, 1, ventQ)) + csf*smoothstep(0.78, 1, ventQ)
				if ventQ < 0.78 {
					tissue = csf
				}
			}

			if r2 < 1.02 && lesionAmp > 0.01 {
				ldx := (xn - lesionX) / (0.082 + 0.006*math.Abs(z))
				ldy := (yn - lesionY) / (0.090 + 0.006*math.Abs(z))
				ld2 := ldx*ldx + ldy*ldy
				core := math.Exp(-0.5 * ld2)
				rim := math.Exp(-0.5 * math.Pow(math.Sqrt(ld2)-1.18, 2) / 0.08)
				tissue += lesionAmp * (0.46*core + 0.06*rim)
			}

			noise := 0.0
			if r2 < 1.12 {
				noise = pseudoNoise(px, py, index) * (0.004 + 0.016*clamp01(tissue))
			}
			exposed := tissue*gain + offset + noise
			out[py*size+px] = clamp01(exposed)
		}
	}
	return out
}

func backgroundTissue(x, y, r2, z float64) float64 {
	if r2 >= 1.015 {
		return 0
	}
	edge := 1 - smoothstep(0.94, 1.015, r2)
	// White matter is central, gray matter forms the cortical ribbon.
	whiteMix := 1 - smoothstep(0.28, 0.78, r2)
	gray := 0.47 + 0.045*math.Sin(10*math.Atan2(y, x)+z*3.2)
	white := 0.63 + 0.028*math.Cos(8*x-4*y+z*2.0)
	base := gray*(1-whiteMix) + white*whiteMix
	// Sulcal CSF appears near the cortex.
	sulci := 0.13 * math.Exp(-math.Pow((r2-0.82)/0.10, 2))
	sulci *= 0.5 + 0.5*math.Sin(13*math.Atan2(y, x)+z*5)
	base -= math.Max(0, sulci)
	return clamp01(base * edge)
}

func ringMask(r2, center, inner, outer float64) float64 {
	d := math.Sqrt(math.Max(r2, 0))
	if d < inner || d > outer {
		return 0
	}
	if d < center {
		return smoothstep(inner, center, d)
	}
	return 1 - smoothstep(center, outer, d)
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

func exposure(index int) (gain, offset float64) {
	// Alternating exposure is deliberately severe (roughly 0.72..1.34).
	gain = 1.02 + 0.28*math.Sin(float64(index)*1.73+0.4)
	gain += 0.06 * math.Cos(float64(index)*0.61)
	offset = 0.012*math.Sin(float64(index)*2.31) + 0.004
	return gain, offset
}

func pseudoNoise(x, y, z int) float64 {
	n := math.Sin(float64(x)*12.9898+float64(y)*78.233+float64(z)*37.719) * 43758.5453
	return (n-math.Floor(n))*2 - 1
}
