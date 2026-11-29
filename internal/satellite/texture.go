package satellite

import (
	"image"
	"image/color"
	"math"

	"terrainrelief/internal/mathutil"
	"terrainrelief/internal/terrain"
)

const (
	TextureWidth  = 1200
	TextureHeight = 800
)

type Texture struct {
	Levels []*image.RGBA
}

func Generate() *Texture {
	base := image.NewRGBA(image.Rect(0, 0, TextureWidth, TextureHeight))
	for py := 0; py < TextureHeight; py++ {
		lat := terrain.LatMax - (float64(py)+0.5)/TextureHeight*(terrain.LatMax-terrain.LatMin)
		for px := 0; px < TextureWidth; px++ {
			lon := terrain.LonMin + (float64(px)+0.5)/TextureWidth*(terrain.LonMax-terrain.LonMin)
			x, z := terrain.WorldFromGeo(lon, lat)
			land := terrain.LandnessAt(x, z)
			if land < 0.5 {
				base.SetRGBA(px, py, color.RGBA{})
				continue
			}
			r, g, b := landColor(x, z, land)
			alpha := uint8(mathutil.Clamp01((land-0.50)/0.045) * 255)
			base.SetRGBA(px, py, color.RGBA{r, g, b, alpha})
		}
	}
	t := &Texture{Levels: []*image.RGBA{base}}
	for len(t.Levels[len(t.Levels)-1].Pix) > 0 && t.Levels[len(t.Levels)-1].Bounds().Dx() > 24 {
		t.Levels = append(t.Levels, downsample(t.Levels[len(t.Levels)-1]))
	}
	return t
}

func landColor(x, z, land float64) (uint8, uint8, uint8) {
	nx, nz := terrain.Normalized(x, z)
	n1 := mathutil.FBM(x/1700+2.9, z/1700-1.6, 5)
	n2 := mathutil.FBM(x/430-4.1, z/430+3.7, 4)
	n3 := mathutil.FBM(x/135+8.4, z/135-5.3, 3)
	moisture := mathutil.FBM(x/2800+9.2, z/2800+4.4, 3)

	forest := [3]float64{51, 78, 55}
	scrub := [3]float64{91, 113, 69}
	meadow := [3]float64{119, 137, 87}
	dry := [3]float64{157, 150, 105}
	rock := [3]float64{121, 118, 101}

	c := mathutil.Mix(meadow, dry, mathutil.Smoothstep(0.46, 0.73, n1))
	c = mathutil.Mix(c, scrub, mathutil.Smoothstep(0.58, 0.82, moisture)*0.66)
	c = mathutil.Mix(c, forest, mathutil.Smoothstep(0.62, 0.78, n2)*0.52)
	high := mathutil.Smoothstep(560, 1180, terrain.ElevationAt(x, z))
	c = mathutil.Mix(c, rock, high*0.32)

	fieldU := (x + 0.25*z) / 455
	fieldV := (z - 0.12*x) / 355
	fieldCellX := int64(math.Floor(fieldU))
	fieldCellZ := int64(math.Floor(fieldV))
	if mathutil.Hash01(fieldCellX, fieldCellZ) > 0.54 {
		palette := [5][3]float64{
			{137, 139, 92}, {168, 156, 112}, {104, 125, 81},
			{150, 137, 106}, {121, 133, 88},
		}
		idx := int(mathutil.Hash2(fieldCellX+71, fieldCellZ-23) % 5)
		c = mathutil.Mix(c, palette[idx], 0.28+0.25*n3)
	}
	border := math.Min(
		math.Min(fieldU-math.Floor(fieldU), math.Ceil(fieldU)-fieldU),
		math.Min(fieldV-math.Floor(fieldV), math.Ceil(fieldV)-fieldV),
	)
	if border < 0.045 {
		c = mathutil.Mix(c, [3]float64{82, 98, 66}, 0.20)
	}
	rows := 0.5 + 0.5*math.Sin((x*0.71-z*0.23)/36)
	c = mathutil.Mix(c, [3]float64{88, 108, 68}, 0.045*rows*mathutil.Smoothstep(0.2, 0.45, n2))

	ripple := 0.5 + 0.5*math.Sin((x*0.42+z*0.13)/28+n3*2.4)
	c[0] += 5 * (ripple - 0.5)
	c[1] += 7 * (ripple - 0.5)
	c[2] += 4 * (ripple - 0.5)
	grain := (mathutil.Hash01(int64(math.Floor(x*0.6)), int64(math.Floor(z*0.6))) - 0.5) * 10
	c[0] += grain
	c[1] += grain
	c[2] += grain

	c = mixRoads(c, nx, nz, x)
	c = mixRiver(c, nx, nz, x)

	beach := 1 - mathutil.Smoothstep(0.51, 0.66, land)
	sand := [3]float64{185, 178, 139}
	c = mathutil.Mix(c, sand, beach*0.72)
	return clampByte(c[0]), clampByte(c[1]), clampByte(c[2])
}

func mixRoads(c [3]float64, nx, nz, x float64) [3]float64 {
	roadA := -0.55 + 0.075*math.Sin(4.2*nz+0.28) + 0.10*nz
	roadB := 0.46 + 0.11*math.Sin(3.1*nz-0.74) - 0.065*nz
	dA := math.Abs(nx-roadA) * (terrain.WorldWidth / 2)
	dB := math.Abs(nx-roadB) * (terrain.WorldWidth / 2)
	d := math.Min(dA, dB)
	if d < 26 {
		w := 1 - mathutil.Smoothstep(9, 25, d)
		asphalt := [3]float64{196, 187, 151}
		c = mathutil.Mix(c, asphalt, 0.72*w)
	}
	if math.Abs(x) < 15 && math.Abs(nz) < 0.30 {
		bridge := [3]float64{181, 174, 141}
		c = mathutil.Mix(c, bridge, 0.68)
	}
	return c
}

func mixRiver(c [3]float64, nx, nz, x float64) [3]float64 {
	cx := terrain.CanyonCenter(nz) * (terrain.WorldWidth / 2)
	d := math.Abs(x - cx)
	if d < 78 {
		edge := [3]float64{147, 143, 111}
		c = mathutil.Mix(c, edge, 0.65*(1-mathutil.Smoothstep(34, 78, d)))
	}
	if d < 37 {
		w := 1 - mathutil.Smoothstep(17, 37, d)
		water := [3]float64{63, 119, 133}
		deep := [3]float64{47, 94, 109}
		c = mathutil.Mix(c, mathutil.Mix(water, deep, w*0.45), 0.85*w)
	}
	return c
}

func clampByte(v float64) uint8 {
	return uint8(mathutil.Clamp(v, 0, 255))
}
