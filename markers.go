package main

import "math"

// Burn is a thruster ignition event on the orbit.
type Burn struct {
	Name string
	T    float64
	Pos  Vec3
}

// tiny 3x5 bitmap font for burn labels
var glyphs = map[byte][5]uint8{
	'B': {0b110, 0b101, 0b110, 0b101, 0b110},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b110, 0b001, 0b010, 0b100, 0b111},
	'3': {0b110, 0b001, 0b010, 0b001, 0b110},
}

func drawText(f *Frame, x, y int, s string, scale int, r, g, b float64) {
	for ci := 0; ci < len(s); ci++ {
		gl, ok := glyphs[s[ci]]
		if !ok {
			continue
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if gl[row]>>(2-col)&1 == 1 {
					for sy := 0; sy < scale; sy++ {
						for sx := 0; sx < scale; sx++ {
							f.blend(x+ci*4*scale+col*scale+sx, y+row*scale+sy,
								r, g, b, 0.95)
						}
					}
				}
			}
		}
	}
}

// drawBurn marks an ignition node: orange diamond, white ring, label.
// Occluded burns are skipped entirely (depth-tested).
func drawBurn(f *Frame, cam *Camera, b Burn, ss int) {
	x, y, z, ok := cam.Project(b.Pos)
	if !ok || cam.Occluded(b.Pos) {
		return
	}
	ix, iy := int(x), int(y)
	dr := 6 * ss // diamond radius
	for dy := -dr; dy <= dr; dy++ {
		for dx := -dr; dx <= dr; dx++ {
			man := abs(dx) + abs(dy)
			if man <= dr {
				f.setDepth(ix+dx, iy+dy, z, 1.0, 0.55, 0.08)
			}
		}
	}
	// white ring
	rr := float64(10 * ss)
	for a := 0.0; a < 2*math.Pi; a += 0.01 {
		px := ix + int(rr*math.Cos(a))
		py := iy + int(rr*math.Sin(a))
		f.setDepth(px, py, z, 1, 1, 1)
		f.setDepth(px+1, py, z, 1, 1, 1)
	}
	// velocity-aligned tick showing burn direction is omitted; label:
	drawText(f, ix+13*ss, iy-16*ss, b.Name, 2*ss, 1.0, 0.8, 0.4)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
