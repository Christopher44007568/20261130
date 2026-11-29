package render

import (
	"image/color"
	"math"

	"terrainrelief/internal/mathutil"
	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

var sunLight = Vec3{-0.46, 0.78, 0.42}.Normalize()

func shade(f fragment, tex *satellite.Texture, cam Camera, opt Options) RGB {
	land := terrain.LandnessAt(f.x, f.z)
	if land < 0.5 {
		return oceanColor(f.x, f.z)
	}
	shore := terrain.ShoreDistance(f.x, f.z)
	if shore < 48 {
		foam := 1 - mathutil.Smoothstep(0, 48, shore)
		c := oceanColor(f.x, f.z)
		return mix(c, RGB{0.81, 0.86, 0.82}, 0.55*foam)
	}

	base := satelliteColor(f, tex, cam, opt)
	if opt.Style == ScaleOverlay {
		base = checkerColor(f, base, opt.Projection)
	}
	c := applyLight(base, f)
	if !cam.Orthographic {
		haze := mathutil.Smoothstep(11000, 29000, f.depth) * 0.42
		c = mix(c, RGB{0.61, 0.69, 0.72}, haze)
	}
	return clampColor(c)
}

func satelliteColor(f fragment, tex *satellite.Texture, cam Camera, opt Options) RGB {
	var u, v float64
	if opt.Projection == FlatPlane {
		u, v = terrain.BaseUV(f.plane.X, f.plane.Z)
	} else {
		u, v = f.texU, f.texV
	}
	partition := slopePartition(f.slope)
	lod := textureLOD(f, cam, opt, partition, opt.Projection == Correct)
	c := tex.SamplePartitioned(u, v, lod, partition)
	if c.A < 8 {
		if opt.Projection == FlatPlane {
			c = tex.SamplePartitioned(f.texU, f.texV, lod, partition)
		}
		if c.A < 8 {
			return oceanColor(f.x, f.z)
		}
	}
	return RGB{c.R / 255, c.G / 255, c.B / 255}
}

func textureLOD(f fragment, cam Camera, opt Options, partition int, slopeCorrected bool) int {
	h := float64(opt.Height * opt.SS)
	var worldPerPixel float64
	if cam.Orthographic {
		worldPerPixel = cam.OrthoHeight / h
	} else {
		worldPerPixel = 2 * math.Max(f.depth, 1) * math.Tan(cam.FovY/2) / h
	}
	sec := 1.0
	if slopeCorrected {
		sec = 1 / math.Max(math.Cos(f.slope), 0.18)
	}
	texels := worldPerPixel * sec * satellite.TextureWidth / terrain.WorldWidth
	lod := int(math.Floor(math.Log2(math.Max(texels, 0.55))))
	if lod < 0 {
		lod = 0
	}
	if lod > 4-partition && partition > 0 {
		lod = 4 - partition
	}
	return lod
}

func slopePartition(slope float64) int {
	switch {
	case slope > 0.72:
		return 2
	case slope > 0.36:
		return 1
	default:
		return 0
	}
}

func checkerColor(f fragment, base RGB, projection Projection) RGB {
	const tile = 600.0
	u, v := f.surfaceU/tile, f.surfaceV/tile
	if projection == FlatPlane {
		u, v = f.plane.X/tile, f.plane.Z/tile
	}
	cx, cy := math.Floor(u), math.Floor(v)
	fx, fy := u-cx, v-cy
	cellX, cellY := int64(cx), int64(cy)
	light := RGB{0.89, 0.88, 0.81}
	dark := RGB{0.69, 0.74, 0.70}
	if (cellX+cellY)&1 != 0 {
		light, dark = dark, light
	}
	cell := light
	h := mathutil.Hash01(cellX+137, cellY-41)
	if h > 0.915 {
		cell = mix(cell, RGB{0.80, 0.66, 0.55}, 0.72)
	}
	edge := math.Min(math.Min(fx, 1-fx), math.Min(fy, 1-fy))
	lineWidth := 0.018 + 0.025*mathutil.Clamp01(f.slope)
	line := 1 - mathutil.Smoothstep(lineWidth, lineWidth*2.4, edge)
	cell = mix(cell, RGB{0.43, 0.47, 0.44}, 0.58*line)
	return mix(base, cell, 0.88)
}

func applyLight(c RGB, f fragment) RGB {
	n := Vec3{f.nx, f.ny, f.nz}.Normalize()
	diffuse := math.Max(0, n.Dot(sunLight))
	shadow := mathutil.Clamp01(f.shadow)
	light := 0.39 + 0.63*diffuse*(0.30+0.70*shadow)
	slopeShade := 1 - 0.10*mathutil.Clamp01(f.slope/1.2)
	c = scale(c, light*slopeShade)
	c.R += 0.025 * diffuse
	c.G += 0.016 * diffuse
	return c
}

func oceanColor(x, z float64) RGB {
	shore := terrain.ShoreDistance(x, z)
	offshore := mathutil.Clamp01(-shore / 1800)
	shallow := RGB{0.30, 0.62, 0.67}
	deep := RGB{0.085, 0.30, 0.40}
	c := mix(shallow, deep, mathutil.Smoothstep(0, 0.58, offshore))
	wave := mathutil.FBM(x/420+6.1, z/420-2.4, 3)
	c = add(c, RGB{0.035 * (wave - 0.5), 0.045 * (wave - 0.5), 0.04 * (wave - 0.5)})
	if shore > -130 && shore < 0 {
		foam := 1 - mathutil.Smoothstep(0, 130, -shore)
		c = mix(c, RGB{0.74, 0.82, 0.81}, 0.42*foam)
	}
	return clampColor(c)
}

func colorFromRGB(c RGB) color.RGBA {
	c = clampColor(c)
	return color.RGBA{
		R: uint8(c.R*255 + 0.5),
		G: uint8(c.G*255 + 0.5),
		B: uint8(c.B*255 + 0.5),
		A: 255,
	}
}
