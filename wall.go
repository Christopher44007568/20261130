package main

import "math"

var (
	wallCol   = [3]float64{122, 124, 127}
	mortarCol = [3]float64{74, 75, 78}
)

// renderWall fills one panel with a brick wall. Brick dimensions are fixed
// in pixels so the wall keeps the same horizontal scale in every panel.
// The slab casts a soft drop shadow opposite the light direction.
func renderWall(pix []uint8, stride, pw, ph, ox, oy int, l Light, slabX, slabY, slabW, slabH int) {
	const brickW, brickH, mortar = 170.0, 64.0, 3.0
	lx, ly, lz := l.vec()
	l2 := math.Hypot(lx, ly)
	dx, dy := 0.0, 0.0
	if l2 > 1e-6 {
		dx, dy = lx/l2, ly/l2
	}
	// Shadow length grows as the light gets more grazing.
	shLen := 16.0 * l2 / math.Max(lz, 0.15)
	shx, shy := -dx*shLen, -dy*shLen
	cx, cy := float64(pw)/2, float64(ph)/2
	halfDiag := math.Hypot(cx, cy)

	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			row := math.Floor(float64(y) / brickH)
			bx := float64(x)
			if int(row)%2 == 1 {
				bx += brickW / 2
			}
			fx := math.Mod(bx, brickW)
			fy := math.Mod(float64(y), brickH)
			inMortar := fx < mortar || fy < mortar
			brickID := int(row)*97 + int(math.Floor(bx/brickW))

			var base [3]float64
			if inMortar {
				base = mortarCol
			} else {
				v := 0.95 + 0.10*hash2(brickID, 7)
				base = [3]float64{wallCol[0] * v, wallCol[1] * v, wallCol[2] * v}
			}

			dirDot := ((float64(x)-cx)*dx + (float64(y)-cy)*dy) / halfDiag
			lum := 0.74 + 0.26*(0.5+0.5*dirDot) + 0.05*(1-float64(y)/float64(ph))

			qx := float64(x) - shx - (float64(slabX) + float64(slabW)/2)
			qy := float64(y) - shy - (float64(slabY) + float64(slabH)/2)
			d := roundRectSDF(qx, qy, float64(slabW)/2, float64(slabH)/2, 10)
			shadow := 1 - smoothstep(0, 16, d)
			lum *= 1 - 0.5*shadow

			grain := 0.95 + 0.10*hash2(x+ox*3, y+oy*5)
			i := (oy+y)*stride + (ox+x)*3
			for c := 0; c < 3; c++ {
				pix[i+c] = uint8(clamp(base[c]*lum*grain, 0, 255))
			}
		}
	}
}

func roundRectSDF(px, py, hx, hy, r float64) float64 {
	qx := math.Abs(px) - (hx - r)
	qy := math.Abs(py) - (hy - r)
	ax, ay := math.Max(qx, 0), math.Max(qy, 0)
	return math.Hypot(ax, ay) + math.Min(math.Max(qx, qy), 0) - r
}
