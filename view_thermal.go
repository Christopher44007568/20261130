package main

import (
	"image"
)

const (
	thermalW = 320
	thermalH = 240
	thermalF = 190.0
)

// renderThermal simulates the radiometric camera: every detector pixel casts
// an inverse-projection ray, the first hit wins (occlusion), and the hit
// surface's physical temperature is encoded through the shared color scale.
func renderThermal(cam Camera, mesh *Mesh, sc Scale, rng *gaussian) (*image.RGBA, *SurfaceMap) {
	img := image.NewRGBA(image.Rect(0, 0, cam.W, cam.H))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = bgR
		img.Pix[i+1] = bgG
		img.Pix[i+2] = bgB
		img.Pix[i+3] = 255
	}

	sm := NewSurfaceMap(len(mesh.Tris) * 3)
	sm.MinC, sm.MaxC = 1e9, -1e9

	// Sub-pixel samples give dense surface coverage so fine mesh vertices do
	// not fall between detector rays and appear as gray splat gaps later.
	jit := [9][2]float64{
		{1.0 / 6, 1.0 / 6}, {0.5, 1.0 / 6}, {5.0 / 6, 1.0 / 6},
		{1.0 / 6, 0.5}, {0.5, 0.5}, {5.0 / 6, 0.5},
		{1.0 / 6, 5.0 / 6}, {0.5, 5.0 / 6}, {5.0 / 6, 5.0 / 6},
	}
	for py := 0; py < cam.H; py++ {
		for px := 0; px < cam.W; px++ {
			var pixelColor [3]uint8
			colored := false
			for s := 0; s < 9; s++ {
				origin, dir := cam.rayAt(
					float64(px)+jit[s][0], float64(py)+jit[s][1])
				hit, ok := RayTrace(mesh, origin, dir)
				if !ok {
					continue
				}
				sm.HitPixels++
				tri := &mesh.Tris[hit.TriIdx]
				if tri.N.Dot(dir) > 0 {
					sm.BackHits++
				}
				t := MeasureAt(hit.Point, hit.Comp, rng)
				sm.RecordHit(hit.Point, t, hit.Comp)
				if t < sm.MinC {
					sm.MinC = t
				}
				if t > sm.MaxC {
					sm.MaxC = t
				}
				base := hit.TriIdx * 3
				// Any occluding triangle is camera-visible by definition, so
				// all of its vertices belong to the measured surface. This
				// prevents streaks where a ray skims past a vertex.
				for k := 0; k < 3; k++ {
					idx := base + k
					sm.Mapped[idx] = true
				}
				for k := 0; k < 3; k++ {
					w := hit.Bary[k]
					idx := base + k
					sm.Temp[idx] += t * w
					sm.Weight[idx] += w
				}
				if !colored {
					c := sc.Color(t)
					pixelColor = [3]uint8{c.R, c.G, c.B}
					colored = true
				}
			}
			if colored {
				o := img.PixOffset(px, py)
				img.Pix[o], img.Pix[o+1], img.Pix[o+2] = pixelColor[0], pixelColor[1], pixelColor[2]
				img.Pix[o+3] = 255
			}
		}
	}
	for i := range sm.Temp {
		if sm.Weight[i] > 0 {
			sm.Temp[i] /= sm.Weight[i]
		}
	}
	return img, sm
}

// upscaleNearest enlarges the raw detector image without inventing data.
func upscaleNearest(src *image.RGBA, factor, dstW, dstH int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := y * src.Bounds().Dy() / dstH
		for x := 0; x < dstW; x++ {
			sx := x * src.Bounds().Dx() / dstW
			so := src.PixOffset(sx, sy)
			do := dst.PixOffset(x, y)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
	return dst
}

func composeThermal(raw *image.RGBA) *image.RGBA {
	canvas := newCanvas()
	white := [3]uint8{228, 232, 236}
	drawText(canvas, 40, 30, 2, "THERMAL ORIGINAL - RAY BACK-PROJECTION", white)

	factor := 3
	dw, dh := thermalW*factor, thermalH*factor
	ox, oy := 40+(panelW-barW-40-dw)/2, 90+(panelH-100-dh)/2
	big := upscaleNearest(raw, factor, dw, dh)
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			so := big.PixOffset(x, y)
			do := canvas.PixOffset(ox+x, oy+y)
			copy(canvas.Pix[do:do+4], big.Pix[so:so+4])
		}
	}
	return canvas
}
