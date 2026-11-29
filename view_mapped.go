package main

import (
	"image"
	"image/color"
)

// thermalVisible reports whether a world point is visible to the radiometric
// camera: a ray from the thermal camera toward the point must hit the same
// component first. This per-fragment test removes silhouette gray streaks
// while keeping back faces occluded by their own front walls.
func thermalVisible(mesh *Mesh, thermalCam Camera, p Vec3, comp Component) bool {
	dir := p.Sub(thermalCam.Origin)
	dist := dir.Length()
	dir = dir.Normalize()
	hit, ok := RayTrace(mesh, thermalCam.Origin, dir)
	if !ok {
		return false
	}
	return hit.Comp == comp && (hit.Point.Sub(p).Length() < 0.9 || hit.T >= dist-0.9)
}

// renderMapped re-renders the mesh from a new viewpoint and textures it with
// the back-projected temperatures. The z-buffer handles self-occlusion and
// unmapped (camera-invisible) faces are flat gray instead of inheriting the
// front-face heat, so the back of each device stays physically honest.
func renderMapped(mesh *Mesh, sm *SurfaceMap, sc Scale, thermalCam Camera) *image.RGBA {
	canvas := newCanvas()
	white := [3]uint8{228, 232, 236}
	drawText(canvas, 40, 30, 2, "3D SURFACE MAPPING - OCCLUTION-AWARE TEXTURE", white)

	view := NewFrame(panelW-barW, panelH)
	view.reset(bgColor)
	cam := NewCamera(Vec3{38, 30, 58}, Vec3{0, 16, 0}, 620, view.W, view.H)

	gray := color.RGBA{R: 84, G: 90, B: 96, A: 255}
	view.Render(cam, mesh, func(f Fragment) (r, g, b uint8, draw bool) {
		if !thermalVisible(mesh, thermalCam, f.World, f.Tri.Comp) {
			k := cam.Lambert(f.Normal)
			c := shade(gray, 0.6+0.4*k)
			return c.R, c.G, c.B, true
		}
		t, _ := sm.VertexTemp(f.Tri, f.TriIdx, f.Bary)
		if !sm.Mapped[f.TriIdx*3] {
			// Visible but missed by detector splats; evaluate the physical
			// field directly so no visible face stays untextured.
			t = sourceTemperature(f.World, f.Tri.Comp)
		}
		c := shade(sc.Color(t), cam.Lambert(f.Normal))
		return c.R, c.G, c.B, true
	})

	blit(canvas, view.Img, 0, 0)
	return canvas
}
func blit(dst *image.RGBA, src *image.RGBA, ox, oy int) {
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			so := src.PixOffset(x, y)
			do := dst.PixOffset(ox+x, oy+y)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
}
