package main

import "math"

type Material int

const (
	matGround Material = iota
	matWall
	matWallSide
	matRoof
	matRoofEdge
	matFrame
	matInterior
	matGlass
	matTrunk
	matLeafA
	matLeafB
)

type Triangle struct {
	A, B, C Vec3
	N       Vec3
	Mat     Material
}

type Scene struct {
	Opaque []Triangle
	Glass  []Triangle
}

func (s *Scene) quadN(a, b, c, d, n Vec3, mat Material) {
	t1 := Triangle{A: a, B: b, C: c, N: n, Mat: mat}
	t2 := Triangle{A: a, B: c, C: d, N: n, Mat: mat}
	s.Opaque = append(s.Opaque, t1, t2)
}

func (s *Scene) glassQuad(a, b, c, d, n Vec3) {
	t1 := Triangle{A: a, B: b, C: c, N: n, Mat: matGlass}
	t2 := Triangle{A: a, B: c, C: d, N: n, Mat: matGlass}
	s.Glass = append(s.Glass, t1, t2)
}

func (s *Scene) box(min, max Vec3, sides, top Material) {
	// South (+Z), north (-Z), east (+X), west (-X).
	s.quadN(
		V(min.X, min.Y, max.Z), V(max.X, min.Y, max.Z),
		V(max.X, max.Y, max.Z), V(min.X, max.Y, max.Z),
		V(0, 0, 1), sides)
	s.quadN(
		V(max.X, min.Y, min.Z), V(min.X, min.Y, min.Z),
		V(min.X, max.Y, min.Z), V(max.X, max.Y, min.Z),
		V(0, 0, -1), sides)
	s.quadN(
		V(max.X, min.Y, max.Z), V(max.X, min.Y, min.Z),
		V(max.X, max.Y, min.Z), V(max.X, max.Y, max.Z),
		V(1, 0, 0), sides)
	s.quadN(
		V(min.X, min.Y, min.Z), V(min.X, min.Y, max.Z),
		V(min.X, max.Y, max.Z), V(min.X, max.Y, min.Z),
		V(-1, 0, 0), sides)
	s.quadN(
		V(min.X, max.Y, max.Z), V(max.X, max.Y, max.Z),
		V(max.X, max.Y, min.Z), V(min.X, max.Y, min.Z),
		V(0, 1, 0), top)
}

func (s *Scene) verticalRectZ(x0, x1, y0, y1, z float64, n Vec3, mat Material) {
	s.quadN(
		V(x0, y0, z), V(x1, y0, z),
		V(x1, y1, z), V(x0, y1, z), n, mat)
}

func (s *Scene) paneZ(x0, x1, y0, y1, z float64) {
	s.glassQuad(
		V(x0, y0, z), V(x1, y0, z),
		V(x1, y1, z), V(x0, y1, z), V(0, 0, 1))
}

func (s *Scene) prismY(cx, cz, radius, y0, y1 float64, sides int, mat Material) {
	top := V(cx, y1, cz)
	for i := 0; i < sides; i++ {
		a0 := float64(i) * 2 * math.Pi / float64(sides)
		a1 := float64(i+1) * 2 * math.Pi / float64(sides)
		p0 := V(cx+radius*math.Cos(a0), y0, cz+radius*math.Sin(a0))
		p1 := V(cx+radius*math.Cos(a1), y0, cz+radius*math.Sin(a1))
		q0 := V(p0.X, y1, p0.Z)
		q1 := V(p1.X, y1, p1.Z)
		n := V(math.Cos((a0+a1)/2), 0, math.Sin((a0+a1)/2))
		s.quadN(p0, p1, q1, q0, n, mat)
		s.Opaque = append(s.Opaque, Triangle{
			A: top, B: q0, C: q1, N: V(0, 1, 0), Mat: mat,
		})
	}
}

func (s *Scene) ellipsoid(center, radius Vec3, rings, sides int, mat Material) {
	for r := 0; r < rings; r++ {
		lat0 := -math.Pi/2 + math.Pi*float64(r)/float64(rings)
		lat1 := -math.Pi/2 + math.Pi*float64(r+1)/float64(rings)
		if r == rings-1 {
			lat1 = math.Pi/2 - 0.0001
		}
		for k := 0; k < sides; k++ {
			a0 := 2 * math.Pi * float64(k) / float64(sides)
			a1 := 2 * math.Pi * float64(k+1) / float64(sides)
			p00 := spherePoint(center, radius, lat0, a0)
			p01 := spherePoint(center, radius, lat0, a1)
			p10 := spherePoint(center, radius, lat1, a0)
			p11 := spherePoint(center, radius, lat1, a1)
			n0 := V(math.Cos(lat0)*math.Cos((a0+a1)/2),
				math.Sin(lat0), math.Cos(lat0)*math.Sin((a0+a1)/2))
			n1 := V(math.Cos(lat1)*math.Cos((a0+a1)/2),
				math.Sin(lat1), math.Cos(lat1)*math.Sin((a0+a1)/2))
			s.Opaque = append(s.Opaque,
				Triangle{A: p00, B: p01, C: p11, N: n0, Mat: mat},
				Triangle{A: p00, B: p11, C: p10, N: n1, Mat: mat})
		}
	}
}

func spherePoint(center, radius Vec3, lat, lon float64) Vec3 {
	return V(
		center.X+radius.X*math.Cos(lat)*math.Cos(lon),
		center.Y+radius.Y*math.Sin(lat),
		center.Z+radius.Z*math.Cos(lat)*math.Sin(lon),
	)
}

type Camera struct {
	Origin  Vec3
	Right   Vec3
	Up      Vec3
	Forward Vec3
	Focal   float64
	W, H    int
}

func newCamera(origin, target Vec3, fovDeg float64, w, h int) Camera {
	fwd := target.Sub(origin).Unit()
	right := fwd.Cross(V(0, 1, 0)).Unit()
	if right.Len() == 0 {
		right = V(1, 0, 0)
	}
	up := right.Cross(fwd).Unit()
	focal := float64(h) / 2 / math.Tan(fovDeg*radiansPerDegree/2)
	return Camera{
		Origin: origin, Right: right, Up: up, Forward: fwd,
		Focal: focal, W: w, H: h,
	}
}

func (c Camera) rayAt(x, y float64) Vec3 {
	px := (x - float64(c.W)/2) / c.Focal
	py := -(y - float64(c.H)/2) / c.Focal
	return c.Origin.Add(c.Right.Scale(px)).Add(c.Up.Scale(py)) // direction
}

func (c Camera) viewPoint(p Vec3) Vec3 {
	d := p.Sub(c.Origin)
	return V(d.Dot(c.Right), d.Dot(c.Up), d.Dot(c.Forward))
}

func (c Camera) projectView(p Vec3) (float64, float64) {
	return float64(c.W)/2 + c.Focal*p.X/p.Z,
		float64(c.H)/2 - c.Focal*p.Y/p.Z
}
