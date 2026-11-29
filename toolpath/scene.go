package toolpath

import "math"

const (
	workHalfX   = 106.0
	workHalfY   = 57.0
	workBottom  = -5.0
	cutHalfX    = 78.0
	cutHalfY    = 36.0
	passCount   = 9
	toolRadius  = 3.2
	toolClear   = 2.0
	surfaceBase = 28.4
)

func fixtureSet() []Fixture {
	return []Fixture{
		{ID: 1, Name: "FIXTURE A", Box: Bounds{Min: Vec3{-114, -55, -5}, Max: Vec3{-82, -25, 48}}, Color: "#7b5a3d"},
		{ID: 2, Name: "FIXTURE B", Box: Bounds{Min: Vec3{-114, 25, -5}, Max: Vec3{-82, 55, 48}}, Color: "#7b5a3d"},
		{ID: 3, Name: "FIXTURE C", Box: Bounds{Min: Vec3{82, -55, -5}, Max: Vec3{114, -25, 48}}, Color: "#7b5a3d"},
		{ID: 4, Name: "FIXTURE D", Box: Bounds{Min: Vec3{82, 25, -5}, Max: Vec3{114, 55, 48}}, Color: "#7b5a3d"},
	}
}

func surfaceZ(x, y float64) float64 {
	bowl := 1.35 * math.Exp(-(x*x/8200 + y*y/2400))
	return surfaceBase - bowl +
		1.25*math.Cos(x*0.031)*math.Sin(y*0.052) +
		0.55*math.Sin((x+y)*0.043)
}

func surfaceNormal(x, y float64) Vec3 {
	const step = 0.35
	dzdx := (surfaceZ(x+step, y) - surfaceZ(x-step, y)) / (2 * step)
	dzdy := (surfaceZ(x, y+step) - surfaceZ(x, y-step)) / (2 * step)
	return norm(Vec3{-dzdx, -dzdy, 1})
}

func pointBoxDistance(p Vec3, box Bounds) float64 {
	dx := math.Max(box.Min.X-p.X, math.Max(0, p.X-box.Max.X))
	dy := math.Max(box.Min.Y-p.Y, math.Max(0, p.Y-box.Max.Y))
	dz := math.Max(box.Min.Z-p.Z, math.Max(0, p.Z-box.Max.Z))
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func headingAngle(a, b Vec3) float64 {
	la := math.Hypot(a.X, a.Y)
	lb := math.Hypot(b.X, b.Y)
	if la < 1e-9 || lb < 1e-9 {
		return 0
	}
	cosine := (a.X*b.X + a.Y*b.Y) / (la * lb)
	cosine = math.Max(-1, math.Min(1, cosine))
	return math.Acos(cosine) * 180 / math.Pi
}

func vectorAngle(a, b Vec3) float64 {
	cosine := dot(norm(a), norm(b))
	cosine = math.Max(-1, math.Min(1, cosine))
	return math.Acos(cosine) * 180 / math.Pi
}
