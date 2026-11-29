package render

import (
	"math"

	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

type fragment struct {
	x, y, z    float64
	nx, ny, nz float64
	texU, texV float64
	surfaceU   float64
	surfaceV   float64
	slope      float64
	land       float64
	shadow     float64
	plane      Vec3
	depth      float64
}

func rasterize(
	ter *terrain.Terrain,
	tex *satellite.Texture,
	cam Camera,
	opt Options,
	dst *target,
	verts []projectedVertex,
	plane []Vec3,
) {
	for tri := 0; tri+2 < len(ter.Indices); tri += 3 {
		a := verts[ter.Indices[tri]]
		b := verts[ter.Indices[tri+1]]
		c := verts[ter.Indices[tri+2]]
		if !a.ok || !b.ok || !c.ok {
			continue
		}
		if a.v.Land < 0.5 && b.v.Land < 0.5 && c.v.Land < 0.5 {
			continue
		}
		area := edge(a.sx, a.sy, b.sx, b.sy, c.sx, c.sy)
		if math.Abs(area) < 1e-8 {
			continue
		}
		minX := int(math.Floor(math.Min(a.sx, math.Min(b.sx, c.sx))))
		maxX := int(math.Ceil(math.Max(a.sx, math.Max(b.sx, c.sx))))
		minY := int(math.Floor(math.Min(a.sy, math.Min(b.sy, c.sy))))
		maxY := int(math.Ceil(math.Max(a.sy, math.Max(b.sy, c.sy))))
		minX, maxX = clampInt(minX, 0, dst.width-1), clampInt(maxX, 0, dst.width-1)
		minY, maxY = clampInt(minY, 0, dst.height-1), clampInt(maxY, 0, dst.height-1)
		invA, invB, invC := 1/a.z, 1/b.z, 1/c.z
		for py := minY; py <= maxY; py++ {
			sy := float64(py) + 0.5
			for px := minX; px <= maxX; px++ {
				sx := float64(px) + 0.5
				w0 := edge(b.sx, b.sy, c.sx, c.sy, sx, sy) / area
				w1 := edge(c.sx, c.sy, a.sx, a.sy, sx, sy) / area
				w2 := 1 - w0 - w1
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				idx := py*dst.width + px
				var depth float64
				var f fragment
				if cam.Orthographic {
					depth = w0*a.z + w1*b.z + w2*c.z
					f = interpolate(a.v, b.v, c.v, w0, w1, w2)
				} else {
					invZ := w0*invA + w1*invB + w2*invC
					if invZ <= 1e-12 {
						continue
					}
					depth = 1 / invZ
					p0, p1, p2 := w0*invA/invZ, w1*invB/invZ, w2*invC/invZ
					f = interpolate(a.v, b.v, c.v, p0, p1, p2)
				}
				if depth >= dst.depth[idx] {
					continue
				}
				f.depth = depth
				if opt.Projection == FlatPlane {
					f.plane = plane[idx]
				} else {
					f.plane = Vec3{f.x, 0, f.z}
				}
				dst.depth[idx] = depth
				dst.color[idx] = shade(f, tex, cam, opt)
			}
		}
	}
}

func interpolate(a, b, c terrain.Vertex, wa, wb, wc float64) fragment {
	return fragment{
		x:        wa*a.X + wb*b.X + wc*c.X,
		y:        wa*a.Y + wb*b.Y + wc*c.Y,
		z:        wa*a.Z + wb*b.Z + wc*c.Z,
		nx:       wa*a.NX + wb*b.NX + wc*c.NX,
		ny:       wa*a.NY + wb*b.NY + wc*c.NY,
		nz:       wa*a.NZ + wb*b.NZ + wc*c.NZ,
		texU:     wa*a.TexU + wb*b.TexU + wc*c.TexU,
		texV:     wa*a.TexV + wb*b.TexV + wc*c.TexV,
		surfaceU: wa*a.SurfaceU + wb*b.SurfaceU + wc*c.SurfaceU,
		surfaceV: wa*a.SurfaceV + wb*b.SurfaceV + wc*c.SurfaceV,
		slope:    wa*a.Slope + wb*b.Slope + wc*c.Slope,
		land:     wa*a.Land + wb*b.Land + wc*c.Land,
		shadow:   wa*a.Shadow + wb*b.Shadow + wc*c.Shadow,
	}
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
