package main

import "math"

type renderLight struct {
	Sun     SunPosition
	Shadows *shadowSet
	Camera  Camera
}

func materialColor(mat Material) Color {
	switch mat {
	case matGround:
		return C(0.53, 0.505, 0.455)
	case matWall:
		return C(0.78, 0.755, 0.685)
	case matWallSide:
		return C(0.62, 0.605, 0.555)
	case matRoof:
		return C(0.34, 0.345, 0.335)
	case matRoofEdge:
		return C(0.47, 0.465, 0.440)
	case matFrame:
		return C(0.205, 0.185, 0.150)
	case matInterior:
		return C(0.175, 0.195, 0.205)
	case matTrunk:
		return C(0.31, 0.245, 0.175)
	case matLeafA:
		return C(0.355, 0.455, 0.245)
	case matLeafB:
		return C(0.430, 0.520, 0.305)
	default:
		return C(0.5, 0.5, 0.5)
	}
}

func shadeSurface(hit surfaceHit, light *renderLight) Color {
	base := materialColor(hit.Mat)
	n := hit.Normal
	alt := clampFloat(light.Sun.Altitude, 0, 34) / 34
	sunColor := C(1.0, 0.68, 0.38).Mix(C(1.0, 0.94, 0.84), alt)
	ambient := C(0.175, 0.195, 0.215).
		Scale(0.68 + 0.34*math.Max(n.Y, 0))

	ndl := math.Max(n.Dot(light.Sun.Dir), 0)
	vis := 0.0
	if ndl > 0 && light.Shadows != nil {
		vis = light.Shadows.Visibility(hit.World)
	}
	direct := sunColor.Scale(ndl * vis * 1.32)
	if hit.Mat == matInterior {
		// The 0.30 glazing transmission also applies to transmitted sunlight.
		direct = direct.Scale(0.30)
	}
	out := base.Mul(ambient.Add(direct))

	if hit.Mat == matGround {
		out = applyPaving(out, hit.World)
	}
	if hit.Mat == matLeafA || hit.Mat == matLeafB {
		// Subtle leaf-facet variation avoids flat cardboard crowns.
		facet := 0.92 + 0.10*math.Sin(hit.World.X*2.1+hit.World.Z*1.7)
		out = out.Scale(facet)
	}
	return out
}

func applyPaving(c Color, p Vec3) Color {
	const tile = 0.78
	fx := math.Mod(math.Abs(p.X)+0.0001, tile) / tile
	fz := math.Mod(math.Abs(p.Z)+0.0001, tile) / tile
	edge := math.Min(math.Min(fx, 1-fx), math.Min(fz, 1-fz))
	line := math.Exp(-edge * 110)
	tint := 1.0 - 0.20*line

	tileX := int(math.Floor(p.X / tile))
	tileZ := int(math.Floor(p.Z / tile))
	if (tileX+tileZ)&1 == 1 {
		tint *= 0.985
	}
	// A faint diagonal sheen picks out the paving plane in perspective.
	sheen := 0.012 * math.Sin((p.X+p.Z)*0.55)
	return C(c.R*tint+sheen, c.G*tint+sheen, c.B*tint+sheen)
}

func skyColor(dir Vec3, sun SunPosition) Color {
	up := clampFloat(dir.Y, -1, 1)
	top := C(0.145, 0.165, 0.185)
	horizon := C(0.535, 0.550, 0.545)
	warm := C(0.69, 0.53, 0.36)
	low := 1 - clampFloat(sun.Altitude/14, 0, 1)
	horizon = horizon.Mix(warm, 0.34*low)

	var c Color
	if up >= 0 {
		t := math.Pow(clampFloat(up*2.15, 0, 1), 0.58)
		c = horizon.Mix(top, t)
	} else {
		c = C(0.18, 0.19, 0.19).Mix(C(0.12, 0.13, 0.14), clampFloat(-up*3, 0, 1))
	}

	d := math.Max(0, dir.Dot(sun.Dir))
	if d > 0.025 {
		halo := math.Pow(d, 28) * (0.28 + 0.35*low)
		c = c.Add(warm.Scale(halo))
	}
	if d > 0.9994 && sun.Altitude > -0.8 {
		c = c.Add(C(1.0, 0.82, 0.57).Scale(0.75))
	}
	return c
}

func glassOverlay(hit surfaceHit, behind Color, light *renderLight) Color {
	n := V(0, 0, 1)
	view := light.Camera.Origin.Sub(hit.World).Unit()
	cosView := clampFloat(n.Dot(view), 0, 1)
	fresnel := 0.04 + 0.96*math.Pow(1-cosView, 5)

	reflDir := view.Sub(n.Scale(2 * view.Dot(n)))
	reflection := skyColor(reflDir, light.Sun)
	tint := C(0.39, 0.535, 0.585)

	// Real glazing: 30% of the interior luminance survives; the remainder is
	// tint plus angle-dependent sky reflection. Glass never acts opaque.
	const transmission = 0.30
	out := behind.Scale(transmission)
	out = out.Add(tint.Scale(0.54 - 0.10*fresnel))
	out = out.Add(reflection.Scale(0.09 + 0.20*fresnel))

	vertical := clampFloat((hit.World.Y-0.6)/7.0, 0, 1)
	out = out.Add(C(0.035, 0.048, 0.055).Scale(vertical))

	specAngle := math.Max(0, reflDir.Dot(light.Sun.Dir))
	out = out.Add(C(1.0, 0.83, 0.58).Scale(0.14 * math.Pow(specAngle, 22)))
	return out
}
