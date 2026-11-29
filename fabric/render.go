package main

import (
	"image"
	"image/color"
	"math"
)

// renderer carries shared state for producing one fragment image.
type renderer struct {
	model  *fabricModel
	damage *damageModel
	rng    *rng
}

// defectClass is the role a pixel plays relative to the damage model.
type defectClass int

const (
	defectNone  defectClass = iota
	defectFray              // surviving loose fibres around a hole
	defectCrack             // thin tear, some fibres survive
	defectVoid              // fully missing yarn / open hole
	defectWear              // abraded surface near the edge
)

// gapColor is the dark shadow visible between interlaced yarns.
var gapColor = rgb{24, 23, 26}

// classify resolves the damage state of a pixel. It is shared by the fabric
// renderer and the mask renderer so both agree on every edge pixel.
func (rd *renderer) classify(x, y float64) (defectClass, float64) {
	for _, h := range rd.damage.holes {
		m := holeMetric(h, x, y)
		switch {
		case m <= 0.82:
			return defectVoid, m
		case m <= 1.0:
			return defectFray, m
		case m <= 1.0+h.frayR/math.Min(h.rx, h.ry):
			// outer fray halo: sparse surviving fibres, strength falls off
			strength := 1 - (m-1.0)/(h.frayR/math.Min(h.rx, h.ry))
			if strength > 0.15 {
				return defectFray, m
			}
		}
	}
	for _, c := range rd.damage.cracks {
		if dist, ok := crackDistance(c, x, y); ok {
			if dist <= c.width*0.45 {
				return defectVoid, dist
			}
			return defectCrack, dist
		}
	}
	for _, w := range rd.damage.wear {
		if math.Hypot(x-w.x, y-w.y) <= w.radius {
			return defectWear, 0
		}
	}
	return defectNone, 0
}

// yarnPixel shades one undamaged fabric pixel. The two diagonal systems are
// interlaced: the cell's over-yarn forms the bright cylindrical body, the
// under-yarn only shows through the narrow gaps.
func (rd *renderer) yarnPixel(x, y float64, restored bool) rgb {
	m := rd.model
	u, v := m.cell(x, y)
	top := m.over(u, v)
	cx, cy := m.cellCentre(u, v)

	// Distance from the cell centre along each yarn axis, normalised by pitch.
	dx, dy := x-cx, y-cy
	axisWarm := math.Abs(dx+dy) / (m.pitch * math.Sqrt2)
	axisCool := math.Abs(dx-dy) / (m.pitch * math.Sqrt2)
	under := weftCool
	if top == warpWarm {
		under = weftCool
	} else {
		under = warpWarm
	}

	body := m.yarnWidth * 0.5
	var topDist float64
	if top == warpWarm {
		topDist = axisWarm
	} else {
		topDist = axisCool
	}

	// Under-yarn fills the inter-yarn gap with a shaded version of its dye.
	underBase := rd.dye(under, u, v, restored)
	gap := blend(underBase, gapColor, 0.82)
	if topDist > body {
		// fully inside the gap: no over-yarn coverage
		return rd.addFibre(gap, x, y, 0.5)
	}

	topBase := rd.dye(top, u, v, restored)
	// Cylindrical yarn shading: bright ridge, dark contact edges.
	tt := topDist / body
	ridge := 0.72 + 0.38*math.Cos(tt*math.Pi/2)
	edgeAO := 1 - 0.5*math.Pow(tt, 2.4)
	// Soft antialiased coverage near the yarn boundary.
	cov := 1.0
	if topDist > body-0.18 {
		cov = (body - topDist) / 0.18
		if cov < 0 {
			cov = 0
		}
	}
	col := rgb{
		R: topBase.R * ridge * edgeAO,
		G: topBase.G * ridge * edgeAO,
		B: topBase.B * ridge * edgeAO,
	}
	col = rd.addFibre(col, x, y, 1.0)
	return blend(gap, col, cov)
}

// dye resolves the residual or reconstructed colour of a yarn cell and
// applies the cell-level dye variation.
func (rd *renderer) dye(class yarnClass, u, v int, restored bool) rgb {
	m := rd.model
	var base rgb
	switch {
	case class == warpWarm && restored:
		base = m.warpTrue
	case class == warpWarm:
		base = m.warpFaded
	case restored:
		base = m.weftTrue
	default:
		base = m.weftFaded
	}
	shade := m.cellShade(u, v, class)
	return rgb{base.R * shade, base.G * shade, base.B * shade}
}

// addFibre overlays fine longitudinal striations and per-pixel grain so the
// yarn surface reads as twisted fibres rather than flat paint.
func (rd *renderer) addFibre(c rgb, x, y, strength float64) rgb {
	streak := math.Sin((x+y)*1.9) * 0.045 * strength
	grain := math.Sin(x*12.9898+y*78.233) * rd.model.grain * strength
	k := 1 + streak + grain
	return rgb{c.R * k, c.G * k, c.B * k}
}

// renderFragment produces the full fragment image. When restored is false the
// image keeps the faded residual colour; when true only intact yarn pixels
// receive reconstructed dye, leaving every defect pixel untouched.
func (rd *renderer) renderFragment(restored bool, rep colorReport) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fragmentSize, fragmentSize))
	faded := rd.renderFaded()
	for y := 0; y < fragmentSize; y++ {
		for x := 0; x < fragmentSize; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			class, _ := rd.classify(fx, fy)
			if !restored || class != defectNone {
				img.SetRGBA(x, y, faded.RGBAAt(x, y))
				continue
			}
			src := faded.RGBAAt(x, y)
			c := restorePixel(rgb{float64(src.R), float64(src.G), float64(src.B)}, rep)
			img.SetRGBA(x, y, color.RGBA{clamp8(c.R), clamp8(c.G), clamp8(c.B), 255})
		}
	}
	return img
}
