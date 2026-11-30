package main

import "math"

type clipVertex struct {
	World Vec3
	View  Vec3
}

type screenVertex struct {
	X, Y  float64
	InvZ  float64
	World Vec3
}

type screenTriangle struct {
	V   [3]screenVertex
	N   Vec3
	Mat Material
}

type surfaceHit struct {
	World  Vec3
	Normal Vec3
	Mat    Material
}

func rasterizeOpaque(
	img *Image, depth []float64, cam Camera, tris []Triangle,
	shade func(surfaceHit) Color,
) {
	for _, tri := range tris {
		for _, st := range clipAndProject(cam, tri) {
			rasterOpaqueTri(img, depth, st, shade, nil)
		}
	}
}

func rasterizeGlass(
	img *Image, depth []float64, cam Camera, tris []Triangle,
	overlay func(surfaceHit, Color) Color,
) {
	for _, tri := range tris {
		for _, st := range clipAndProject(cam, tri) {
			rasterOpaqueTri(img, depth, st, nil, overlay)
		}
	}
}

func rasterOpaqueTri(
	img *Image, depth []float64, tri screenTriangle,
	shade func(surfaceHit) Color,
	overlay func(surfaceHit, Color) Color,
) {
	a, b, c := tri.V[0], tri.V[1], tri.V[2]
	area := edge2(a.X, a.Y, b.X, b.Y, c.X, c.Y)
	if math.Abs(area) < 1e-8 {
		return
	}
	minX := maxInt(0, int(math.Floor(math.Min(a.X, math.Min(b.X, c.X)))))
	maxX := minInt(img.W-1, int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X)))))
	minY := maxInt(0, int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y)))))
	maxY := minInt(img.H-1, int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y)))))

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge2(b.X, b.Y, c.X, c.Y, px, py) / area
			w1 := edge2(c.X, c.Y, a.X, a.Y, px, py) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
				continue
			}
			invZ := w0*a.InvZ + w1*b.InvZ + w2*c.InvZ
			idx := y*img.W + x
			if invZ <= depth[idx]+1e-9 {
				continue
			}
			world := weightedWorld(a, b, c, w0, w1, w2, invZ)
			hit := surfaceHit{World: world, Normal: tri.N, Mat: tri.Mat}
			var col Color
			if overlay != nil {
				col = overlay(hit, img.Get(x, y))
			} else {
				col = shade(hit)
			}
			img.Set(x, y, col)
			depth[idx] = invZ
		}
	}
}

func weightedWorld(a, b, c screenVertex, w0, w1, w2, invZ float64) Vec3 {
	if math.Abs(invZ) < 1e-12 {
		return a.World
	}
	return V(
		(w0*a.InvZ*a.World.X+w1*b.InvZ*b.World.X+w2*c.InvZ*c.World.X)/invZ,
		(w0*a.InvZ*a.World.Y+w1*b.InvZ*b.World.Y+w2*c.InvZ*c.World.Y)/invZ,
		(w0*a.InvZ*a.World.Z+w1*b.InvZ*b.World.Z+w2*c.InvZ*c.World.Z)/invZ,
	)
}

func edge2(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func clipAndProject(cam Camera, tri Triangle) []screenTriangle {
	input := [3]clipVertex{
		{World: tri.A, View: cam.viewPoint(tri.A)},
		{World: tri.B, View: cam.viewPoint(tri.B)},
		{World: tri.C, View: cam.viewPoint(tri.C)},
	}
	const near = 0.09
	poly := make([]clipVertex, 0, 4)
	for i := 0; i < 3; i++ {
		cur := input[i]
		next := input[(i+1)%3]
		curIn := cur.View.Z >= near
		nextIn := next.View.Z >= near
		if curIn {
			poly = append(poly, cur)
		}
		if curIn != nextIn {
			t := (near - cur.View.Z) / (next.View.Z - cur.View.Z)
			poly = append(poly, clipVertex{
				World: mix(cur.World, next.World, t),
				View:  mix(cur.View, next.View, t),
			})
		}
	}
	if len(poly) < 3 {
		return nil
	}

	screen := make([]screenVertex, len(poly))
	for i, p := range poly {
		px, py := cam.projectView(p.View)
		screen[i] = screenVertex{
			X: px, Y: py, InvZ: 1 / p.View.Z, World: p.World,
		}
	}
	out := make([]screenTriangle, 0, len(poly)-2)
	for i := 1; i+1 < len(screen); i++ {
		out = append(out, screenTriangle{
			V: [3]screenVertex{screen[0], screen[i], screen[i+1]},
			N: tri.N, Mat: tri.Mat,
		})
	}
	return out
}
