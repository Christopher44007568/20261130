package main

import "math"

func srgb(r, g, b float64) Vec3 {
	return Vec3{
		X: math.Pow(r/255, 2.2),
		Y: math.Pow(g/255, 2.2),
		Z: math.Pow(b/255, 2.2),
	}
}

func backgroundColor(x, y float64) Vec3 {
	top := srgb(218, 230, 234)
	bottom := srgb(139, 165, 180)
	base := bottom.Lerp(top, smoothstep(0, 1, 1-y))
	glowX := (x - 0.55) / 0.72
	glowY := (y - 0.28) / 0.72
	glow := math.Exp(-(glowX*glowX + glowY*glowY) * 2.4)
	base = base.Add(srgb(30, 36, 38).Mul(glow * 0.35))
	dx, dy := x-0.5, y-0.5
	vignette := 1 - 0.22*smoothstep(0.28, 0.72, math.Sqrt(dx*dx+dy*dy))
	return base.Mul(vignette)
}

func shade(mat Material, p, n Vec3, u, v float64, eye Vec3) Vec3 {
	n = n.Normalize()
	view := eye.Sub(p).Normalize()
	if n.Dot(view) < 0 {
		n = n.Mul(-1)
	}
	switch mat.Kind {
	case matGlass:
		return shadeGlass(mat, p, n, view, u, v)
	case matJoint:
		return shadeMetal(mat, n, view, 0.25)
	default:
		return shadeMetal(mat, n, view, mat.Roughness)
	}
}

func shadeGlass(mat Material, p, n, view Vec3, u, v float64) Vec3 {
	r := reflectDir(view, n).Normalize()
	env := environment(r)
	fresnel := 0.47 + 0.38*math.Pow(1-clamp(view.Dot(n), 0, 1), 2.0)
	fresnel = clamp(fresnel, 0, 0.92)

	tint := 0.94 + 0.06*hash01(mat.Panel*17+3)
	if mat.Panel%3 == 1 {
		tint *= 0.965
	}
	body := mat.Base.Mul(tint)
	color := body.Mul(1 - fresnel).Add(env.Mul(fresnel))

	edgeU := 1.0
	edgeV := 1.0
	if mat.Cell[1] > mat.Cell[0] {
		edgeU = math.Min(u-mat.Cell[0], mat.Cell[1]-u) / (mat.Cell[1] - mat.Cell[0])
	}
	if mat.Cell[3] > mat.Cell[2] {
		edgeV = math.Min(v-mat.Cell[2], mat.Cell[3]-v) / (mat.Cell[3] - mat.Cell[2])
	}
	bevel := smoothstep(0.004, 0.045, math.Min(edgeU, edgeV))
	color = color.Mul(mix(0.47, 1.0, bevel))

	sun := Vec3{X: -0.42, Y: 0.63, Z: 0.65}.Normalize()
	spec := math.Pow(math.Max(r.Dot(sun), 0), 180)
	color = color.Add(srgb(255, 239, 205).Mul(spec * 1.8))

	// A low sheen across the lower glass gives the surface a readable depth.
	sheen := math.Exp(-math.Pow((n.Y+0.18)/0.34, 2)) * 0.035
	return color.Add(srgb(98, 127, 140).Mul(sheen))
}

func shadeMetal(mat Material, n, view Vec3, roughness float64) Vec3 {
	key := Vec3{X: -0.44, Y: 0.74, Z: 0.52}.Normalize()
	fill := Vec3{X: 0.62, Y: 0.12, Z: 0.78}.Normalize()
	diff := math.Max(n.Dot(key), 0)*0.62 + math.Max(n.Dot(fill), 0)*0.23
	ambient := 0.30 + 0.14*clamp(n.Y*0.5+0.5, 0, 1)
	color := mat.Base.Mul(ambient + diff)

	half := key.Add(view).Normalize()
	power := mix(90, 16, clamp(roughness, 0, 1))
	spec := math.Pow(math.Max(n.Dot(half), 0), power)
	rim := math.Pow(1-clamp(view.Dot(n), 0, 1), 3) * 0.11
	return color.Add(srgb(235, 242, 244).Mul(spec * 0.65)).Add(srgb(180, 205, 215).Mul(rim))
}

func environment(r Vec3) Vec3 {
	lat := math.Asin(clamp(r.Y, -1, 1))
	lon := math.Atan2(r.Z, r.X)
	skyLow := srgb(124, 156, 175)
	skyHigh := srgb(73, 107, 136)
	sky := skyLow.Lerp(skyHigh, smoothstep(-0.08, 0.72, lat))

	skyline := 0.015 +
		0.055*math.Abs(math.Sin(lon*3.1+0.6)) +
		0.030*math.Abs(math.Sin(lon*7.4-0.9))
	out := sky
	if lat < skyline {
		warm := 0.5 + 0.5*math.Sin(lon*5.2+1.3)
		city := srgb(65, 69, 67).Lerp(srgb(113, 91, 72), warm*0.65)
		floorBand := math.Abs(math.Sin((lat*19 + lon*3.5) * math.Pi))
		window := smoothstep(0.94, 1.0, floorBand)
		city = city.Add(srgb(159, 142, 106).Mul(window * 0.10))
		out = city
	}

	// Thin high-altitude cloud bands are mirrored as soft metallic streaks.
	cloud := math.Exp(-math.Pow((lat-0.16-0.035*math.Sin(lon*5.2))/0.04, 2))
	out = out.Add(srgb(224, 235, 236).Mul(cloud * 0.13))

	sun := Vec3{X: -0.42, Y: 0.63, Z: 0.65}.Normalize()
	glint := math.Pow(math.Max(r.Dot(sun), 0), 260)
	return out.Add(srgb(255, 232, 195).Mul(glint * 2.2))
}

func hash01(seed int) float64 {
	v := math.Sin(float64(seed)*12.9898+78.233) * 43758.5453
	return v - math.Floor(v)
}
