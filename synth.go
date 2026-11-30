package main

import "math/rand/v2"

// SceneCamera is the reference viewpoint for the synthetic road scene:
// roadside trees sit between it and the lane markings so the vegetation
// transparency handling actually has something to resolve.
func SceneCamera(width, height int) Camera {
	return Camera{
		Eye:    [3]float64{-26, -24, 7.5},
		Target: [3]float64{2, 6, 0},
		Up:     [3]float64{0, 0, 1},
		FOVV:   55,
		Width:  width,
		Height: height,
	}
}

// GenerateScene builds a deterministic road corridor: ground plane, asphalt
// road with dashed lane markings and a zebra crossing, spherical tree
// canopies, buildings and poles. All geometry carries intensity and class.
func GenerateScene(seed uint64) []Point {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	var points []Point

	// Ground plane: 60m x 50m jittered grid at z ~ 0.
	for x := -30.0; x <= 30.0; x += 1.0 {
		for y := -25.0; y <= 25.0; y += 1.0 {
			onRoad := x > -4.5 && x < 4.5
			if onRoad {
				continue
			}
			points = append(points, Point{
				X:         x + (rng.Float64()-0.5)*0.4,
				Y:         y + (rng.Float64()-0.5)*0.4,
				Z:         (rng.Float64() - 0.5) * 0.08,
				Intensity: 0.12 + rng.Float64()*0.18,
				Class:     ClassGround,
			})
		}
	}

	// Asphalt road: denser grid, medium-low intensity.
	for x := -4.0; x <= 4.0; x += 0.5 {
		for y := -25.0; y <= 25.0; y += 0.5 {
			points = append(points, Point{
				X:         x + (rng.Float64()-0.5)*0.2,
				Y:         y + (rng.Float64()-0.5)*0.2,
				Z:         0.02 + (rng.Float64()-0.5)*0.04,
				Intensity: 0.28 + rng.Float64()*0.18,
				Class:     ClassGround,
			})
		}
	}

	// Dashed center lane markings: short high-intensity white strips.
	for y := -23.0; y <= 24.0; y += 4.0 {
		for dx := -0.25; dx <= 0.25; dx += 0.18 {
			for dy := 0.0; dy <= 1.6; dy += 0.18 {
				points = append(points, Point{
					X:         dx + (rng.Float64()-0.5)*0.06,
					Y:         y + dy + (rng.Float64()-0.5)*0.06,
					Z:         0.07,
					Intensity: 0.92 + rng.Float64()*0.08,
					Class:     ClassRoadMarking,
				})
			}
		}
	}

	// Edge lines along both road shoulders.
	for _, x := range []float64{-3.6, 3.6} {
		for y := -25.0; y <= 25.0; y += 0.25 {
			points = append(points, Point{
				X:         x,
				Y:         y,
				Z:         0.07,
				Intensity: 0.85 + rng.Float64()*0.12,
				Class:     ClassRoadMarking,
			})
		}
	}

	// Zebra crossing near y = 12.
	for stripe := -3.0; stripe <= 3.0; stripe += 1.2 {
		for dx := -0.3; dx <= 0.3; dx += 0.15 {
			for dy := 0.0; dy <= 2.4; dy += 0.2 {
				points = append(points, Point{
					X:         stripe + dx,
					Y:         12 + dy,
					Z:         0.07,
					Intensity: 0.9 + rng.Float64()*0.1,
					Class:     ClassRoadMarking,
				})
			}
		}
	}

	// Roadside trees: spherical canopies whose projection overlaps the
	// near lane markings from the reference camera.
	trees := []struct {
		x, y, z float64
		radius  float64
	}{
		{-6, -8, 4.2, 2.4},
		{-7, 2, 5.0, 2.8},
		{6.5, -2, 4.6, 2.6},
		{-6.5, 12, 4.0, 2.2},
		{7, 16, 5.2, 2.9},
	}
	for _, tree := range trees {
		points = append(points, treePoints(rng, tree.x, tree.y, tree.z, tree.radius)...)
		points = append(points, trunkPoints(rng, tree.x, tree.y, tree.z)...)
	}

	// Buildings: box point clouds behind the trees on both sides.
	points = append(points, boxPoints(rng, -16, 4, 0, 8, 8, 9, ClassBuilding)...)
	points = append(points, boxPoints(rng, 15, 10, 0, 7, 9, 12, ClassBuilding)...)

	// Utility poles along the road.
	for _, y := range []float64{-18, -4, 10, 22} {
		points = append(points, polePoints(rng, 5.2, y)...)
	}
	return points
}

// randomPointInSphere returns a uniform-ish point inside a radius-r sphere.
func randomPointInSphere(rng *rand.Rand, r float64) (float64, float64, float64) {
	for {
		x := rng.Float64()*2 - 1
		y := rng.Float64()*2 - 1
		z := rng.Float64()*2 - 1
		if x*x+y*y+z*z <= 1 {
			return x * r, y * r, z * r
		}
	}
}

func treePoints(rng *rand.Rand, cx, cy, cz, radius float64) []Point {
	const count = 1100
	points := make([]Point, 0, count)
	for i := 0; i < count; i++ {
		dx, dy, dz := randomPointInSphere(rng, radius)
		// Concentric shells get low/med/high vegetation classes.
		dist := (dx*dx + dy*dy + dz*dz) / (radius * radius)
		class := ClassVegLow
		if dist < 0.55 {
			class = ClassVegMed
		}
		if dist < 0.25 {
			class = ClassVegHigh
		}
		points = append(points, Point{
			X:         cx + dx,
			Y:         cy + dy,
			Z:         cz + dz,
			Intensity: 0.18 + rng.Float64()*0.35,
			Class:     class,
		})
	}
	return points
}

func trunkPoints(rng *rand.Rand, x, y, canopyZ float64) []Point {
	height := canopyZ - 0.4
	points := make([]Point, 0, 40)
	for z := 0.1; z < height; z += 0.25 {
		points = append(points, Point{
			X:         x + (rng.Float64()-0.5)*0.12,
			Y:         y + (rng.Float64()-0.5)*0.12,
			Z:         z,
			Intensity: 0.1 + rng.Float64()*0.1,
			Class:     ClassPole,
		})
	}
	return points
}

func boxPoints(rng *rand.Rand, cx, cy, baseZ, sx, sy, sz float64, class Class) []Point {
	var points []Point
	step := 0.6
	for ox := -sx / 2; ox <= sx/2; ox += step {
		for oy := -sy / 2; oy <= sy/2; oy += step {
			for _, face := range [][3]float64{
				{ox, oy, 0},
				{ox, oy, sz},
			} {
				points = append(points, Point{
					X:         cx + face[0] + (rng.Float64()-0.5)*0.15,
					Y:         cy + face[1] + (rng.Float64()-0.5)*0.15,
					Z:         baseZ + face[2],
					Intensity: 0.22 + rng.Float64()*0.25,
					Class:     class,
				})
			}
		}
	}
	for oz := 0.0; oz <= sz; oz += step {
		for _, ox := range []float64{-sx / 2, sx / 2} {
			for oy := -sy / 2; oy <= sy/2; oy += step {
				points = append(points, Point{
					X:         cx + ox,
					Y:         cy + oy,
					Z:         baseZ + oz,
					Intensity: 0.22 + rng.Float64()*0.2,
					Class:     class,
				})
			}
		}
	}
	return points
}

func polePoints(rng *rand.Rand, x, y float64) []Point {
	points := make([]Point, 0, 36)
	for z := 0.0; z <= 7.0; z += 0.25 {
		points = append(points, Point{
			X:         x + (rng.Float64()-0.5)*0.08,
			Y:         y + (rng.Float64()-0.5)*0.08,
			Z:         z,
			Intensity: 0.15 + rng.Float64()*0.15,
			Class:     ClassPole,
		})
	}
	return points
}
