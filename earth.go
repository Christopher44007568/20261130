package main

import "math"

// drawStars fills the background with a deterministic star field.
func drawStars(f *Frame, seed uint32) {
	s := seed
	next := func() float64 {
		s = s*1664525 + 1013904223
		return float64(s>>8) / float64(1<<24)
	}
	for i := 0; i < 700; i++ {
		x := int(next() * float64(f.W))
		y := int(next() * float64(f.H))
		b := 0.15 + 0.85*next()*next()
		warm := next()
		r := b * (0.75 + 0.25*warm)
		g := b * 0.8
		bl := b * (0.75 + 0.25*(1-warm))
		f.blend(x, y, r, g, bl, b)
		if b > 0.75 {
			f.blend(x+1, y, r, g, bl, b*0.5)
			f.blend(x, y+1, r, g, bl, b*0.5)
		}
	}
}

// drawEarth renders the globe with day/night terminator, ice caps, faint
// clouds and an atmosphere rim. Writes depth so the orbit occludes correctly.
// Depth and normals come from an exact ray-sphere intersection per pixel,
// so occlusion stays correct even at close perspective distances.
func drawEarth(f *Frame, cam *Camera, sunDir Vec3, ambient float64) {
	cx, cy, z0, ok := cam.Project(V(0, 0, 0))
	if !ok {
		return
	}
	rpx := earthR / z0 * cam.scale
	atmo := rpx * 1.045
	ri := int(math.Ceil(atmo))
	icx, icy := int(cx), int(cy)
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			px, py := icx+dx, icy+dy
			// exact ray through this pixel
			dir := cam.Fwd.
				Add(cam.Right.Mul(float64(px-f.W/2) / cam.scale)).
				Add(cam.Up.Mul(float64(f.H/2-py) / cam.scale))
			qa := dir.Dot(dir)
			qb := 2 * cam.Pos.Dot(dir)
			qc := cam.Pos.Dot(cam.Pos) - earthR*earthR
			disc := qb*qb - 4*qa*qc
			if disc < 0 {
				// atmosphere rim
				d := math.Hypot(float64(dx), float64(dy))
				if d < atmo {
					alpha := (1 - (d-rpx)/(atmo-rpx)) * 0.55
					if alpha > 0 {
						f.addGlow(px, py, z0, 0.35, 0.55, 1.0, alpha)
					}
				}
				continue
			}
			t := (-qb - math.Sqrt(disc)) / (2 * qa)
			wn := cam.Pos.Add(dir.Mul(t)).Norm()
			light := wn.Dot(sunDir)
			day := smoothstep((light + 0.08) / 0.2)
			// ocean base with subtle cloud bands
			cloud := 0.5 + 0.5*math.Sin(7*wn.Z+4*math.Sin(3*wn.X+2*wn.Y))
			dr := 0.10 + 0.10*cloud
			dg := 0.28 + 0.12*cloud
			db := 0.55 + 0.10*cloud
			// polar ice
			ice := smoothstep((math.Abs(wn.Z) - 0.78) / 0.1)
			dr += (0.85 - dr) * ice
			dg += (0.88 - dg) * ice
			db += (0.92 - db) * ice
			lum := 0.15 + 0.85*clamp(light, 0, 1)
			nr, ng, nb := 0.015, 0.02, 0.045 // night side
			r := nr*(1-day) + dr*lum*day
			g := ng*(1-day) + dg*lum*day
			b := nb*(1-day) + db*lum*day
			r += ambient * dr
			g += ambient * dg
			b += ambient * db
			f.setDepth(px, py, t, r, g, b)
		}
	}
}

// drawShadowVolume sketches the cylindrical umbra behind the Earth.
func drawShadowVolume(f *Frame, cam *Camera, sunDir Vec3) {
	side := sunDir.Cross(cam.Fwd).Norm()
	L := 4.5 * earthR
	corners := []Vec3{
		side.Mul(earthR), side.Mul(-earthR),
		sunDir.Mul(-L).Add(side.Mul(-earthR)),
		sunDir.Mul(-L).Add(side.Mul(earthR)),
	}
	var px, py [4]float64
	for i, c := range corners {
		x, y, _, ok := cam.Project(c)
		if !ok {
			return
		}
		px[i], py[i] = x, y
	}
	// scanline fill of the projected quad
	minY, maxY := py[0], py[0]
	for _, y := range py {
		minY = math.Min(minY, y)
		maxY = math.Max(maxY, y)
	}
	for y := int(minY); y <= int(maxY); y++ {
		var xs []float64
		yc := float64(y) + 0.5
		for e := 0; e < 4; e++ {
			x0, y0 := px[e], py[e]
			x1, y1 := px[(e+1)%4], py[(e+1)%4]
			if (y0 <= yc && y1 > yc) || (y1 <= yc && y0 > yc) {
				xs = append(xs, x0+(yc-y0)/(y1-y0)*(x1-x0))
			}
		}
		if len(xs) < 2 {
			continue
		}
		if xs[0] > xs[1] {
			xs[0], xs[1] = xs[1], xs[0]
		}
		for x := int(xs[0]); x <= int(xs[1]); x++ {
			f.blend(x, y, 0.04, 0.05, 0.12, 0.5)
		}
	}
}
