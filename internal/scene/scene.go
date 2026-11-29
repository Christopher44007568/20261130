package scene

import (
	"math"
	"math/rand"

	"regtool/internal/bim"
	"regtool/internal/cloud"
	"regtool/internal/geom"
)

// Description collects the generated reference model and scan.
type Description struct {
	Model  *bim.Model
	Cloud  *cloud.PointCloud
	Truth  geom.RigidTransform // transform actually applied to the truth cloud
	Bounds [2]geom.Vec3
}

// Build creates a compact equipment-room BIM model (floor slab, two walls,
// a pump housing and two straight pipe runs) and samples its surfaces into
// a noisy point cloud, then misaligns that cloud with a known rigid
// transform so the registration pipeline has ground truth to recover.
func Build(rng *rand.Rand, noise float64, truth geom.RigidTransform) *Description {
	model := &bim.Model{Primitives: []*bim.Primitive{
		// Floor slab: top face at Z=0, guarantees a horizontal reference.
		{
			Name: "floor-slab", Kind: bim.KindBox,
			Min: geom.Vec3{X: -4, Y: -3, Z: -0.2}, Max: geom.Vec3{X: 4, Y: 3, Z: 0},
			Color: [3]float64{0.62, 0.62, 0.66},
		},
		// Back wall.
		{
			Name: "wall-back", Kind: bim.KindBox,
			Min: geom.Vec3{X: -4, Y: 2.6, Z: 0}, Max: geom.Vec3{X: 4, Y: 2.8, Z: 2.8},
			Color: [3]float64{0.78, 0.78, 0.80},
		},
		// Side wall.
		{
			Name: "wall-side", Kind: bim.KindBox,
			Min: geom.Vec3{X: -3.8, Y: -3, Z: 0}, Max: geom.Vec3{X: -3.6, Y: 2.6, Z: 2.8},
			Color: [3]float64{0.74, 0.74, 0.78},
		},
		// Pump/equipment housing.
		{
			Name: "pump-housing", Kind: bim.KindBox,
			Min: geom.Vec3{X: -0.8, Y: -0.8, Z: 0}, Max: geom.Vec3{X: 0.8, Y: 0.8, Z: 1.2},
			Color: [3]float64{0.35, 0.48, 0.60},
		},
		// Asymmetric equipment plinth: breaks room symmetry so yaw sign is
		// observable (otherwise mirrored poses have identical residuals).
		{
			Name: "plinth", Kind: bim.KindBox,
			Min: geom.Vec3{X: 1.1, Y: -1.4, Z: 0}, Max: geom.Vec3{X: 1.9, Y: -0.6, Z: 0.45},
			Color: [3]float64{0.45, 0.40, 0.35},
		},
		// Horizontal pipe along X at shoulder height.
		{
			Name: "pipe-x", Kind: bim.KindCylinder, Axis: 0,
			Center: geom.Vec3{X: 0, Y: 0, Z: 1.8}, Radius: 0.18, HalfLen: 2.6,
			Color: [3]float64{0.55, 0.62, 0.68},
		},
		// Horizontal pipe along Y connecting toward the back wall.
		{
			Name: "pipe-y", Kind: bim.KindCylinder, Axis: 1,
			Center: geom.Vec3{X: 2.2, Y: 0.8, Z: 1.8}, Radius: 0.14, HalfLen: 1.6,
			Color: [3]float64{0.60, 0.55, 0.45},
		},
	}}

	samples := sampleSurfaces(model, rng, 1400)

	// Add measurement noise and a few outlier clutter points.
	pts := make([]*cloud.Point, 0, len(samples)+40)
	for _, s := range samples {
		jitter := geom.Vec3{
			X: rng.NormFloat64() * noise,
			Y: rng.NormFloat64() * noise,
			Z: rng.NormFloat64() * noise,
		}
		pts = append(pts, &cloud.Point{
			Pos: s.pos.Add(jitter),
			RGB: [3]float64{0.95, 0.55, 0.15},
		})
	}
	for i := 0; i < 40; i++ {
		pts = append(pts, &cloud.Point{
			Pos: geom.Vec3{
				X: rng.Float64()*8 - 4,
				Y: rng.Float64()*6 - 3,
				Z: rng.Float64() * 3,
			},
			RGB: [3]float64{0.90, 0.40, 0.30},
		})
	}

	// Misalign: pose is the scanner pose expressed in the BIM frame, i.e.
	// p_world = pose * p_local. Its inverse is what registration must
	// recover to pull the scan back onto the model. The same rigid pose is
	// applied to every point, so no geometry is ever warped.
	for _, p := range pts {
		p.Pos = truth.Apply(p.Pos)
	}

	min, max := model.Bounds()
	return &Description{
		Model:  model,
		Cloud:  cloud.New(pts),
		Truth:  truth,
		Bounds: [2]geom.Vec3{min, max},
	}
}

type surfaceSample struct {
	pos geom.Vec3
}

func sampleSurfaces(model *bim.Model, rng *rand.Rand, perSolid int) []surfaceSample {
	var out []surfaceSample
	for _, pr := range model.Primitives {
		n := perSolid
		if pr.Kind == bim.KindCylinder {
			n = perSolid / 2
		}
		for i := 0; i < n; i++ {
			out = append(out, surfaceSample{pos: randomSurfacePoint(pr, rng)})
		}
	}
	return out
}

func randomSurfacePoint(pr *bim.Primitive, rng *rand.Rand) geom.Vec3 {
	if pr.Kind == bim.KindBox {
		return randomBoxPoint(pr, rng)
	}
	return randomCylinderPoint(pr, rng)
}

func randomBoxPoint(pr *bim.Primitive, rng *rand.Rand) geom.Vec3 {
	lo, hi := pr.Min, pr.Max
	face := rng.Intn(6)
	p := geom.Vec3{
		X: lo.X + rng.Float64()*(hi.X-lo.X),
		Y: lo.Y + rng.Float64()*(hi.Y-lo.Y),
		Z: lo.Z + rng.Float64()*(hi.Z-lo.Z),
	}
	switch face {
	case 0:
		p.X = lo.X
	case 1:
		p.X = hi.X
	case 2:
		p.Y = lo.Y
	case 3:
		p.Y = hi.Y
	case 4:
		p.Z = lo.Z
	default:
		p.Z = hi.Z
	}
	return p
}

func randomCylinderPoint(pr *bim.Primitive, rng *rand.Rand) geom.Vec3 {
	axis := geom.Vec3{}.Set(pr.Axis, 1)
	u := geom.Vec3{}.Set((pr.Axis+1)%3, 1)
	v := geom.Vec3{}.Set((pr.Axis+2)%3, 1)
	center := pr.Center.Add(axis.Scale(rng.Float64()*2*pr.HalfLen - pr.HalfLen))
	a := rng.Float64() * 2 * math.Pi
	radial := u.Scale(math.Cos(a) * pr.Radius).Add(v.Scale(math.Sin(a) * pr.Radius))
	return center.Add(radial)
}
