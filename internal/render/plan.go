package render

import (
	"image"
	"image/color"
	"math"

	"rooftop-hydrology/internal/garden"

	xdraw "golang.org/x/image/draw"
)

const (
	PlanW      = 1110
	PlanH      = 800
	PlanSuper  = 2
	planPixW   = PlanW * PlanSuper
	planPixH   = PlanH * PlanSuper
	planScaleX = float64(planPixW) / garden.WorldW
	planScaleY = float64(planPixH) / garden.WorldH
)

func RenderPlanBase(l garden.Layout, f *garden.Field) *image.RGBA {
	hi := image.NewRGBA(image.Rect(0, 0, planPixW, planPixH))
	for py := 0; py < planPixH; py++ {
		wy := (float64(py) + 0.5) / planScaleY
		for px := 0; px < planPixW; px++ {
			wx := (float64(px) + 0.5) / planScaleX
			hi.SetRGBA(px, py, basePixel(l, f, wx, wy))
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, PlanW, PlanH))
	xdraw.CatmullRom.Scale(out, out.Bounds(), hi, hi.Bounds(), xdraw.Over, nil)
	return out
}

func basePixel(l garden.Layout, f *garden.Field, x, y float64) color.RGBA {
	if x < 0 || y < 0 || x >= garden.WorldW || y >= garden.WorldH {
		return color.RGBA{}
	}
	surface := l.SurfaceAt(x, y)
	if surface == garden.SurfaceParapet {
		return parapetPixel(l, f, x, y)
	}

	var c color.RGBA
	switch surface {
	case garden.SurfacePlanting:
		c = plantingPixel(l, x, y)
	case garden.SurfaceGravel:
		c = gravelPixel(x, y)
	case garden.SurfaceDrain:
		c = drainPixel(l, x, y)
	default:
		c = pavingPixel(x, y)
	}

	if surface != garden.SurfacePlanting && !l.DrainAt(x, y) {
		c = shadeColor(c, hillshade(f, x, y))
		c = contourPixel(f, x, y, c)
	}
	if l.TreeShadowAt(x, y) && !insideCanopy(l, x, y) {
		tint := color.RGBA{R: 37, G: 54, B: 47, A: 255}
		c = blendRGBA(c, tint, 0.24)
	}
	return c
}

func insideCanopy(l garden.Layout, x, y float64) bool {
	for _, t := range l.Trees {
		dx := (x - t.X) / t.Radius
		dy := (y - t.Y) / t.Radius
		if dx*dx+dy*dy < 1.02 {
			return true
		}
	}
	return false
}

func parapetPixel(l garden.Layout, f *garden.Field, x, y float64) color.RGBA {
	inner := 0.5
	edge := math.Min(math.Min(x, garden.WorldW-x), math.Min(y, garden.WorldH-y))
	base := color.RGBA{R: 65, G: 73, B: 70, A: 255}
	if edge < 0.08 {
		base = color.RGBA{R: 50, G: 57, B: 55, A: 255}
	}
	if edge > inner-0.13 && edge < inner-0.015 {
		base = color.RGBA{R: 207, G: 198, B: 176, A: 255}
	}
	if edge > inner-0.02 {
		base = color.RGBA{R: 229, G: 219, B: 192, A: 255}
	}
	joint := math.Mod(x*0.82+y*0.12, 1.0)
	if joint < 0.035 || joint > 0.965 {
		base = blendRGBA(base, color.RGBA{R: 43, G: 48, B: 46, A: 255}, 0.38)
	}
	n := hash2(x*7.1, y*7.1, 9)
	return shadeColor(base, 0.96+0.07*n)
}

func pavingPixel(x, y float64) color.RGBA {
	tileW, tileH := 1.18, 0.76
	row := math.Floor(y / tileH)
	offset := 0.0
	if int(row)&1 != 0 {
		offset = tileW * 0.5
	}
	col := math.Floor((x + offset) / tileW)
	fx := math.Mod(x+offset, tileW)
	fy := math.Mod(y, tileH)
	mortar := fx < 0.035 || fy < 0.032

	h := hash2(col, row, 17)
	base := mixRGBA(
		color.RGBA{R: 218, G: 205, B: 178, A: 255},
		color.RGBA{R: 199, G: 185, B: 158, A: 255},
		h,
	)
	fleck := hash2(x*46, y*46, 21)
	if fleck > 0.78 {
		base = shadeColor(base, 0.92)
	} else if fleck < 0.15 {
		base = shadeColor(base, 1.045)
	}
	if mortar {
		base = color.RGBA{R: 168, G: 157, B: 137, A: 255}
	}
	return base
}

func gravelPixel(x, y float64) color.RGBA {
	base := color.RGBA{R: 177, G: 168, B: 147, A: 255}
	h := hash2(math.Floor(x*9), math.Floor(y*9), 29)
	if h > 0.62 {
		base = mixRGBA(base, color.RGBA{R: 126, G: 121, B: 108, A: 255}, 0.42)
	} else if h < 0.18 {
		base = mixRGBA(base, color.RGBA{R: 221, G: 210, B: 185, A: 255}, 0.40)
	}
	n := hash2(x*61, y*61, 31)
	return shadeColor(base, 0.96+0.08*n)
}

func drainPixel(l garden.Layout, x, y float64) color.RGBA {
	base := color.RGBA{R: 64, G: 76, B: 76, A: 255}
	slot := math.Mod(x*4.15+y*4.15, 1.0)
	if l.BranchA.Contains(x, y) || l.BranchB.Contains(x, y) {
		slot = math.Mod(y*4.0, 1.0)
	}
	if slot < 0.16 {
		base = color.RGBA{R: 31, G: 42, B: 44, A: 255}
	}
	if l.OutletAt(x, y) {
		r := math.Hypot(x-l.Outlets[0].X, y-l.Outlets[0].Y)
		if len(l.Outlets) > 1 {
			r = math.Min(r, math.Hypot(x-l.Outlets[1].X, y-l.Outlets[1].Y))
		}
		ring := math.Mod(r*15, 1.0)
		if ring < 0.24 {
			base = color.RGBA{R: 25, G: 34, B: 37, A: 255}
		}
	}
	return shadingEdge(base, x, y)
}

func shadingEdge(c color.RGBA, x, y float64) color.RGBA {
	n := hash2(x*33, y*33, 4)
	return shadeColor(c, 0.92+0.12*n)
}

func plantingPixel(l garden.Layout, x, y float64) color.RGBA {
	soil := color.RGBA{R: 92, G: 92, B: 63, A: 255}
	n := hash2(x*18, y*18, 37)
	soil = mixRGBA(soil, color.RGBA{R: 58, G: 65, B: 48, A: 255}, 0.32*n)

	bed, _ := l.BedAt(x, y)
	edge := bed.SDF(x, y)
	if edge > -0.14 {
		soil = blendRGBA(soil, color.RGBA{R: 190, G: 182, B: 158, A: 255}, 0.55)
	}
	if edge > -0.25 && edge < -0.14 {
		soil = shadeColor(soil, 1.10)
	}

	leaf := hash2(x*38, y*38, 41)
	ground := color.RGBA{R: 82, G: 112, B: 61, A: 255}
	if leaf > 0.73 {
		soil = mixRGBA(soil, ground, 0.42)
	} else if leaf < 0.18 {
		soil = mixRGBA(soil, color.RGBA{R: 139, G: 127, B: 84, A: 255}, 0.24)
	}

	best := -1.0
	var canopy color.RGBA
	for _, t := range l.Trees {
		dx := (x - t.X) / t.Radius
		dy := (y - t.Y) / t.Radius
		rr := math.Hypot(dx, dy)
		warp := 0.075*math.Sin(6.2*x+float64(t.Seed)) + 0.055*math.Cos(5.4*y-float64(t.Seed)*0.7)
		rr += warp
		if rr < 1 && 1-rr > best {
			best = 1 - rr
			spread := 0.5 + 0.5*math.Cos((dx*0.8+dy*0.6)*5.5)
			light := 0.5 + 0.5*n
			greenA := color.RGBA{R: 55, G: 105, B: 59, A: 255}
			greenB := color.RGBA{R: 91, G: 143, B: 75, A: 255}
			canopy = mixRGBA(greenA, greenB, 0.34+0.44*spread*light)
			if rr > 0.84 {
				canopy = shadeColor(canopy, 0.79)
			}
			if rr < 0.22 {
				canopy = mixRGBA(canopy, color.RGBA{R: 124, G: 166, B: 92, A: 255}, 0.24)
			}
		}
	}
	if best >= 0 {
		vein := math.Mod(math.Atan2(y, x)*8+math.Hypot(x, y)*2.2, 1)
		if vein < 0.025 && best > 0.08 {
			canopy = shadeColor(canopy, 0.86)
		}
		soil = canopy
	}
	return soil
}

func hillshade(f *garden.Field, x, y float64) float64 {
	const e = 0.15
	zL := f.Sample(f.Z, x-e, y)
	zR := f.Sample(f.Z, x+e, y)
	zU := f.Sample(f.Z, x, y-e)
	zD := f.Sample(f.Z, x, y+e)
	gx := (zR - zL) / (2 * e * 1000)
	gy := (zD - zU) / (2 * e * 1000)
	light := (-gx*0.56 - gy*0.48 + 0.92) / math.Sqrt(gx*gx+gy*gy+0.85)
	return 0.88 + 0.16*clamp01(light)
}

func contourPixel(f *garden.Field, x, y float64, base color.RGBA) color.RGBA {
	z := f.Sample(f.Z, x, y)
	q := z / 12
	frac := q - math.Floor(q)
	near := math.Min(frac, 1-frac)
	if near < 0.035 {
		c := color.RGBA{R: 91, G: 78, B: 55, A: 255}
		alpha := 0.28
		if int(math.Abs(math.Floor(q)))%5 == 0 {
			alpha = 0.44
		}
		return blendRGBA(base, c, alpha)
	}
	return base
}

func OverlayWater(base *image.RGBA, l garden.Layout, f *garden.Field, result garden.HydroResult, heavy bool) *image.RGBA {
	out := image.NewRGBA(base.Bounds())
	copy(out.Pix, base.Pix)
	display := SmoothWater(f, result.Water)
	for py := 0; py < PlanH; py++ {
		y := (float64(py) + 0.5) / (float64(PlanH) / garden.WorldH)
		for px := 0; px < PlanW; px++ {
			x := (float64(px) + 0.5) / (float64(PlanW) / garden.WorldW)
			if x < l.Parapet || y < l.Parapet || x > garden.WorldW-l.Parapet || y > garden.WorldH-l.Parapet {
				continue
			}
			depth := f.Sample(display, x, y)
			if depth < 2.0 {
				continue
			}
			t := clamp01((depth - 2.0) / 36)
			water := mixRGBA(
				color.RGBA{R: 74, G: 167, B: 187, A: 255},
				color.RGBA{R: 21, G: 76, B: 128, A: 255},
				t,
			)
			alpha := 0.16 + 0.40*math.Sqrt(t)
			if l.SurfaceAt(x, y) == garden.SurfacePlanting {
				alpha *= 0.78
			}
			ripple := 0.015 * math.Sin(x*0.84+y*1.17) * clamp01((depth-5)/24)
			alpha = clamp01(alpha + ripple)

			edge := waterEdgeDepth(f, display, x, y, depth)
			if edge {
				water = color.RGBA{R: 13, G: 65, B: 105, A: 255}
				alpha = 0.58
			}
			i := out.PixOffset(px, py)
			c := color.RGBA{out.Pix[i], out.Pix[i+1], out.Pix[i+2], 255}
			out.SetRGBA(px, py, blendRGBA(c, water, alpha))
		}
	}
	return out
}

func waterEdgeDepth(f *garden.Field, water []float64, x, y, depth float64) bool {
	if depth < 4.0 {
		return false
	}
	const e = 0.10
	a := f.Sample(water, x-e, y)
	b := f.Sample(water, x+e, y)
	c := f.Sample(water, x, y-e)
	d := f.Sample(water, x, y+e)
	lo := math.Min(math.Min(a, b), math.Min(c, d))
	return lo < 1.25 && depth > 4.8
}

func SmoothWater(f *garden.Field, water []float64) []float64 {
	cur := append([]float64(nil), water...)
	next := make([]float64, len(cur))
	for pass := 0; pass < 2; pass++ {
		for iy := 1; iy < f.NY-1; iy++ {
			for ix := 1; ix < f.NX-1; ix++ {
				i := iy*f.NX + ix
				if !f.Inside[i] {
					next[i] = 0
					continue
				}
				sum := 4 * cur[i]
				weight := 4.0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if dx == 0 && dy == 0 {
							continue
						}
						j := (iy+dy)*f.NX + (ix + dx)
						w := 1.0
						if dx != 0 && dy != 0 {
							w = 0.55
						}
						sum += cur[j] * w
						weight += w
					}
				}
				next[i] = sum / weight
			}
		}
		cur, next = next, cur
	}
	return cur
}
