package main

import "math"

const ss = 3 // supersampling factor for the matte

// Subject holds the person layer: colour, coverage (alpha) and depth.
type Subject struct {
	Color []RGB
	Alpha []float64
	Depth []float64 // valid where Alpha > 0
}

const (
	headCX = 400.0
	headCY = 208.0
	headR  = 44.0
	bodyCX = 400.0
	bodyCY = 405.0
	bodyRX = 105.0
	bodyRY = 145.0
)

// maskCanvas is a supersampled binary matte.
type maskCanvas struct {
	w, h int
	m    []float32
}

func newMask() *maskCanvas {
	return &maskCanvas{w: imgW * ss, h: imgH * ss, m: make([]float32, imgW*ss*imgH*ss)}
}

func (c *maskCanvas) stampDisc(x, y, r float64) {
	x0 := int(x - r - 1)
	x1 := int(x + r + 1)
	y0 := int(y - r - 1)
	y1 := int(y + r + 1)
	for yy := y0; yy <= y1; yy++ {
		if yy < 0 || yy >= c.h {
			continue
		}
		for xx := x0; xx <= x1; xx++ {
			if xx < 0 || xx >= c.w {
				continue
			}
			dx := float64(xx) + 0.5 - x
			dy := float64(yy) + 0.5 - y
			if dx*dx+dy*dy <= r*r {
				c.m[yy*c.w+xx] = 1
			}
		}
	}
}

func (c *maskCanvas) fillEllipse(cx, cy, rx, ry float64) {
	scx, scy := cx*ss, cy*ss
	srx, sry := rx*ss, ry*ss
	x0 := int(scx - srx - 1)
	x1 := int(scx + srx + 1)
	y0 := int(scy - sry - 1)
	y1 := int(scy + sry + 1)
	for yy := y0; yy <= y1; yy++ {
		if yy < 0 || yy >= c.h {
			continue
		}
		for xx := x0; xx <= x1; xx++ {
			if xx < 0 || xx >= c.w {
				continue
			}
			dx := (float64(xx) + 0.5 - scx) / srx
			dy := (float64(yy) + 0.5 - scy) / sry
			if dx*dx+dy*dy <= 1 {
				c.m[yy*c.w+xx] = 1
			}
		}
	}
}

// strokeCurve stamps discs along a quadratic bezier; width is in 1x pixels.
func (c *maskCanvas) strokeCurve(p0, p1, p2 [2]float64, width float64) {
	steps := 160
	r := width * ss / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		mt := 1 - t
		x := mt*mt*p0[0] + 2*mt*t*p1[0] + t*t*p2[0]
		y := mt*mt*p0[1] + 2*mt*t*p1[1] + t*t*p2[1]
		c.stampDisc(x*ss, y*ss, r)
	}
}

// buildMasks rasterises the subject at supersampled resolution as two
// mattes: body (face, neck, torso) and hair (mass, strands, flyaways).
// Hair is drawn as many sub-pixel strands so the downsampled matte keeps
// them as partial coverage instead of a hard cutout.
func buildMasks() (body, hair *maskCanvas) {
	body = newMask()
	hair = newMask()

	// Torso, neck and face.
	body.fillEllipse(bodyCX, bodyCY, bodyRX, bodyRY)
	body.fillEllipse(headCX, headCY+48, 15, 20)
	body.fillEllipse(headCX, headCY+5, headR-3, headR-2)

	// Hair mass: larger than the face and offset up/back so it frames it.
	hair.fillEllipse(headCX, headCY-16, 60, 66)
	hair.fillEllipse(headCX, headCY+30, 52, 55)

	// Long strands falling from the scalp on both sides. Widths of
	// 0.6-1.4 px at 1x resolution become fractional alpha after
	// downsampling.
	for i := 0; i < 320; i++ {
		u := hash2(i, 0, 900)
		v := hash2(i, 1, 900)
		w := hash2(i, 2, 900)
		// Upper semicircle of the scalp (screen y points down).
		ang := math.Pi + 0.35 + (math.Pi-0.7)*u
		sx := headCX + math.Cos(ang)*headR*0.95
		sy := headCY - 6 + math.Sin(ang)*headR*0.95
		side := 1.0
		if math.Cos(ang) < 0 {
			side = -1
		}
		length := 45 + 115*v
		sway := side * (8 + 30*w)
		p0 := [2]float64{sx, sy}
		p1 := [2]float64{sx + sway*0.3, sy + length*0.5}
		p2 := [2]float64{sx + sway, sy + length}
		width := 0.6 + 0.8*hash2(i, 3, 900)
		hair.strokeCurve(p0, p1, p2, width)
	}

	// Short flyaway hairs around the hair mass: these produce the soft,
	// semi-transparent frizz halo at the silhouette.
	for i := 0; i < 260; i++ {
		u := hash2(i, 20, 902)
		v := hash2(i, 21, 902)
		w := hash2(i, 22, 902)
		ang := 2 * math.Pi * u
		rx, ry := 60.0, 66.0
		cy := headCY - 16
		if i%3 == 0 {
			rx, ry = 52, 55
			cy = headCY + 30
		}
		sx := headCX + math.Cos(ang)*rx
		sy := cy + math.Sin(ang)*ry
		length := 6 + 20*v
		p0 := [2]float64{sx, sy}
		p1 := [2]float64{sx + math.Cos(ang)*length*0.6, sy + math.Sin(ang)*length*0.6 + 3}
		p2 := [2]float64{sx + math.Cos(ang)*length + (w-0.5)*8, sy + math.Sin(ang)*length + 6}
		hair.strokeCurve(p0, p1, p2, 0.55)
	}

	// A few thicker locks framing the face.
	for i := 0; i < 14; i++ {
		u := hash2(i, 10, 901)
		side := 1.0
		if i%2 == 0 {
			side = -1
		}
		sx := headCX + side*(headR*0.7+8*u)
		sy := headCY - 24 + 14*u
		p0 := [2]float64{sx, sy}
		p1 := [2]float64{sx + side*12, sy + 55}
		p2 := [2]float64{sx + side*(6+10*u), sy + 110 + 25*u}
		hair.strokeCurve(p0, p1, p2, 2.8)
	}
	return body, hair
}

// downsample box-filters a supersampled matte to per-pixel coverage.
func downsample(m *maskCanvas) []float64 {
	out := make([]float64, imgW*imgH)
	for y := 0; y < imgH; y++ {
		for x := 0; x < imgW; x++ {
			sum := 0.0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					sum += float64(m.m[(y*ss+sy)*m.w+(x*ss+sx)])
				}
			}
			out[y*imgW+x] = sum / float64(ss*ss)
		}
	}
	return out
}

// renderSubject downsamples the mattes and shades the subject. Hair coverage
// blends over the body colour so strands stay visible across the torso.
func renderSubject() *Subject {
	bodyMask, hairMask := buildMasks()
	bodyCov := downsample(bodyMask)
	hairCov := downsample(hairMask)

	s := &Subject{
		Color: make([]RGB, imgW*imgH),
		Alpha: make([]float64, imgW*imgH),
		Depth: make([]float64, imgW*imgH),
	}
	skin := RGB{0.85, 0.62, 0.50}
	hairCol := RGB{0.16, 0.10, 0.07}
	coatTop := RGB{0.10, 0.22, 0.26}
	coatBot := RGB{0.05, 0.10, 0.14}

	for y := 0; y < imgH; y++ {
		for x := 0; x < imgW; x++ {
			i := y*imgW + x
			bc := bodyCov[i]
			hc := hairCov[i]
			// Union of the two coverages.
			a := 1 - (1-bc)*(1-hc)
			s.Alpha[i] = a
			if a == 0 {
				continue
			}

			fx, fy := float64(x), float64(y)
			hdx := (fx - headCX) / headR
			hdy := (fy - headCY) / headR
			headDist := math.Hypot(hdx, hdy)
			bdx := (fx - bodyCX) / bodyRX
			bdy := (fy - bodyCY) / bodyRY
			inBody := bdx*bdx+bdy*bdy <= 1

			var bodyCol RGB
			bodyDepth := personDepth
			switch {
			case headDist <= 1.0 && !inBody:
				// Sphere-shaded face, slightly closer than the torso.
				bodyCol = skin.scale(0.75 + 0.35*clamp(-hdx*0.7-hdy*0.5, -1, 1))
				bodyDepth = personDepth - 0.35 + 0.3*headDist*headDist
			case inBody:
				t := clamp((fy-(bodyCY-bodyRY))/(2*bodyRY), 0, 1)
				bodyCol = coatTop.mix(coatBot, t)
				bodyDepth = personDepth + 0.45*bdx*bdx
			default:
				bodyCol = skin
				bodyDepth = personDepth - 0.2
			}

			// Blend hair over the body by its coverage.
			hairDepth := personDepth - 0.15
			col := bodyCol.mix(hairCol, hc)
			depth := lerp(bodyDepth, hairDepth, hc)

			// Warm rim light from the sun on the right.
			rim := clamp((fx-headCX)/90, 0, 1)
			rim *= clamp(1-headDist*0.4, 0, 1)
			col = col.add(RGB{0.45, 0.28, 0.12}.scale(rim * 0.6))

			s.Color[i] = col
			s.Depth[i] = depth
		}
	}
	return s
}
