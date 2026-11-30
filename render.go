package main

func renderPanel(scene *Scene, minuteOfDay, outW, outH int) *Image {
	const supersample = 2
	w, h := outW*supersample, outH*supersample
	sun := solarPosition(float64(minuteOfDay))
	cam := newCamera(
		V(0, 2.95, 25.5),
		V(-0.82, 4.28, -0.5),
		40.0, w, h,
	)
	shadows := buildShadowSet(scene, sun)
	light := &renderLight{Sun: sun, Shadows: shadows, Camera: cam}

	img := NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dir := cam.rayAt(float64(x)+0.5, float64(y)+0.5).
				Sub(cam.Origin).Unit()
			img.Set(x, y, skyColor(dir, sun))
		}
	}

	depth := make([]float64, w*h)
	rasterizeOpaque(img, depth, cam, scene.Opaque, func(hit surfaceHit) Color {
		return shadeSurface(hit, light)
	})
	rasterizeGlass(img, depth, cam, scene.Glass, func(hit surfaceHit, behind Color) Color {
		return glassOverlay(hit, behind, light)
	})

	small := img.Downsample2x()
	applyPanelFinish(small, minuteOfDay)
	return small
}

func applyPanelFinish(im *Image, minute int) {
	cx := float64(im.W-1) / 2
	cy := float64(im.H-1) / 2
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			dx := (float64(x) - cx) / cx
			dy := (float64(y) - cy) / cy
			r2 := dx*dx + dy*dy
			vignette := 1 - 0.10*r2
			grain := hashNoise(x, y, minute) * 0.010
			im.Set(x, y, im.Get(x, y).Scale(vignette).Add(C(grain, grain, grain)))
		}
	}
}

func hashNoise(x, y, seed int) float64 {
	n := uint32(x*374761393 + y*668265263 + seed*1442695040)
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n%1000)/1000 - 0.5
}
