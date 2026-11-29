package main

import (
	"image"
	"image/color"
	"math"
)

type sphereCapture struct {
	width, height int
	sphereScale   float64
	pixels        []rgb
}

func renderSphereCapture(env *envMap, size int) *sphereCapture {
	cap := &sphereCapture{
		width:       size,
		height:      size,
		sphereScale: 0.86,
		pixels:      make([]rgb, size*size),
	}
	view := vec3{0, 0, 1}
	const samples = 3
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var accum rgb
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					fx := (float64(px) + (float64(sx)+0.5)/samples) / float64(size)
					fy := (float64(py) + (float64(sy)+0.5)/samples) / float64(size)
					nx := (fx*2 - 1) / cap.sphereScale
					ny := (1 - fy*2) / cap.sphereScale
					r2 := nx*nx + ny*ny
					if r2 >= 1 {
						accum = addRGB(accum, captureBackdrop(nx, ny))
						continue
					}
					n := vec3{nx, ny, math.Sqrt(1 - r2)}
					reflected := sub(mul(n, 2*dot(n, view)), view)
					accum = addRGB(accum, env.sample(reflected))
				}
			}
			cap.pixels[py*size+px] = scaleRGB(accum, 1.0/(samples*samples))
		}
	}
	return cap
}

func captureBackdrop(nx, ny float64) rgb {
	r := math.Sqrt(nx*nx + ny*ny)
	halo := math.Exp(-math.Pow((r-1.15)/0.34, 2))
	base := mixRGB(rgb{0.0035, 0.0040, 0.0050}, rgb{0.013, 0.017, 0.022}, halo)
	base = addRGB(base, scaleRGB(colorCool, 0.0045*math.Exp(-math.Pow((nx+0.55)/0.5, 2)-math.Pow((ny-0.5)/0.7, 2))))
	floorGlow := smoothstep(0.18, 1.0, -ny) * math.Exp(-nx*nx*1.2)
	return addRGB(base, scaleRGB(rgb{0.020, 0.011, 0.005}, floorGlow))
}

func unwrapSphere(cap *sphereCapture, fallback *envMap, width, height int) *envMap {
	env := newEnvMap(width, height)
	view := vec3{0, 0, 1}
	for y := 0; y < height; y++ {
		v := (float64(y) + 0.5) / float64(height)
		for x := 0; x < width; x++ {
			u := (float64(x) + 0.5) / float64(width)
			reflected := dirFromUV(u, v)
			normal := add(reflected, view)
			if length(normal) < 1e-5 {
				env.pixels[y*width+x] = fallback.sample(reflected)
				continue
			}
			normal = normalize(normal)
			r2 := normal.x*normal.x + normal.y*normal.y
			if normal.z < 0.12 || r2 > 0.92 {
				env.pixels[y*width+x] = fallback.sample(reflected)
				continue
			}
			sx := (0.5 + normal.x*cap.sphereScale*0.5) * float64(cap.width)
			sy := (0.5 - normal.y*cap.sphereScale*0.5) * float64(cap.height)
			env.pixels[y*width+x] = cap.sampleLinear(sx-0.5, sy-0.5)
		}
	}
	return env
}

func (c *sphereCapture) sampleLinear(x, y float64) rgb {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := x-float64(x0), y-float64(y0)
	x0 = int(clamp(float64(x0), 0, float64(c.width-1)))
	y0 = int(clamp(float64(y0), 0, float64(c.height-1)))
	x1 := int(clamp(float64(x0+1), 0, float64(c.width-1)))
	y1 := int(clamp(float64(y0+1), 0, float64(c.height-1)))
	top := mixRGB(c.pixels[y0*c.width+x0], c.pixels[y0*c.width+x1], tx)
	bottom := mixRGB(c.pixels[y1*c.width+x0], c.pixels[y1*c.width+x1], tx)
	return mixRGB(top, bottom, ty)
}

func toneMap(c rgb, exposure float64) rgb {
	c = scaleRGB(c, exposure)
	l := luma(c)
	if l <= 1e-10 {
		return colorBlack
	}
	mappedL := l / (1 + l)
	mappedL = math.Pow(mappedL, 0.92)
	out := scaleRGB(c, mappedL/l)
	gray := luma(out)
	out = addRGB(rgb{gray, gray, gray}, scaleRGB(subRGB(out, rgb{gray, gray, gray}), 1.18))

	// Keep every channel below display white while preserving the original
	// chromatic ratios. Colored practicals therefore never become white cards.
	peak := math.Max(out.r, math.Max(out.g, out.b))
	if peak > 0.90 {
		out = scaleRGB(out, 0.90/peak)
	}
	out.r = math.Pow(clamp(out.r, 0, 1), 1/2.2)
	out.g = math.Pow(clamp(out.g, 0, 1), 1/2.2)
	out.b = math.Pow(clamp(out.b, 0, 1), 1/2.2)
	out.r = out.r*0.76 + smoothstep(0, 1, out.r)*0.24
	out.g = out.g*0.76 + smoothstep(0, 1, out.g)*0.24
	out.b = out.b*0.76 + smoothstep(0, 1, out.b)*0.24
	return out
}

func toneMapRGBA(c rgb, exposure, vignette float64) color.RGBA {
	c = toneMap(c, exposure)
	if vignette > 0 {
		c = scaleRGB(c, 1-vignette)
	}
	return color.RGBA{
		R: uint8(math.Round(clamp(c.r, 0, 1) * 255)),
		G: uint8(math.Round(clamp(c.g, 0, 1) * 255)),
		B: uint8(math.Round(clamp(c.b, 0, 1) * 255)),
		A: 255,
	}
}

func renderSpherePreview(cap *sphereCapture, exposure float64) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, cap.width, cap.height))
	cx := float64(cap.width) / 2
	cy := float64(cap.height) / 2
	for y := 0; y < cap.height; y++ {
		for x := 0; x < cap.width; x++ {
			dx := (float64(x) + 0.5 - cx) / cx
			dy := (float64(y) + 0.5 - cy) / cy
			vignette := 0.11 * clamp((dx*dx+dy*dy-0.38)/1.8, 0, 1)
			img.SetRGBA(x, y, toneMapRGBA(cap.pixels[y*cap.width+x], exposure, vignette))
		}
	}
	return img
}

func renderEnvPreview(env *envMap, exposure float64) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, env.width, env.height))
	for y := 0; y < env.height; y++ {
		for x := 0; x < env.width; x++ {
			img.SetRGBA(x, y, toneMapRGBA(env.pixels[y*env.width+x], exposure, 0))
		}
	}
	return img
}

func renderGrayCard(exposure float64) image.Image {
	const w, h = 720, 280
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) - w*0.5) / (w * 0.5)
			dy := (float64(y) - h*0.5) / (h * 0.5)
			bg := rgb{0.006, 0.007, 0.009}
			bg = addRGB(bg, scaleRGB(rgb{0.012, 0.016, 0.021}, math.Exp(-dx*dx*2-dy*dy*1.4)))
			img.SetRGBA(x, y, toneMapRGBA(bg, 1, 0))
		}
	}
	cardRect := image.Rect(56, 34, w-56, h-34)
	fillRoundedRect(img, cardRect, 12, color.RGBA{196, 196, 190, 255})
	inner := cardRect.Inset(20)
	fillRoundedRect(img, inner, 5, color.RGBA{44, 45, 43, 255})

	patch := image.Rect(170, 72, 550, h-72)
	patchColor := toneMapRGBA(rgb{0.18, 0.18, 0.18}, exposure, 0)
	fillRoundedRect(img, patch, 2, patchColor)
	for k := 0; k < 7; k++ {
		x0 := 90 + k*12
		y0 := h - 61
		fillRoundedRect(img, image.Rect(x0, y0, x0+7, y0+24), 1, color.RGBA{uint8(124 + k*8), uint8(124 + k*8), uint8(121 + k*8), 255})
	}
	return img
}

func fillRoundedRect(img *image.RGBA, r image.Rectangle, radius int, c color.RGBA) {
	if radius <= 0 {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				img.SetRGBA(x, y, c)
			}
		}
		return
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cx := math.Max(float64(r.Min.X+radius), math.Min(float64(x)+0.5, float64(r.Max.X-radius)))
			cy := math.Max(float64(r.Min.Y+radius), math.Min(float64(y)+0.5, float64(r.Max.Y-radius)))
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= float64(radius*radius) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}
