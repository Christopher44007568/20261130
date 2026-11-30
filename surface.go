package main

import "math"

type Surface struct {
	Height    float64
	Wet       float64
	Patina    float64
	Groove    float64
	GrooveRim float64
	Crack     float64
	CrackCore float64
	Gap       float64
	Band      float64
	Meander   float64
	Grain     float64
}

type SurfaceSolver struct {
	glyphs []glyph
}

func newSurfaceSolver() *SurfaceSolver {
	return &SurfaceSolver{glyphs: buildInscriptions()}
}

func wrap01(v float64) float64 {
	v = math.Mod(v, 1)
	if v < 0 {
		v++
	}
	return v
}

func humidityAt(u, v float64) float64 {
	broad := seamlessFBM(u, v, 5, 6, 0x1731a9c1)
	medium := seamlessFBM(u, v, 31, 4, 0x8bd27e15)
	damp := 0.5 + 0.5*math.Sin(2*math.Pi*(v*1.7+0.2)+broad*3.1)
	pool := smoothstep(0.48, 0.80, medium) * 0.17
	wet := 0.10 + 0.77*smoothstep(0.35, 0.63, broad) + pool
	wet += 0.11*(damp-0.5) + 0.10*(1-v)
	return clamp01(wet)
}

func bandAt(v float64) float64 {
	b := 0.0
	for _, c := range [...]float64{0.188, 0.254, 0.746, 0.812} {
		d := math.Abs(v - c)
		b = math.Max(b, 1-smoothstep(0.0035, 0.0105, d))
	}
	return b
}

func meanderAt(u, v float64) float64 {
	gx, gy := u*24, v*12
	cx, cy := math.Floor(gx), math.Floor(gy)
	lx, ly := gx-cx-0.5, gy-cy-0.5
	if hash2(int(cx), int(cy), 0x71ac2e) > 0.5 {
		lx = -lx
	}
	pts := [...]float64{-0.31, -0.28, 0.24, -0.28, 0.24, 0.16, -0.09, 0.16, -0.09, -0.06}
	d := 1e9
	for i := 0; i+3 < len(pts); i += 2 {
		d = math.Min(d, pointSegmentDistance(lx, ly, segment{
			ax: pts[i], ay: pts[i+1], bx: pts[i+2], by: pts[i+3],
		}))
	}
	return 1 - smoothstep(0.025, 0.072, d)
}

func crackAt(u, v float64) (float64, float64) {
	w := worley(u, v, 15, 9, 0x2ae91b77)
	edge := w.F2 - w.F1
	outer := 1 - smoothstep(0.012, 0.063, edge)
	core := 1 - smoothstep(0.006, 0.031, edge)
	continuity := smoothstep(0.31, 0.50, seamlessFBM(u, v, 17, 4, 0x80ea7213))
	outer *= 0.72 + 0.28*continuity
	core *= 0.80 + 0.20*continuity
	return outer, core
}

func flakeAt(u, v float64) float64 {
	w := worley(u, v, 29, 17, 0x3bbd9281)
	cell := hash2(w.CellX, w.CellY, 0x5a71cdef)
	tear := seamlessFBM(u, v, 83, 4, 0xcc127a31)
	distort := 0.075 * (seamlessFBM(u, v, 23, 3, 0x511c22d7) - 0.5)
	radius := 0.05 + 0.14*cell + distort
	chip := 1 - smoothstep(radius, radius+0.075, w.F1)
	chip *= smoothstep(0.52, 0.70, cell)
	patch := smoothstep(0.665, 0.760, tear+0.10*(cell-0.5)+0.07*(0.5-w.F1))
	return clamp01(0.62*chip + 0.93*patch)
}

func (s *SurfaceSolver) Sample(u, v float64) Surface {
	u, v = wrap01(u), clamp01(v)
	wet := humidityAt(u, v)
	band := bandAt(v)
	meander := meanderAt(u, v)

	grain := seamlessFBM(u, v, 190, 4, 0x19c8d2a1)
	tool := 0.5 + 0.5*math.Sin(2*math.Pi*(u*147+v*3.0)+grain*5.7)
	casting := 0.55*grain + 0.20*tool + 0.25*meander

	d := inscriptionDistance(u, v, s.glyphs)
	groove := 1 - smoothstep(0.0042, 0.0067, d)
	rim := math.Exp(-math.Pow((d-0.0086)/0.0028, 2))
	rim *= 1 - groove

	crack, crackCore := crackAt(u, v)
	gap := flakeAt(u, v)

	coarse := seamlessFBM(u, v, 8, 5, 0x71a1d4c3)
	fine := seamlessFBM(u, v, 57, 4, 0x9ce17b21)
	accum := (0.24 + 0.96*wet) * (0.48 + 0.84*coarse) * (0.80 + 0.32*fine)
	accum += 0.10*band - 0.08*meander
	patina := smoothstep(0.29, 1.00, accum)
	patina *= 1 - 0.98*groove - 0.92*rim
	patina *= 1 - 0.82*crack
	patina *= 1 - 0.96*gap
	patina *= 1 - 0.34*band
	patina = clamp01(patina)

	height := 0.020 + 0.017*(grain-0.5) + 0.006*(tool-0.5)
	height += 0.078*band + 0.021*meander + 0.016*rim
	height -= 0.046*groove + 0.028*crackCore + 0.014*gap
	height += 0.040 * patina
	return Surface{
		Height: height, Wet: wet, Patina: patina, Groove: groove,
		GrooveRim: rim, Crack: crack, CrackCore: crackCore, Gap: gap,
		Band: band, Meander: meander, Grain: casting,
	}
}

type Material int

const (
	MaterialDeepPatina Material = iota
	MaterialThinPatina
	MaterialExposedMetal
	MaterialInscription
	MaterialCrackMetal
)

var materialNames = [...]string{
	"DEEP PATINA",
	"THIN PATINA",
	"EXPOSED METAL",
	"INSCRIPTION GROOVE",
	"CRACK SEAM METAL",
}

func classify(s Surface) Material {
	if s.Groove > 0.22 {
		return MaterialInscription
	}
	if s.CrackCore > 0.30 {
		return MaterialCrackMetal
	}
	if s.Gap > 0.78 || (s.Patina < 0.10 && s.Wet < 0.24) {
		return MaterialExposedMetal
	}
	if s.Patina >= 0.92 {
		return MaterialDeepPatina
	}
	if s.Patina >= 0.14 {
		return MaterialThinPatina
	}
	return MaterialExposedMetal
}
