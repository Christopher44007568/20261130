package render

import (
	"math"

	"regtool/internal/geom"
)

// Camera is an orthographic projector. Basis vectors u (screen right),
// v (screen up) and n (view direction, toward the viewer) form an
// orthonormal frame. TopView looks straight down along -Z.
type Camera struct {
	Origin  geom.Vec3
	U, V, N geom.Vec3
	Scale   float64 // world units per pixel (uniform)
}

// NewPerspectiveLike builds an elevated oblique orthographic camera looking
// at target from azimuth/elevation angles.
func NewPerspectiveLike(target geom.Vec3, distance, azimuth, elevation, scale float64) Camera {
	ce := math.Cos(elevation)
	dir := geom.Vec3{
		X: ce * math.Cos(azimuth),
		Y: ce * math.Sin(azimuth),
		Z: math.Sin(elevation),
	}
	n := dir.Normalized()
	up := geom.Vec3{Z: 1}
	u := up.Cross(n).Normalized()
	v := n.Cross(u).Normalized()
	return Camera{
		Origin: target.Add(n.Scale(distance)),
		U:      u,
		V:      v,
		N:      n,
		Scale:  scale,
	}
}

// NewTopView builds a plan-view camera (screen X = world X, screen Y =
// world Y) centered on target.
func NewTopView(target geom.Vec3, distance, scale float64) Camera {
	return Camera{
		Origin: target.Add(geom.Vec3{Z: distance}),
		U:      geom.Vec3{X: 1},
		// Screen-up points toward world -Y so the plan view uses the
		// conventional map orientation (north up) instead of mirroring.
		V:     geom.Vec3{Y: -1},
		N:     geom.Vec3{Z: 1},
		Scale: scale,
	}
}

// Project maps a world point to screen pixels plus a viewer-space depth.
func (cam Camera) Project(p geom.Vec3, w, h int) (x, y int, depth float64) {
	d := p.Sub(cam.Origin)
	sx := d.Dot(cam.U) / cam.Scale
	sy := d.Dot(cam.V) / cam.Scale
	return int(math.Round(float64(w)/2 + sx)),
		int(math.Round(float64(h)/2 + sy)),
		d.Dot(cam.N)
}
