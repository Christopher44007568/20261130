package garden

import "math"

const (
	GridDX = 0.10
	GridDY = 0.10
	GX     = 340
	GY     = 245
)

type Field struct {
	NX, NY int
	DX, DY float64
	Z      []float64
	Rough  []float64
	Runoff []float64
	Surf   []Surface
	Inside []bool
	Drain  []bool
	Outlet []bool
}

func idx(f *Field, ix, iy int) int { return iy*f.NX + ix }

func BuildField(l Layout) *Field {
	f := &Field{
		NX: GX, NY: GY, DX: GridDX, DY: GridDY,
		Z:      make([]float64, GX*GY),
		Rough:  make([]float64, GX*GY),
		Runoff: make([]float64, GX*GY),
		Surf:   make([]Surface, GX*GY),
		Inside: make([]bool, GX*GY),
		Drain:  make([]bool, GX*GY),
		Outlet: make([]bool, GX*GY),
	}
	for iy := 0; iy < f.NY; iy++ {
		y := (float64(iy) + 0.5) * f.DY
		for ix := 0; ix < f.NX; ix++ {
			x := (float64(ix) + 0.5) * f.DX
			i := idx(f, ix, iy)
			s := l.SurfaceAt(x, y)
			f.Surf[i] = s
			f.Inside[i] = s != SurfaceParapet
			f.Drain[i] = s == SurfaceDrain
			f.Outlet[i] = l.OutletAt(x, y)
			f.Rough[i] = s.Roughness()
			f.Runoff[i] = s.Runoff()
			f.Z[i] = terrainHeight(l, x, y)
		}
	}
	return f
}

func terrainHeight(l Layout, x, y float64) float64 {
	dMain := rectDistance(x, y, l.MainDrain)
	dA := rectDistance(x, y, l.BranchA)
	dB := rectDistance(x, y, l.BranchB)
	drainDist := math.Min(dMain, math.Min(dA, dB))

	z := 5.0 + 8.2*drainDist
	z += 2.1 * math.Sin(0.71*x+0.35) * math.Cos(0.57*y-0.2)
	z += 1.15 * math.Sin(2.1*x+1.4*y+0.8)

	for _, p := range l.Ponds {
		r := math.Hypot(x-p.X, y-p.Y)
		z -= p.Depth * math.Exp(-0.5*math.Pow(r/p.Radius, 2))
	}

	if _, ok := l.BedAt(x, y); ok {
		z += 42
	}

	if l.DrainAt(x, y) {
		branchAX := l.BranchA.X + l.BranchA.W/2
		branchBX := l.BranchB.X + l.BranchB.W/2
		nearestX := branchAX
		if math.Abs(x-branchBX) < math.Abs(x-branchAX) {
			nearestX = branchBX
		}
		if l.MainDrain.Contains(x, y) {
			z = -17 + 0.72*math.Abs(x-nearestX)
		} else {
			z = -17 - 1.28*(y-16.98)
		}
	}
	if l.OutletAt(x, y) {
		z = -27
	}
	return z
}

func rectDistance(x, y float64, r Rect) float64 {
	dx := math.Max(math.Max(r.X-x, 0), x-(r.X+r.W))
	dy := math.Max(math.Max(r.Y-y, 0), y-(r.Y+r.H))
	if dx == 0 && dy == 0 {
		return 0
	}
	return math.Hypot(dx, dy)
}

func (f *Field) Sample(field []float64, x, y float64) float64 {
	gx := x/f.DX - 0.5
	gy := y/f.DY - 0.5
	ix := int(math.Floor(gx))
	iy := int(math.Floor(gy))
	if ix < 0 {
		ix = 0
	}
	if iy < 0 {
		iy = 0
	}
	if ix >= f.NX-1 {
		ix = f.NX - 2
	}
	if iy >= f.NY-1 {
		iy = f.NY - 2
	}
	tx := clamp(gx-float64(ix), 0, 1)
	ty := clamp(gy-float64(iy), 0, 1)
	a := field[idx(f, ix, iy)]*(1-tx) + field[idx(f, ix+1, iy)]*tx
	b := field[idx(f, ix, iy+1)]*(1-tx) + field[idx(f, ix+1, iy+1)]*tx
	return a*(1-ty) + b*ty
}

func (f *Field) At(x, y float64) Surface {
	ix := int(x / f.DX)
	iy := int(y / f.DY)
	ix = max(0, min(f.NX-1, ix))
	iy = max(0, min(f.NY-1, iy))
	return f.Surf[idx(f, ix, iy)]
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

type HydroResult struct {
	Water        []float64
	MaxDepthMM   float64
	WetCells     int
	OutflowL     float64
	InfiltratedL float64
	StoredL      float64
	BalanceErrL  float64
}

type hydroConfig struct {
	durationMin float64
	stepSec     float64
	rainMMH     float64
}

func Simulate(f *Field, rainMMH float64) HydroResult {
	cfg := hydroConfig{durationMin: 35, stepSec: 20, rainMMH: rainMMH}
	water := make([]float64, len(f.Z))
	delta := make([]float64, len(f.Z))
	if rainMMH <= 0 {
		return finalize(f, water, 0, 0, 0)
	}

	steps := int(cfg.durationMin * 60 / cfg.stepSec)
	dtHours := cfg.stepSec / 3600
	rainMM := cfg.rainMMH * dtHours
	var outflowMM, infilMM, rainMMTotal float64

	for step := 0; step < steps; step++ {
		for i := range water {
			if !f.Inside[i] {
				continue
			}
			add := rainMM * f.Runoff[i]
			water[i] += add
			rainMMTotal += add

			infilRate := 0.35
			if f.Surf[i] == SurfacePlanting {
				infilRate = 4.2
			} else if f.Surf[i] == SurfaceGravel {
				infilRate = 1.4
			} else if f.Surf[i] == SurfaceDrain {
				infilRate = 0
			}
			loss := math.Min(water[i], infilRate*dtHours)
			water[i] -= loss
			infilMM += loss
		}

		for sweep := 0; sweep < 5; sweep++ {
			for i := range delta {
				delta[i] = 0
			}
			for iy := 1; iy < f.NY-1; iy++ {
				for ix := 1; ix < f.NX-1; ix++ {
					i := idx(f, ix, iy)
					if !f.Inside[i] || water[i] < 0.002 || f.Outlet[i] {
						continue
					}
					head := f.Z[i] + water[i]
					var ni, nj int
					best := head
					found := false
					for _, d := range [8][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
						jx, jy := ix+d[0], iy+d[1]
						j := idx(f, jx, jy)
						if !f.Inside[j] {
							continue
						}
						nh := f.Z[j] + water[j]
						if nh < best {
							best, ni, nj, found = nh, jx, jy, true
						}
					}
					if !found {
						continue
					}
					drop := head - best
					slope := drop / (f.DX * 1000)
					frac := clamp(0.32*math.Sqrt(slope*14)/f.Rough[i], 0.025, 0.46)
					move := math.Min(water[i]*0.38, water[i]*frac+drop*0.08)
					if f.Drain[i] {
						move = math.Min(water[i]*0.55, water[i]*frac*1.5+drop*0.12)
					}
					j := idx(f, ni, nj)
					delta[i] -= move
					delta[j] += move
				}
			}
			for i := range water {
				water[i] += delta[i]
				if water[i] < 0 {
					water[i] = 0
				}
			}
		}

		for i := range water {
			if f.Drain[i] && water[i] > 0 {
				out := water[i] * 0.90
				if f.Outlet[i] {
					out = water[i]
				}
				water[i] -= out
				outflowMM += out
			}
			if !f.Drain[i] && water[i] > 55 {
				out := (water[i] - 55) * 0.42
				water[i] -= out
				outflowMM += out
			}
		}
	}

	cellAreaM2 := f.DX * f.DY
	toLiters := cellAreaM2
	res := finalize(f, water, outflowMM*toLiters, infilMM*toLiters, rainMMTotal*toLiters)
	return res
}

func finalize(f *Field, water []float64, outflow, infil, rain float64) HydroResult {
	res := HydroResult{Water: water, OutflowL: outflow, InfiltratedL: infil}
	for i, w := range water {
		if w > res.MaxDepthMM && f.Inside[i] {
			res.MaxDepthMM = w
		}
		if w >= 2.0 && f.Inside[i] {
			res.WetCells++
		}
		res.StoredL += w * f.DX * f.DY
	}
	res.BalanceErrL = rain - outflow - infil - res.StoredL
	return res
}

func WetAreaM2(f *Field, r HydroResult) float64 {
	return float64(r.WetCells) * f.DX * f.DY
}

func SlopePercent(f *Field, x, y float64) float64 {
	const e = 0.12
	z1 := f.Sample(f.Z, x-e, y)
	z2 := f.Sample(f.Z, x+e, y)
	z3 := f.Sample(f.Z, x, y-e)
	z4 := f.Sample(f.Z, x, y+e)
	gx := (z2 - z1) / (2 * e * 1000)
	gy := (z4 - z3) / (2 * e * 1000)
	return math.Hypot(gx, gy) * 100
}
