package main

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

type MaterialKind uint8

const (
	matGlass MaterialKind = iota
	matMetal
	matJoint
)

type Material struct {
	Kind      MaterialKind
	Base      Vec3
	Panel     int
	Cell      [4]float64
	Roughness float64
}

type Vertex struct {
	P Vec3
	N Vec3
	U float64
	V float64
}

type Triangle struct {
	V [3]Vertex
	M Material
}

type screenVertex struct {
	X, Y float64
	Z    float64
	P, N Vec3
	U, V float64
}

func Render(triangles []Triangle, cam Camera, supersample int) *image.RGBA {
	if supersample < 1 {
		supersample = 1
	}
	width := cam.Width * supersample
	height := cam.Height * supersample
	hires := cam.WithSize(width, height)
	colors := make([]Vec3, width*height)
	depths := make([]float64, width*height)
	for i := range colors {
		x := (float64(i%width) + 0.5) / float64(width)
		y := (float64(i/width) + 0.5) / float64(height)
		colors[i] = backgroundColor(x, y)
		depths[i] = math.Inf(1)
	}

	bands := runtime.GOMAXPROCS(0)
	if bands > height {
		bands = height
	}
	var wg sync.WaitGroup
	for band := 0; band < bands; band++ {
		y0 := height * band / bands
		y1 := height * (band + 1) / bands
		wg.Add(1)
		go func(y0, y1 int) {
			defer wg.Done()
			for _, tri := range triangles {
				rasterize(hires, tri, colors, depths, y0, y1)
			}
		}(y0, y1)
	}
	wg.Wait()

	out := image.NewRGBA(image.Rect(0, 0, cam.Width, cam.Height))
	for y := 0; y < cam.Height; y++ {
		for x := 0; x < cam.Width; x++ {
			var sum Vec3
			for sy := 0; sy < supersample; sy++ {
				for sx := 0; sx < supersample; sx++ {
					idx := (y*supersample+sy)*width + x*supersample + sx
					sum = sum.Add(colors[idx])
				}
			}
			n := float64(supersample * supersample)
			out.SetRGBA(x, y, color.RGBA{
				R: gammaByte(sum.X / n),
				G: gammaByte(sum.Y / n),
				B: gammaByte(sum.Z / n),
				A: 255,
			})
		}
	}
	return out
}

func rasterize(cam Camera, tri Triangle, colors []Vec3, depths []float64, y0, y1 int) {
	poly := clipNear(cam, tri)
	if len(poly) < 3 {
		return
	}
	for i := 1; i+1 < len(poly); i++ {
		rasterizeProjected(cam, []screenVertex{poly[0], poly[i], poly[i+1]}, tri.M, colors, depths, y0, y1)
	}
}

func clipNear(cam Camera, tri Triangle) []screenVertex {
	var in []screenVertex
	for _, v := range tri.V {
		vv := cam.toView(v.P)
		in = append(in, screenVertex{
			Z: vv.Z, P: v.P, N: v.N, U: v.U, V: v.V,
		})
	}
	const near = 0.035
	var out []screenVertex
	prev := in[len(in)-1]
	prevIn := prev.Z >= near
	for _, cur := range in {
		curIn := cur.Z >= near
		if curIn != prevIn {
			t := (near - prev.Z) / (cur.Z - prev.Z)
			out = append(out, lerpScreenVertex(prev, cur, t))
		}
		if curIn {
			out = append(out, cur)
		}
		prev, prevIn = cur, curIn
	}
	for i := range out {
		vv := cam.toView(out[i].P)
		out[i].Z = vv.Z
		out[i].X, out[i].Y = cam.toScreen(vv)
	}
	return out
}

func lerpScreenVertex(a, b screenVertex, t float64) screenVertex {
	return screenVertex{
		Z: mix(a.Z, b.Z, t),
		P: a.P.Lerp(b.P, t),
		N: a.N.Lerp(b.N, t).Normalize(),
		U: mix(a.U, b.U, t),
		V: mix(a.V, b.V, t),
	}
}

func rasterizeProjected(cam Camera, tri []screenVertex, mat Material, colors []Vec3, depths []float64, y0, y1 int) {
	p0, p1, p2 := tri[0], tri[1], tri[2]
	area := edge(p0.X, p0.Y, p1.X, p1.Y, p2.X, p2.Y)
	if math.Abs(area) < 1e-9 {
		return
	}
	minX := max(0, int(math.Floor(math.Min(p0.X, math.Min(p1.X, p2.X)))))
	maxX := min(cam.Width-1, int(math.Ceil(math.Max(p0.X, math.Max(p1.X, p2.X)))))
	minY := max(y0, int(math.Floor(math.Min(p0.Y, math.Min(p1.Y, p2.Y)))))
	maxY := min(y1-1, int(math.Ceil(math.Max(p0.Y, math.Max(p1.Y, p2.Y)))))
	if minX > maxX || minY > maxY {
		return
	}
	invArea := 1 / area
	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		row := y * cam.Width
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			w0 := edge(p1.X, p1.Y, p2.X, p2.Y, px, py) * invArea
			w1 := edge(p2.X, p2.Y, p0.X, p0.Y, px, py) * invArea
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			invZ := w0/p0.Z + w1/p1.Z + w2/p2.Z
			if invZ <= 0 {
				continue
			}
			depth := 1 / invZ
			idx := row + x
			if depth >= depths[idx] {
				continue
			}
			world := perspectiveMix(p0.P, p1.P, p2.P, w0, w1, w2, p0.Z, p1.Z, p2.Z, depth)
			normal := perspectiveMix(p0.N, p1.N, p2.N, w0, w1, w2, p0.Z, p1.Z, p2.Z, depth).Normalize()
			u := (w0*p0.U/p0.Z + w1*p1.U/p1.Z + w2*p2.U/p2.Z) * depth
			v := (w0*p0.V/p0.Z + w1*p1.V/p1.Z + w2*p2.V/p2.Z) * depth
			depths[idx] = depth
			colors[idx] = shade(mat, world, normal, u, v, cam.Eye)
		}
	}
}

func perspectiveMix(a, b, c Vec3, w0, w1, w2, z0, z1, z2, depth float64) Vec3 {
	return a.Mul(w0 / z0).Add(b.Mul(w1 / z1)).Add(c.Mul(w2 / z2)).Mul(depth)
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func gammaByte(v float64) uint8 {
	v = math.Pow(clamp(v, 0, 1), 1/2.2)
	return uint8(math.Round(v * 255))
}
