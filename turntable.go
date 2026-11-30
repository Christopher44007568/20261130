package main

import (
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"math"
	"os"
)

func vesselHalfWidth(v float64) float64 {
	keys := [...]struct{ v, w float64 }{
		{0.00, 0.79}, {0.04, 0.87}, {0.09, 0.75}, {0.18, 0.72},
		{0.30, 0.82}, {0.48, 0.88}, {0.66, 0.85}, {0.80, 0.76},
		{0.91, 0.69}, {0.98, 0.79}, {1.00, 0.80},
	}
	for i := 1; i < len(keys); i++ {
		if v <= keys[i].v {
			t := (v - keys[i-1].v) / (keys[i].v - keys[i-1].v)
			t = t * t * (3 - 2*t)
			return lerp(keys[i-1].w, keys[i].w, t)
		}
	}
	return keys[len(keys)-1].w
}

func turntableBackground(x, y, w, h int) [3]float64 {
	cx, cy := float64(w)*0.5, float64(h)*0.43
	dx, dy := (float64(x)-cx)/float64(w), (float64(y)-cy)/float64(h)
	r := math.Sqrt(dx*dx + dy*dy)
	glow := math.Exp(-r * r * 5.2)
	floor := math.Exp(-math.Pow((float64(y)-float64(h)*0.88)/58, 2))
	return rgb(
		0.010+0.030*glow+0.012*floor,
		0.014+0.042*glow+0.010*floor,
		0.014+0.037*glow+0.006*floor,
	)
}

func blendRGB(bg, fg [3]float64, a float64) [3]float64 {
	a = clamp01(a)
	return [3]float64{
		lerp(bg[0], fg[0], a),
		lerp(bg[1], fg[1], a),
		lerp(bg[2], fg[2], a),
	}
}

func renderTurntableFrame(g *FieldGrid, frame, frames, w, h int) *image.RGBA {
	img := newCanvas(w, h)
	cx := float64(w) * 0.5
	topY, bottomY := 112.0, 642.0
	bodyH := bottomY - topY
	angle := 2 * math.Pi * float64(frame) / float64(frames)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			bg := turntableBackground(x, y, w, h)
			c := bg
			p := (float64(y) - topY) / bodyH
			if p >= 0 && p <= 1 {
				halfW := vesselHalfWidth(p) * 226
				q := (float64(x) - cx) / halfW
				bodyA := smoothstep(1.012, 0.982, math.Abs(q))
				if bodyA > 0 {
					theta := math.Asin(math.Max(-1, math.Min(1, q)))
					u := wrap01(angle/(2*math.Pi) + theta/(2*math.Pi) + 0.25)
					vv := 0.10 + p*0.82
					s := g.Sample(u, vv)
					tn := g.NormalUV(u, vv, 150)
					geo := vec3{math.Sin(theta), 0.13, math.Cos(theta)}.normalized()
					n := vec3{
						x: tn.x*0.72 + geo.x*0.72,
						y: tn.y*0.72 + geo.y*0.62,
						z: tn.z*0.42 + geo.z*0.78,
					}.normalized()
					metal := toneMap(shade(s, n, false))
					side := 0.62 + 0.38*math.Max(math.Cos(theta), 0)
					for i := range metal {
						metal[i] *= side
					}
					c = blendRGB(c, metal, bodyA)
				}
			}

			rimY := topY + 5
			rx := vesselHalfWidth(0.02) * 226
			ex, ey := (float64(x)-cx)/rx, (float64(y)-rimY)/25
			ed := ex*ex + ey*ey
			if ed < 1.30 {
				ring := smoothstep(1.16, 1.05, ed) * smoothstep(0.70, 0.84, ed)
				if ring > 0 {
					rimC := rgb(0.30, 0.17, 0.055)
					if ed < 0.94 {
						rimC = rgb(0.48, 0.30, 0.105)
					}
					c = mixColor(c, rimC, ring*0.95)
				}
				if ed < 0.76 {
					mouth := rgb(0.018, 0.012, 0.007)
					mouth[0] += 0.025 * (1 - ed/0.76)
					mouthA := smoothstep(0.90, 0.72, ed)
					c = mixColor(c, mouth, mouthA*0.92)
				}
			}

			footGlow := math.Exp(-math.Pow((float64(x)-cx)/145, 2) - math.Pow((float64(y)-660)/18, 2))
			c = addRGB(c, scaleRGB(rgb(0.020, 0.012, 0.005), footGlow))
			vx := (float64(x)/float64(w) - 0.5) * 2
			vy := (float64(y)/float64(h) - 0.5) * 2
			vig := 1 - 0.30*smoothstep(0.75, 1.65, vx*vx+vy*vy)
			for i := range c {
				c[i] *= vig
			}
			setPixel(img, x, y, c)
		}
	}
	return img
}

func writeTurntable(g *FieldGrid) error {
	const w, h, frames = 560, 700, 24
	anim := &gif.GIF{LoopCount: 0}
	first := renderTurntableFrame(g, 0, frames, w, h)
	if err := savePNG("artifacts/turntable_still.png", first); err != nil {
		return err
	}
	for i := 0; i < frames; i++ {
		rgba := first
		if i > 0 {
			rgba = renderTurntableFrame(g, i, frames, w, h)
		}
		pal := image.NewPaletted(rgba.Bounds(), palette.Plan9)
		draw.FloydSteinberg.Draw(pal, pal.Rect, rgba, image.Point{})
		anim.Image = append(anim.Image, pal)
		anim.Delay = append(anim.Delay, 6)
	}
	f, err := os.Create("artifacts/turntable.gif")
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, anim)
}
