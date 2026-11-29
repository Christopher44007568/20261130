package main

import "math"

func buildStudioEnvironment(width, height int) *envMap {
	env := newEnvMap(width, height)
	for y := 0; y < height; y++ {
		v := (float64(y) + 0.5) / float64(height)
		for x := 0; x < width; x++ {
			u := (float64(x) + 0.5) / float64(width)
			d := dirFromUV(u, v)
			env.pixels[y*width+x] = studioRadiance(d)
		}
	}
	return env
}

func studioRadiance(d vec3) rgb {
	horizon := math.Exp(-math.Abs(d.y) * 8.0)
	up := clamp(d.y, 0, 1)
	down := clamp(-d.y, 0, 1)

	ceiling := mixRGB(rgb{0.007, 0.010, 0.016}, rgb{0.022, 0.030, 0.043}, up)
	wall := mixRGB(rgb{0.012, 0.014, 0.018}, rgb{0.028, 0.031, 0.036}, horizon)
	floor := mixRGB(rgb{0.006, 0.006, 0.007}, rgb{0.022, 0.018, 0.014}, math.Pow(1-down, 1.7))

	col := wall
	if d.y >= 0 {
		col = mixRGB(wall, ceiling, smoothstep(0, 1, up))
	} else {
		col = mixRGB(wall, floor, smoothstep(0, 0.62, down))
	}

	// Large architectural panels keep the environment legible in chrome.
	if areaLight(d, 0.04, 0.02, 0.64, 0.34, 0.35) > 0.25 {
		col = scaleRGB(col, 0.76)
	}
	if d.y < -0.04 && areaLight(d, 0.03, -0.43, 0.82, 0.34, 0.4) > 0.2 {
		col = addRGB(col, rgb{0.008, 0.006, 0.004})
	}

	// Key softbox: a warm, broad source with a bright center and a visible
	// diffusion gradient. Its HDR values stay far above display white.
	keyOuter := areaLight(d, -0.82, 0.52, 0.39, 0.255, 0.12)
	keyInner := areaLight(d, -0.82, 0.52, 0.31, 0.195, 0.22)
	keyCore := areaLight(d, -0.82, 0.52, 0.16, 0.10, 0.55)
	if keyOuter > 0 {
		keyTint := mixRGB(colorWarm, rgb{1.0, 0.93, 0.82}, keyCore*0.24)
		keyLevel := 4.4*keyOuter + 4.8*keyInner + 3.8*keyCore
		col = addRGB(col, scaleRGB(keyTint, keyLevel))
		col = addRGB(col, scaleRGB(rgb{0.24, 0.13, 0.055}, keyOuter))
	}

	// Cool strip creates a crisp, colored edge on the prop.
	coolStrip := areaLight(d, 1.12, 0.18, 0.068, 0.64, 0.11)
	coolCore := areaLight(d, 1.12, 0.30, 0.025, 0.43, 0.35)
	if coolStrip > 0 {
		col = addRGB(col, scaleRGB(colorCool, 5.6*coolStrip+3.2*coolCore))
	}

	// Narrow architectural glints give the chrome long, clean reflections.
	leftGlint := areaLight(d, -2.18, 0.03, 0.017, 0.53, 0.2)
	if leftGlint > 0 {
		col = addRGB(col, scaleRGB(rgb{0.37, 0.64, 1.0}, 2.4*leftGlint))
	}
	rightGlint := areaLight(d, 2.02, 0.48, 0.013, 0.38, 0.2)
	if rightGlint > 0 {
		col = addRGB(col, scaleRGB(rgb{1.0, 0.54, 0.22}, 3.1*rightGlint))
	}

	// A narrow rose rim separates the back of the prop from the background.
	rim := areaLight(d, 2.42, 0.18, 0.026, 0.58, 0.15)
	rimCore := areaLight(d, 2.49, 0.06, 0.011, 0.46, 0.28)
	if rim > 0 {
		col = addRGB(col, scaleRGB(colorRose, 3.9*rim+2.8*rimCore))
	}

	// Overhead source with a cool reflected kicker on the upper surfaces.
	topPanel := areaLight(d, 0.12, 1.18, 0.74, 0.16, 0.18)
	topCore := areaLight(d, 0.12, 1.17, 0.46, 0.075, 0.35)
	if topPanel > 0 {
		col = addRGB(col, scaleRGB(rgb{0.70, 0.82, 1.0}, 3.4*topPanel+2.1*topCore))
	}

	// Two practicals add small, high-value accents. They are deliberately
	// tinted so even their hottest pixels retain chromatic detail.
	practicalA := radialLight(d, dirFromUV(0.69, 0.35), 0.031, 0.58)
	if practicalA > 0 {
		col = addRGB(col, scaleRGB(rgb{1.0, 0.69, 0.30}, 19*practicalA))
	}
	practicalB := radialLight(d, dirFromUV(0.30, 0.41), 0.021, 0.5)
	if practicalB > 0 {
		col = addRGB(col, scaleRGB(rgb{0.38, 0.72, 1.0}, 12*practicalB))
	}

	// Warm floor bounce and a low horizon line anchor the sphere in space.
	bounce := areaLight(d, -0.16, -0.24, 0.82, 0.13, 0.72)
	if bounce > 0 {
		col = addRGB(col, scaleRGB(rgb{0.095, 0.048, 0.021}, bounce))
	}
	horizonLine := math.Exp(-math.Pow((d.y+0.055)/0.018, 2))
	col = addRGB(col, scaleRGB(rgb{0.025, 0.038, 0.052}, horizonLine))

	// Slight atmospheric veil prevents the darkest values from collapsing.
	col = addRGB(col, rgb{0.0012, 0.0015, 0.0020})
	return col
}

func grayCardValue(env *envMap) float64 {
	normal := vec3{0, 0, 1}
	var irradiance float64
	for y := 0; y < env.height; y++ {
		v := (float64(y) + 0.5) / float64(env.height)
		lat := (0.5 - v) * math.Pi
		solidAngle := (2 * math.Pi / float64(env.width)) * (math.Pi / float64(env.height)) * math.Cos(lat)
		for x := 0; x < env.width; x++ {
			u := (float64(x) + 0.5) / float64(env.width)
			d := dirFromUV(u, v)
			cosTheta := math.Max(0, dot(d, normal))
			irradiance += luma(env.pixels[y*env.width+x]) * cosTheta * solidAngle
		}
	}
	return 0.18 * irradiance / math.Pi
}
